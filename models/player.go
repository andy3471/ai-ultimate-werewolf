package models

import (
	"time"

	"go.laravel.com/model"
)

type PlayerController string

const (
	PlayerControllerAI    PlayerController = "ai"
	PlayerControllerHuman PlayerController = "human"
)

type Player struct {
	model.Model

	ID               string           `json:"id" db:",uuid"`
	GameID           string           `json:"game_id"`
	Name             string           `json:"name"`
	Controller       PlayerController `json:"controller" db:",default"`
	Provider         string           `json:"provider"`
	ModelName        string           `json:"model" db:"model"`
	Role             *GameRole        `json:"role"`
	PerceivedRole    *string          `json:"perceived_role"`
	Order            int              `json:"order" db:",default"`
	IsAlive          bool             `json:"is_alive"`
	FinalVoteUsed    bool             `json:"final_vote_used" db:",default"`
	ChargesUsedToday int              `json:"charges_used_today" db:",default"`
	Voice            *string          `json:"voice"`
	Personality      string           `json:"personality"`
	UserID           *string          `json:"user_id"`
	ReadyAt          *time.Time       `json:"ready_at"`
	CreatedAt        time.Time        `json:"created_at"`
	UpdatedAt        time.Time        `json:"updated_at"`

	Game *Game `json:"game,omitzero" model:"belongs_to"`
}

func (p Player) IsHuman() bool {
	return p.Controller == PlayerControllerHuman
}

func (p Player) ToData(revealRole bool) PlayerData {
	var role *GameRole
	if revealRole || !p.IsAlive {
		role = p.Role
	}
	controller := p.Controller
	if controller == "" {
		controller = PlayerControllerHuman
	}

	return PlayerData{
		ID:          p.ID,
		Name:        p.Name,
		Controller:  controller,
		Provider:    p.Provider,
		Model:       p.ModelName,
		Role:        role,
		IsAlive:     p.IsAlive,
		Personality: p.Personality,
		Order:       p.Order,
		UserID:      p.UserID,
		ReadyAt:     p.ReadyAt,
	}
}
