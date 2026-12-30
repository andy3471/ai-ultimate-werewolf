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
