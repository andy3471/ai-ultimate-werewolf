package models

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

type GameEvent struct {
	model.Model

	ID             string                   `json:"id" db:",uuid"`
	GameID         string                   `json:"game_id"`
	Round          int                      `json:"round"`
	Phase          string                   `json:"phase"`
	Type           string                   `json:"type"`
	ActorPlayerID  *string                  `json:"actor_player_id"`
	TargetPlayerID *string                  `json:"target_player_id"`
	Data           *db.JSON[map[string]any] `json:"data"`
	IsPublic       bool                     `json:"is_public"`
	AudioURL       *string                  `json:"audio_url"`
	CreatedAt      time.Time                `json:"created_at"`
	UpdatedAt      time.Time                `json:"updated_at"`

	Game   *Game   `json:"game,omitzero" model:"belongs_to"`
	Actor  *Player `json:"actor,omitzero" model:"belongs_to,foreign_key=actor_player_id"`
	Target *Player `json:"target,omitzero" model:"belongs_to,foreign_key=target_player_id"`
}

func (e GameEvent) Values() map[string]any {
	if e.Data == nil {
		return nil
	}

	return e.Data.V
}

func (e GameEvent) ToData() GameEventData {
	data := e.Values()
	extra := make(map[string]any)
	for key, value := range data {
		if key == "thinking" || key == "public_reasoning" || key == "message" {
			continue
		}
		extra[key] = value
	}
	if len(extra) == 0 {
		extra = nil
	}

	message := stringValue(data["message"])
	thinking := stringValue(data["thinking"])
	publicReasoning := stringValue(data["public_reasoning"])

	return GameEventData{
		ID:              e.ID,
		Round:           e.Round,
		Phase:           e.Phase,
		Type:            e.Type,
		ActorPlayerID:   e.ActorPlayerID,
		TargetPlayerID:  e.TargetPlayerID,
		Message:         message,
		Thinking:        thinking,
		PublicReasoning: publicReasoning,
		IsPublic:        e.IsPublic,
		CreatedAt:       e.CreatedAt.UTC().Format(time.RFC3339Nano),
		AudioURL:        e.AudioURL,
		Data:            extra,
	}
}

func stringValue(v any) *string {
	if v == nil {
		return nil
	}
	s, ok := v.(string)
	if !ok {
		return nil
	}

	return &s
}
