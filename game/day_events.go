package game

import (
	"context"
	"log/slog"

	"go.laravel.com/event"

	"app/events"
	"app/models"
)

func recordSkippedAction(ctx context.Context, game *models.Game, eventType string, player *models.Player, thinking string) error {
	_, err := createEvent(ctx, game, string(game.Phase), eventType, &player.ID, nil, map[string]any{
		"thinking": thinking,
	}, false)

	return err
}

func recordSpokenAction(ctx context.Context, engine *Engine, game *models.Game, eventType string, actor *models.Player, targetID *string, data map[string]any, speech string) (*models.GameEvent, error) {
	eventModel, err := createEvent(ctx, game, string(game.Phase), eventType, &actor.ID, targetID, data, true)
	if err != nil {
		return nil, err
	}
	if speech != "" {
		if err := engine.GenerateAndAttachAudio(ctx, game, eventModel, actor, speech); err != nil {
			return nil, err
		}
	}
	if err := event.Dispatch(ctx, events.PlayerActed{GameID: game.ID, Event: eventModel.ToData()}); err != nil {
		slog.WarnContext(ctx, "broadcast player acted failed", "game_id", game.ID, "event_id", eventModel.ID, "error", err)
	}
	if speech != "" {
		engine.WaitForAudio(ctx)
	}

	return eventModel, nil
}
