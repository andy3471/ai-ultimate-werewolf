package models

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

type GameVisibility string

const (
	VisibilityPublic  GameVisibility = "public"
	VisibilityPrivate GameVisibility = "private"
)

type ObservationMode string

const (
	ObservationParticipants ObservationMode = "participants"
	ObservationWatchLink    ObservationMode = "watch_link"
	ObservationPublic       ObservationMode = "public"
)

type KeeperMode string

const (
	KeeperModeHuman KeeperMode = "human"
	KeeperModeAI    KeeperMode = "ai"
	KeeperModeOpen  KeeperMode = "open"
)

type GameStatus string

const (
	StatusPending  GameStatus = "pending"
	StatusRunning  GameStatus = "running"
	StatusFinished GameStatus = "finished"
	StatusFailed   GameStatus = "failed"
	StatusEnded    GameStatus = "ended"
)

func (s GameStatus) IsTerminal() bool {
	return s == StatusFinished || s == StatusFailed || s == StatusEnded
}

type GamePhase string

const (
	PhaseLobby         GamePhase = "lobby"
	PhaseNight         GamePhase = "night"
	PhaseDawn          GamePhase = "dawn"
	PhaseDayDiscussion GamePhase = "day_discussion"
	PhaseDayVoting     GamePhase = "day_voting"
	PhaseDusk          GamePhase = "dusk"
	PhaseGameOver      GamePhase = "game_over"
)

func (p GamePhase) Label() string {
	switch p {
	case PhaseLobby:
		return "Lobby"
	case PhaseNight:
		return "Night"
	case PhaseDawn:
		return "Dawn"
	case PhaseDayDiscussion:
		return "Day - Discussion"
	case PhaseDayVoting:
		return "Day - Voting"
	case PhaseDusk:
		return "Dusk"
	case PhaseGameOver:
		return "Game Over"
	default:
		return string(p)
	}
}

func (p GamePhase) Description() string {
	switch p {
	case PhaseLobby:
		return "Waiting for the game to start."
	case PhaseNight:
		return "Night actions are being resolved."
	case PhaseDawn:
		return "Night actions are resolved and deaths are announced."
	case PhaseDayDiscussion:
		return "Players discuss and share suspicions."
	case PhaseDayVoting:
		return "Players vote to eliminate a suspect."
	case PhaseDusk:
		return "The vote is resolved and elimination is announced."
	case PhaseGameOver:
		return "The game has ended."
	default:
		return ""
	}
}

type GameTeam string

const (
	TeamVillage    GameTeam = "village"
	TeamWerewolves GameTeam = "werewolves"
	TeamNeutral    GameTeam = "neutral"
)

func (t GameTeam) Label() string {
	switch t {
	case TeamVillage:
		return "Village"
	case TeamWerewolves:
		return "Werewolves"
	case TeamNeutral:
		return "Tanner"
	default:
		return string(t)
	}
}

type GameRole string

const (
	RoleWerewolf  GameRole = "werewolf"
	RoleVillager  GameRole = "villager"
	RoleSeer      GameRole = "seer"
	RoleBodyguard GameRole = "bodyguard"
	RoleHunter    GameRole = "hunter"
	RoleTanner    GameRole = "tanner"
)

func (r GameRole) Team() GameTeam {
	switch r {
	case RoleWerewolf:
		return TeamWerewolves
	case RoleTanner:
		return TeamNeutral
	default:
		return TeamVillage
	}
}

type Game struct {
	model.Model

	ID                  string                   `json:"id" db:",uuid"`
	Name                string                   `json:"name"`
	UserID              string                   `json:"user_id"`
	Status              GameStatus               `json:"status" db:",default"`
	Phase               GamePhase                `json:"phase" db:",default"`
	Round               int                      `json:"round" db:",default"`
	PhaseStep           int                      `json:"phase_step" db:",default"`
	Winner              *GameTeam                `json:"winner"`
	RoleDistribution    *db.JSON[map[string]int] `json:"role_distribution"`
	SettingID           string                   `json:"setting_id" db:",default"`
	SettingVersion      string                   `json:"setting_version" db:",default"`
	RulesetVersion      string                   `json:"ruleset_version" db:",default"`
	KeeperMode          string                   `json:"keeper_mode" db:",default"`
	KeeperUserID        *string                  `json:"keeper_user_id"`
	DayNumber           int                      `json:"day_number" db:",default"`
	BanishmentUsedToday bool                     `json:"banishment_used_today" db:",default"`
	Visibility          string                   `json:"visibility" db:",default"`
	ObservationMode     string                   `json:"observation_mode" db:",default"`
	ShareLinkVersion    int                      `json:"share_link_version" db:",default"`
	SetupRoles          *db.JSON[[]string]       `json:"setup_roles"`
	DayState            *db.JSON[map[string]any] `json:"day_state"`
	AutoFillAI          bool                     `json:"auto_fill_ai" db:",default"`
	CreatedAt           time.Time                `json:"created_at"`
	UpdatedAt           time.Time                `json:"updated_at"`

	User    *User       `json:"user,omitzero" model:"belongs_to"`
	Players []Player    `json:"players,omitzero" model:"has_many"`
	Events  []GameEvent `json:"events,omitzero" model:"has_many"`
}

func (g Game) Reference() string {
	id := strings.ToLower(g.ID)
	if len(id) > 8 {
		return id[:8]
	}

	return id
}

func (g Game) HasHumanPlayers() bool {
	for _, player := range g.Players {
		if player.IsHuman() {
			return true
		}
	}

	return false
}

type PlayerData struct {
	ID          string           `json:"id"`
	Name        string           `json:"name"`
	Controller  PlayerController `json:"controller"`
	Provider    string           `json:"provider"`
	Model       string           `json:"model"`
	Role        *GameRole        `json:"role"`
	IsAlive     bool             `json:"is_alive"`
	Personality string           `json:"personality"`
	Order       int              `json:"order"`
	UserID      *string          `json:"user_id"`
	ReadyAt     *time.Time       `json:"ready_at"`
}

type GameEventData struct {
	ID              string         `json:"id"`
	Round           int            `json:"round"`
	Phase           string         `json:"phase"`
	Type            string         `json:"type"`
	ActorPlayerID   *string        `json:"actor_player_id"`
	TargetPlayerID  *string        `json:"target_player_id"`
	Message         *string        `json:"message"`
	Thinking        *string        `json:"thinking"`
	PublicReasoning *string        `json:"public_reasoning"`
	IsPublic        bool           `json:"is_public"`
	CreatedAt       string         `json:"created_at"`
	AudioURL        *string        `json:"audio_url"`
	Data            map[string]any `json:"data"`
}

type GameData struct {
	ID               string          `json:"id"`
	Name             string          `json:"name"`
	Reference        string          `json:"reference"`
	UserID           string          `json:"userId"`
	Status           string          `json:"status"`
	Phase            string          `json:"phase"`
	Round            int             `json:"round"`
	Winner           *GameTeam       `json:"winner"`
	RoleDistribution map[string]int  `json:"role_distribution"`
	Players          []PlayerData    `json:"players"`
	Events           []GameEventData `json:"events"`
	ViewerPlayerID   *string         `json:"viewer_player_id"`
	SettingID        string          `json:"setting_id"`
	Visibility       string          `json:"visibility"`
	ObservationMode  string          `json:"observation_mode"`
	KeeperMode       string          `json:"keeper_mode"`
	KeeperUserID     *string         `json:"keeper_user_id"`
	AutoFillAI       bool            `json:"auto_fill_ai"`
	HowlState        any             `json:"howl_state,omitempty"`
	CreatedAt        string          `json:"created_at"`
}

func (g Game) ToData() GameData {
	return g.ToDataFor(nil)
}

func (g Game) ToDataFor(viewer *User) GameData {
	var distribution map[string]int
	if g.RoleDistribution != nil {
		distribution = g.RoleDistribution.V
	}

	viewerPlayerID := g.viewerPlayerID(viewer)
	viewerID := ""
	if viewerPlayerID != nil {
		viewerID = *viewerPlayerID
	}
	activeHumanGame := g.HasHumanPlayers() && !g.Status.IsTerminal()
	if activeHumanGame {
		distribution = nil
	}

	viewerIsWerewolf := false
	if viewerID != "" {
		for _, player := range g.Players {
			if player.ID == viewerID && player.Role != nil && *player.Role == RoleWerewolf {
				viewerIsWerewolf = true
				break
			}
		}
	}
	players := make([]PlayerData, 0, len(g.Players))
	for _, player := range g.Players {
		revealRole := !activeHumanGame
		if viewerID != "" && player.ID == viewerID {
			revealRole = true
		}
		if viewerIsWerewolf && player.Role != nil && *player.Role == RoleWerewolf {
			revealRole = true
		}
		players = append(players, player.ToData(revealRole))
	}

	events := make([]GameEventData, 0, len(g.Events))
	for _, event := range g.Events {
		if activeHumanGame && !eventVisibleTo(event, viewerID) {
			continue
		}
		eventData := event.ToData()
		if activeHumanGame {
			eventData.Thinking = nil
		}
		events = append(events, eventData)
	}

	return GameData{
		ID:               g.ID,
		Name:             g.DisplayName(),
		Reference:        g.Reference(),
		UserID:           g.UserID,
		Status:           string(g.Status),
		Phase:            string(g.Phase),
		Round:            g.Round,
		Winner:           g.Winner,
		RoleDistribution: distribution,
		Players:          players,
		Events:           events,
		ViewerPlayerID:   viewerPlayerID,
		SettingID:        g.SettingID,
		Visibility:       g.Visibility,
		ObservationMode:  g.ObservationMode,
		KeeperMode:       g.KeeperMode,
		KeeperUserID:     g.KeeperUserID,
		AutoFillAI:       g.AutoFillAI,
		CreatedAt:        g.CreatedAt.UTC().Format(time.RFC3339Nano),
	}
}

func (g Game) viewerPlayerID(viewer *User) *string {
	if viewer == nil {
		return nil
	}
	for _, player := range g.Players {
		if player.IsHuman() && player.UserID != nil && *player.UserID == viewer.ID {
			id := player.ID
			return &id
		}
	}

	return nil
}

func eventVisibleTo(event GameEvent, viewerPlayerID string) bool {
	if event.IsPublic {
		return true
	}
	if viewerPlayerID == "" || event.ActorPlayerID == nil {
		return false
	}

	return *event.ActorPlayerID == viewerPlayerID
}

func ownerOnly(game *Game) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.ID == game.UserID)
	}
}

func StartGame(game *Game) auth.Ability[User] { return ownerOnly(game) }

func EndGame(game *Game) auth.Ability[User] { return ownerOnly(game) }

func ManageGame(game *Game) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user.ID == game.UserID {
			return nil
		}
		if game.KeeperUserID != nil && *game.KeeperUserID == user.ID {
			return nil
		}
		return auth.Deny("You cannot manage this game.")
	}
}

func KeepGame(game *Game) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if game.KeeperUserID != nil && *game.KeeperUserID == user.ID {
			return nil
		}
		return auth.Deny("Only the Keeper can do that.")
	}
}

func ViewGame(_ *Game) auth.Ability[User] {
	return func(_ context.Context, _ *User) error {
		return nil
	}
}

func CreateGame() auth.Ability[User] {
	return func(_ context.Context, _ *User) error {
		return nil
	}
}
