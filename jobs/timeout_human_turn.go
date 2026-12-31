package jobs

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/game"
	"app/models"
)

type TimeoutHumanTurn struct {
	GameID            string
	PlayerID          string
	Action            string
	ExpectedRound     int
	ExpectedPhase     string
	ExpectedPhaseStep int
}

func (TimeoutHumanTurn) JobOptions() queue.Options {
	return queue.Options{Tries: 1, Timeout: time.Minute}
}

func (j TimeoutHumanTurn) Handle(ctx context.Context) error {
	gameModel, err := model.Find[models.Game](ctx, j.GameID)
	if err != nil {
		return nil
	}
	if gameModel.Status.IsTerminal() || gameModel.Round != j.ExpectedRound || string(gameModel.Phase) != j.ExpectedPhase || gameModel.PhaseStep != j.ExpectedPhaseStep {
		return nil
	}
	player, err := model.Find[models.Player](ctx, j.PlayerID)
	if err != nil || player.GameID != gameModel.ID {
		return nil
	}
	err = game.SubmitHumanActionTimeout(ctx, &gameModel, &player, j.Action)
	var actionErr *game.ActionError
	if errors.As(err, &actionErr) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := model.Refresh(ctx, &gameModel); err != nil {
		return err
	}
	slog.InfoContext(ctx, "human_turn_timed_out", "game_id", gameModel.ID, "player_id", j.PlayerID, "action", j.Action)
	_, err = queue.Dispatch(ctx, NewRunCurrentPhase(&gameModel))

	return err
}
