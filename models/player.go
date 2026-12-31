package models

import (
	"time"

	"go.laravel.com/model"
)

type Player struct {
	model.Model

	ID          string    `json:"id" db:",uuid"`
	GameID      string    `json:"game_id"`
	Name        string    `json:"name"`
	Provider    string    `json:"provider"`
	ModelName   string    `json:"model" db:"model"`
	Role        *GameRole `json:"role"`
	Order       int       `json:"order" db:",default"`
	IsAlive     bool      `json:"is_alive"`
	Voice       *string   `json:"voice"`
	Personality string    `json:"personality"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Game *Game `json:"game,omitzero" model:"belongs_to"`
}

func (p Player) ToData(revealRole bool) PlayerData {
	var role *GameRole
	if revealRole || !p.IsAlive {
		role = p.Role
	}

	return PlayerData{
		ID:          p.ID,
		Name:        p.Name,
		Provider:    p.Provider,
		Model:       p.ModelName,
		Role:        role,
		IsAlive:     p.IsAlive,
		Personality: p.Personality,
		Order:       p.Order,
	}
}
