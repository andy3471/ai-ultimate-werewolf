package events

import (
	"fmt"

	"go.laravel.com/broadcast"

	"app/models"
)

type GamePhaseChanged struct {
	GameID            string
	Phase             string
	Round             int
	Description       string
	Narration         *string
	NarrationAudioURL *string
}

func (e GamePhaseChanged) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Public(fmt.Sprintf("game.%s", e.GameID))}
}

func (GamePhaseChanged) BroadcastAs() string { return "phase.changed" }
func (GamePhaseChanged) BroadcastNow() bool  { return true }

func (e GamePhaseChanged) BroadcastWith() any {
	return map[string]any{
		"gameId":              e.GameID,
		"phase":               e.Phase,
		"round":               e.Round,
		"description":         e.Description,
		"narration":           stringOrNil(e.Narration),
		"narration_audio_url": stringOrNil(e.NarrationAudioURL),
	}
}

type PlayerActed struct {
	GameID string
	Event  models.GameEventData
}

func (e PlayerActed) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Public(fmt.Sprintf("game.%s", e.GameID))}
}

func (PlayerActed) BroadcastAs() string { return "player.acted" }
func (PlayerActed) BroadcastNow() bool  { return true }
func (e PlayerActed) BroadcastWhen() bool {
	return e.Event.IsPublic
}

func (e PlayerActed) BroadcastWith() any {
	eventData := e.Event
	eventData.Thinking = nil

	return map[string]any{
		"gameId": e.GameID,
		"event":  eventData,
	}
}

type PlayerEliminated struct {
	GameID   string
	Event    models.GameEventData
	PlayerID string
	Role     string
}

func (e PlayerEliminated) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Public(fmt.Sprintf("game.%s", e.GameID))}
}

func (PlayerEliminated) BroadcastAs() string { return "player.eliminated" }
func (PlayerEliminated) BroadcastNow() bool  { return true }

func (e PlayerEliminated) BroadcastWith() any {
	return map[string]any{
		"gameId":   e.GameID,
		"event":    e.Event,
		"playerId": e.PlayerID,
		"role":     e.Role,
	}
}

type GameEnded struct {
	GameID  string
	Winner  string
	Message string
}

func (e GameEnded) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Public(fmt.Sprintf("game.%s", e.GameID))}
}

func (GameEnded) BroadcastAs() string { return "game.ended" }
func (GameEnded) BroadcastNow() bool  { return true }

func (e GameEnded) BroadcastWith() any {
	return map[string]any{
		"gameId":  e.GameID,
		"winner":  e.Winner,
		"message": e.Message,
	}
}

func stringOrNil(s *string) any {
	if s == nil {
		return nil
	}

	return *s
}
