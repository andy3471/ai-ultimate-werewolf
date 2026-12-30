package jobs

import (
	"context"
	"log/slog"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/actions"
	"app/game"
	"app/models"
	"app/services"
)

type RunCurrentPhase struct {
	GameID            string
	ExpectedRound     int
	ExpectedPhase     string
	ExpectedPhaseStep int
}

func (RunCurrentPhase) JobOptions() queue.Options {
	return queue.Options{
		Tries:   1,
		Timeout: 5 * time.Minute,
	}
}

func (j RunCurrentPhase) Middleware() []queue.Middleware {
	return []queue.Middleware{withoutOverlapping("game-phase:" + j.GameID)}
}

func withoutOverlapping(name string) queue.Middleware {
	return func(ctx context.Context, next func(context.Context) error) error {
		lock := cache.Lock(name, 5*time.Minute)
		acquired, err := lock.Acquire(ctx)
		if err != nil {
			return err
		}
		if !acquired {
			return queue.Delete()
		}
		defer func() {
			_, _ = lock.Release(ctx)
		}()

		return next(ctx)
	}
}

func (j RunCurrentPhase) Handle(ctx context.Context) error {
	gameModel, err := model.Find[models.Game](ctx, j.GameID)
	if err != nil {
		slog.WarnContext(ctx, "phase_job_game_missing", "game_id", j.GameID)
		return nil
	}

	engine := game.NewEngine()
	if gameModel.Status.IsTerminal() || gameModel.Phase == models.PhaseGameOver || gameModel.Round > engine.MaxRounds() {
		slog.InfoContext(ctx, "phase_job_terminal_state_noop", "game_id", gameModel.ID)
		return nil
	}
	if ended, err := actions.EnsureGameEndedState(ctx, &gameModel); err != nil {
		return err
	} else if ended {
		slog.InfoContext(ctx, "phase_job_manual_end_noop", "game_id", gameModel.ID)
		return nil
	}

	if gameModel.Round != j.ExpectedRound || string(gameModel.Phase) != j.ExpectedPhase || gameModel.PhaseStep != j.ExpectedPhaseStep {
		slog.InfoContext(ctx, "phase_job_stale_noop", "game_id", gameModel.ID)
		return nil
	}

	autoPause := services.From(ctx).AutoPauseGames
	if autoPause {
		hasViewer, err := game.GameHasViewer(ctx, gameModel.ID)
		if err != nil {
			return err
		}
		if !hasViewer {
			if err := game.MarkGamePaused(ctx, gameModel.ID); err != nil {
				return err
			}
			slog.InfoContext(ctx, "phase_job_paused_no_viewer", "game_id", gameModel.ID)
			return nil
		}
		if err := game.ClearGamePaused(ctx, gameModel.ID); err != nil {
			return err
		}
	}

	slog.InfoContext(ctx, "phase_job_execute", "game_id", gameModel.ID, "round", gameModel.Round, "phase", gameModel.Phase, "phase_step", gameModel.PhaseStep)

	delaySeconds, err := engine.RunStep(ctx, &gameModel)
	if err != nil {
		return err
	}

	if err := model.Refresh(ctx, &gameModel); err != nil {
		return err
	}
	if ended, err := actions.EnsureGameEndedState(ctx, &gameModel); err != nil {
		return err
	} else if ended {
		slog.InfoContext(ctx, "phase_job_stopped_after_manual_end", "game_id", gameModel.ID)
		return nil
	}

	if delaySeconds <= 0 || gameModel.Status.IsTerminal() || gameModel.Phase == models.PhaseGameOver || gameModel.Round > engine.MaxRounds() {
		slog.InfoContext(ctx, "phase_job_stop_dispatch", "game_id", gameModel.ID, "delay_seconds", delaySeconds)
		return nil
	}

	if autoPause {
		hasViewer, err := game.GameHasViewer(ctx, gameModel.ID)
		if err != nil {
			return err
		}
		if !hasViewer {
			if err := game.MarkGamePaused(ctx, gameModel.ID); err != nil {
				return err
			}
			slog.InfoContext(ctx, "phase_job_paused_after_step", "game_id", gameModel.ID)
			return nil
		}
	}

	_, err = queue.Delay(time.Duration(delaySeconds)*time.Second).Dispatch(ctx, RunCurrentPhase{
		GameID:            gameModel.ID,
		ExpectedRound:     gameModel.Round,
		ExpectedPhase:     string(gameModel.Phase),
		ExpectedPhaseStep: gameModel.PhaseStep,
	})

	return err
}

func (j RunCurrentPhase) Failed(ctx context.Context, failure error) error {
	gameModel, err := model.Find[models.Game](ctx, j.GameID)
	if err != nil {
		return nil
	}
	if gameModel.Status.IsTerminal() {
		return nil
	}
	if ended, err := actions.GameWasEndedManually(ctx, gameModel.ID); err != nil || ended {
		return err
	}

	gameModel.Status = models.StatusFailed
	if err := model.Save(ctx, &gameModel); err != nil {
		return err
	}

	jsonData := db.NewJSON(map[string]any{"message": "Game execution failed due to a background job error."})
	event := models.GameEvent{
		GameID:   gameModel.ID,
		Round:    gameModel.Round,
		Phase:    string(gameModel.Phase),
		Type:     "game_failed",
		IsPublic: true,
		Data:     &jsonData,
	}
	if err := model.Create(ctx, &event); err != nil {
		return err
	}

	slog.ErrorContext(ctx, "phase_job_failed_marked_game_failed", "game_id", gameModel.ID, "error", failure)

	return nil
}
