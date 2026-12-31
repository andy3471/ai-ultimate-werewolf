package game

import (
	"sort"

	"go.laravel.com/db"

	"app/models"
)

func sortPlayers(players []models.Player) {
	sort.SliceStable(players, func(i, j int) bool { return players[i].Order < players[j].Order })
}

func sortEvents(events []models.GameEvent) {
	sort.SliceStable(events, func(i, j int) bool { return events[i].ID < events[j].ID })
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

func roleName(player *models.Player) string {
	if player == nil || player.Role == nil {
		return ""
	}

	return string(*player.Role)
}

func parseEliminatedID(data map[string]any) *string {
	value, ok := data["eliminated_id"]
	if !ok || value == nil {
		return nil
	}
	if id, ok := value.(string); ok {
		return &id
	}

	return nil
}
