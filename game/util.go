package game

import (
	"context"
	"sort"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func loadPlayers(ctx context.Context, gameID string) ([]models.Player, error) {
	players, err := model.Query[models.Player]().WhereEq("game_id", gameID).OrderBy("order").Get(ctx)
	if err != nil {
		return nil, err
	}

	return players, nil
}

func loadGamePlayers(ctx context.Context, game *models.Game) ([]models.Player, error) {
	players, err := loadPlayers(ctx, game.ID)
	if err != nil {
		return nil, err
	}

	game.Players = players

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

func findGame(ctx context.Context, id string) (*models.Game, error) {
	game, err := model.Find[models.Game](ctx, id)
	if err != nil {
		return nil, err
	}

	return &game, nil
}

func refreshGame(ctx context.Context, game *models.Game) error {
	if err := model.Refresh(ctx, game); err != nil {
		return err
	}

	return nil
}

func createEvent(ctx context.Context, game *models.Game, phase, eventType string, actorID, targetID *string, data map[string]any, isPublic bool) (*models.GameEvent, error) {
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

	if err := model.Create(ctx, &event); err != nil {
		return nil, err
	}

	return &event, nil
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

func roundEvents(ctx context.Context, gameID string, round int, eventType string) ([]models.GameEvent, error) {
	events, err := model.Query[models.GameEvent]().
		WhereEq("game_id", gameID).
		WhereEq("round", round).
		WhereEq("type", eventType).
		OrderBy("id").
		Get(ctx)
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

func sortPlayers(players []models.Player) {
	sort.SliceStable(players, func(i, j int) bool { return players[i].Order < players[j].Order })
}

func sortEvents(events []models.GameEvent) {
	sort.SliceStable(events, func(i, j int) bool { return events[i].ID < events[j].ID })
}

func strPtr(s string) *string {
	return &s
}

func intData(m map[string]any, key string) int {
	v, ok := m[key]
	if !ok || v == nil {
		return 0
	}

	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	default:
		return 0
	}
}

func stringData(m map[string]any, key string) string {
	v, ok := m[key]
	if !ok || v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}

	return ""
}

func boolData(m map[string]any, key string, fallback bool) bool {
	v, ok := m[key]
	if !ok || v == nil {
		return fallback
	}
	if b, ok := v.(bool); ok {
		return b
	}

	return fallback
}

func isNotFound(err error) bool {
	return db.IsNotFound(err)
}

func dbTable(name string) *db.Query {
	return db.Table(name)
}

func ceilDiv(a, b int) int {
	return (a + b - 1) / b
}

func ceilMul(value, num, den int) int {
	return (value*num + den - 1) / den
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
