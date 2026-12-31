package game

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func Load(ctx context.Context, id string) (*models.Game, error) {
	loaded, err := model.Query[models.Game]().With("players", "events").WhereEq("id", id).First(ctx)
	if err != nil {
		return nil, err
	}
	sortPlayers(loaded.Players)
	sortEvents(loaded.Events)

	return &loaded, nil
}

func loadPlayers(ctx context.Context, gameID string) ([]models.Player, error) {
	players, err := model.Query[models.Player]().WhereEq("game_id", gameID).OrderBy("order").Get(ctx)
	if err != nil {
		return nil, err
	}

	return players, nil
}

func alivePlayers(ctx context.Context, gameID string) ([]models.Player, error) {
	players, err := model.Query[models.Player]().
		WhereEq("game_id", gameID).
		WhereEq("is_alive", true).
		OrderBy("order").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	return players, nil
}

func findPlayer(ctx context.Context, id string) (*models.Player, error) {
	player, err := model.Find[models.Player](ctx, id)
	if err != nil {
		return nil, err
	}

	return &player, nil
}

func findPlayerOrNil(ctx context.Context, id string) *models.Player {
	if id == "" {
		return nil
	}
	player, err := findPlayer(ctx, id)
	if err != nil {
		return nil
	}

	return player
}

func refreshGame(ctx context.Context, game *models.Game) error {
	if err := model.Refresh(ctx, game); err != nil {
		return err
	}

	return nil
}

func createEvent(ctx context.Context, game *models.Game, phase, eventType string, actorID, targetID *string, data map[string]any, isPublic bool) (*models.GameEvent, error) {
	var lastErr error
	for attempt := 0; attempt < 4; attempt++ {
		event := models.GameEvent{
			GameID:         game.ID,
			Round:          game.Round,
			Phase:          phase,
			Type:           eventType,
			ActorPlayerID:  actorID,
			TargetPlayerID: targetID,
			IsPublic:       isPublic,
		}
		if data != nil {
			jsonData := db.NewJSON(data)
			event.Data = &jsonData
		}
		err := model.Create(ctx, &event)
		if err == nil {
			return &event, nil
		}
		if db.FailureOf(err) != db.LockTimeout {
			return nil, err
		}
		lastErr = err
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Duration(attempt+1) * 150 * time.Millisecond):
		}
	}

	return nil, lastErr
}

func latestPhaseEvent(ctx context.Context, game *models.Game, eventType string) (*models.GameEvent, error) {
	event, err := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", string(game.Phase)).
		WhereEq("type", eventType).
		OrderByDesc("id").
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, nil
		}

		return nil, err
	}

	return &event, nil
}

func phaseEvents(ctx context.Context, game *models.Game, eventTypes ...string) ([]models.GameEvent, error) {
	query := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", string(game.Phase))
	if len(eventTypes) > 0 {
		query = query.WhereIn("type", eventTypes)
	}

	events, err := query.OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}

	return events, nil
}

func hasEvent(ctx context.Context, gameID string, round int, phase, eventType string) (bool, error) {
	query := model.Query[models.GameEvent]().
		WhereEq("game_id", gameID).
		WhereEq("round", round).
		WhereEq("type", eventType)
	if phase != "" {
		query = query.WhereEq("phase", phase)
	}

	return query.Exists(ctx)
}

func loadEventsWithRelations(ctx context.Context, gameID string) ([]models.GameEvent, error) {
	events, err := model.Query[models.GameEvent]().
		WhereEq("game_id", gameID).
		With("actor", "target").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return nil, err
	}

	return events, nil
}
