package models

import (
	"time"

	"go.laravel.com/model"
)

const (
	ShareScopeJoin  = "join"
	ShareScopeWatch = "watch"
)

type GameShareLink struct {
	model.Model

	ID              string     `json:"id" db:",uuid"`
	GameID          string     `json:"game_id"`
	CreatedByUserID *string    `json:"created_by_user_id"`
	TokenHash       string     `json:"-"`
	Scope           string     `json:"scope"`
	ExpiresAt       *time.Time `json:"expires_at"`
	RevokedAt       *time.Time `json:"revoked_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	Game *Game `json:"game,omitzero" model:"belongs_to"`
}

func (l GameShareLink) TableName() string {
	return "game_share_links"
}
