package models

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

type GameKeeperDecision struct {
	model.Model

	ID           string                     `json:"id" db:",uuid"`
	GameID       string                     `json:"game_id"`
	PlayerID     *string                    `json:"player_id"`
	Kind         string                     `json:"kind"`
	Prompt       string                     `json:"prompt"`
	Options      *db.JSON[[]map[string]any] `json:"options"`
	ChosenOption string                     `json:"chosen_option"`
	Rationale    *string                    `json:"rationale"`
	Metadata     *db.JSON[map[string]any]   `json:"metadata"`
	CreatedAt    time.Time                  `json:"created_at"`
	UpdatedAt    time.Time                  `json:"updated_at"`

	Game   *Game   `json:"game,omitzero" model:"belongs_to"`
	Player *Player `json:"player,omitzero" model:"belongs_to"`
}

func (d GameKeeperDecision) TableName() string {
	return "game_keeper_decisions"
}
