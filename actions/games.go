package actions

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

type GameQuota struct {
	Limit     int       `json:"limit"`
	Used      int       `json:"used"`
	Remaining int       `json:"remaining"`
	ResetsAt  time.Time `json:"resets_at"`
}

func currentMonthStart(ctx context.Context) time.Time {
	now := date.Now(ctx).UTC()

	return time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
}

func GamesCreatedThisMonth(ctx context.Context, userID string) (int, error) {
	return model.Query[models.Game]().
		WhereEq("user_id", userID).
		WhereGe("created_at", currentMonthStart(ctx)).
		Count(ctx)
}

func GameQuotaFor(ctx context.Context, userID string, limit int) (GameQuota, error) {
	monthStart := currentMonthStart(ctx)
	used, err := GamesCreatedThisMonth(ctx, userID)
	if err != nil {
		return GameQuota{}, err
	}

	remaining := 0
	if limit > 0 {
		remaining = max(0, limit-used)
	}

	return GameQuota{
		Limit:     limit,
		Used:      used,
		Remaining: remaining,
		ResetsAt:  monthStart.AddDate(0, 1, 0),
	}, nil
}

func markGameEnded(game *models.Game) {
	game.Status = models.StatusEnded
	game.Phase = models.PhaseGameOver
	game.PhaseStep = 0
}

func EndGame(ctx context.Context, game *models.Game) error {
	if game.Status.IsTerminal() || game.Phase == models.PhaseGameOver {
		return nil
	}

	markGameEnded(game)
	game.Winner = nil
	if err := model.Save(ctx, game); err != nil {
		return err
	}

	message := "Game ended manually by the host."
	data := db.NewJSON(map[string]any{"message": message, "manual": true})
	eventModel := models.GameEvent{
		GameID:   game.ID,
		Round:    game.Round,
		Phase:    string(models.PhaseGameOver),
		Type:     "game_end",
		IsPublic: true,
		Data:     &data,
	}
	if err := model.Create(ctx, &eventModel); err != nil {
		return err
	}

	if err := event.Dispatch(ctx, events.PlayerActed{GameID: game.ID, Event: eventModel.ToData()}); err != nil {
		slog.WarnContext(ctx, "manual game end broadcast failed", "game_id", game.ID, "error", err)
	}
	if err := event.Dispatch(ctx, events.GameEnded{GameID: game.ID, Winner: "", Message: message}); err != nil {
		slog.WarnContext(ctx, "manual game end broadcast failed", "game_id", game.ID, "error", err)
	}

	return nil
}

func GameWasEndedManually(ctx context.Context, gameID string) (bool, error) {
	return model.Query[models.GameEvent]().
		WhereEq("game_id", gameID).
		WhereEq("type", "game_end").
		WhereEq("phase", string(models.PhaseGameOver)).
		Exists(ctx)
}

func EnsureGameEndedState(ctx context.Context, game *models.Game) (bool, error) {
	ended, err := GameWasEndedManually(ctx, game.ID)
	if err != nil || !ended {
		return ended, err
	}
	if game.Status == models.StatusEnded && game.Phase == models.PhaseGameOver {
		return true, nil
	}

	markGameEnded(game)
	if err := model.Save(ctx, game); err != nil {
		return true, fmt.Errorf("save ended game: %w", err)
	}

	return true, nil
}
