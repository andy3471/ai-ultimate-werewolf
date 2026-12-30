package jobs

import (
	"context"
	"log/slog"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/game"
	"app/models"
)

type RunGame struct {
	GameID string
}

func (RunGame) JobOptions() queue.Options {
	return queue.Options{
		Tries:   1,
		Timeout: 30 * time.Minute,
		Unique:  true,
	}
}

func (j RunGame) UniqueID() string {
	return j.GameID
}

func (j RunGame) Handle(ctx context.Context) error {
	slog.InfoContext(ctx, "run_game_job_start", "game_id", j.GameID)

	gameModel, err := model.Find[models.Game](ctx, j.GameID)
	if err != nil {
		return nil
	}
	if gameModel.Status.IsTerminal() {
		slog.InfoContext(ctx, "run_game_job_terminal_noop", "game_id", gameModel.ID, "status", gameModel.Status)
		return nil
	}

	engine := game.NewEngine()
	if err := engine.StartGame(ctx, &gameModel); err != nil {
		return err
	}

	if err := model.Refresh(ctx, &gameModel); err != nil {
		return err
	}

	slog.InfoContext(ctx, "run_game_job_dispatch_phase_runner",
		"game_id", gameModel.ID,
		"round", gameModel.Round,
		"phase", gameModel.Phase,
		"phase_step", gameModel.PhaseStep,
	)

	_, err = queue.Dispatch(ctx, RunCurrentPhase{
		GameID:            gameModel.ID,
		ExpectedRound:     gameModel.Round,
		ExpectedPhase:     string(gameModel.Phase),
		ExpectedPhaseStep: gameModel.PhaseStep,
	})

	return err
}
