package models

import (
	"time"

	"go.laravel.com/model"
)

type GameVote struct {
	model.Model

	ID              string    `json:"id" db:",uuid"`
	GameID          string    `json:"game_id"`
	DayNumber       int       `json:"day_number" db:",default"`
	ChargeSequence  int       `json:"charge_sequence" db:",default"`
	VoterPlayerID   string    `json:"voter_player_id"`
	AccusedPlayerID *string   `json:"accused_player_id"`
	Vote            string    `json:"vote"`
	VoteKind        string    `json:"vote_kind" db:",default"`
	TokenSpent      bool      `json:"token_spent" db:",default"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	Game  *Game   `json:"game,omitzero" model:"belongs_to"`
	Voter *Player `json:"voter,omitzero" model:"belongs_to,foreign_key=voter_player_id"`
}

func (v GameVote) TableName() string {
	return "game_votes"
}
