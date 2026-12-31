package table

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"app/settings"
)

type Status string

const (
	StatusRunning  Status = "running"
	StatusFinished Status = "finished"
)

type Phase string

const (
	PhaseNight    Phase = "night"
	PhaseDawn     Phase = "dawn"
	PhaseDay      Phase = "day"
	PhaseDusk     Phase = "dusk"
	PhaseGameOver Phase = "game_over"
)

const (
	ControllerHuman = "human"
	ControllerAI    = "ai"
)

type Seat struct {
	ID         string
	Name       string
	Controller string
}

type Player struct {
	ID                  string          `json:"id"`
	Name                string          `json:"name"`
	Controller          string          `json:"controller"`
	Order               int             `json:"order"`
	Role                settings.RoleID `json:"role"`
	PerceivedRole       settings.RoleID `json:"perceived_role,omitempty"`
	Alive               bool            `json:"alive"`
	FinalVoteUsed       bool            `json:"final_vote_used"`
	ChargesUsedToday    int             `json:"charges_used_today"`
	ChargedToday        bool            `json:"charged_today,omitempty"`
	AlphaUsed           bool            `json:"alpha_used"`
	MediumUsed          bool            `json:"medium_used"`
	BodyguardLastTarget string          `json:"bodyguard_last_target,omitempty"`
	MarksmanUsed        bool            `json:"marksman_used,omitempty"`
	Effects             []Effect        `json:"effects,omitempty"`
}

func (p *Player) EffectiveRole() settings.RoleID {
	if p.PerceivedRole != "" {
		return p.PerceivedRole
	}

	return p.Role
}

type Event struct {
	Sequence int            `json:"sequence"`
	Phase    Phase          `json:"phase"`
	Night    int            `json:"night"`
	Day      int            `json:"day"`
	Type     string         `json:"type"`
	ActorID  string         `json:"actor_id,omitempty"`
	TargetID string         `json:"target_id,omitempty"`
	Message  string         `json:"message,omitempty"`
	Data     map[string]any `json:"data,omitempty"`
}

type InfoResult struct {
	PlayerID string          `json:"player_id"`
	Role     settings.RoleID `json:"role"`
	TargetID string          `json:"target_id"`
	Kind     string          `json:"kind"`
	Value    string          `json:"value"`
	Label    string          `json:"label"`
	False    bool            `json:"false"`
	Night    int             `json:"night"`
}

type RoleRevealEntry struct {
	PlayerID      string          `json:"player_id"`
	Name          string          `json:"name"`
	Role          settings.RoleID `json:"role"`
	RoleName      string          `json:"role_name"`
	PerceivedRole settings.RoleID `json:"perceived_role,omitempty"`
	Team          settings.Team   `json:"team"`
}

type Game struct {
	ID                  string
	Setting             settings.Setting
	Status              Status
	Phase               Phase
	Night               int
	Day                 int
	Winner              settings.Team
	Players             []*Player
	Events              []Event
	Decisions           []KeeperDecision
	ActiveCharge        *Charge
	BanishmentUsedToday bool
	PendingHunterID     string

	keeper           Keeper
	privateResults   []InfoResult
	chargeSequence   int
	nightPrompts     []NightPrompt
	nightPromptIndex int
	nightChoices     map[string]nightChoice
	nightWoke        map[string]bool
	keeperEvents     []Event
	eventSequence    int
}

func NewGame(ctx context.Context, id string, setting settings.Setting, seats []Seat, roles []settings.RoleID, keeper Keeper) (*Game, error) {
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("game id is required")
	}
	if len(seats) != len(roles) {
		return nil, fmt.Errorf("seat count %d does not match role count %d", len(seats), len(roles))
	}
	if len(seats) < setting.MinPlayers || len(seats) > setting.MaxPlayers {
		return nil, fmt.Errorf("setting %s supports %d-%d players, got %d", setting.ID, setting.MinPlayers, setting.MaxPlayers, len(seats))
	}
	seenSeats := make(map[string]bool, len(seats))
	for _, seat := range seats {
		if strings.TrimSpace(seat.ID) == "" {
			return nil, fmt.Errorf("seat id is required")
		}
		if seenSeats[seat.ID] {
			return nil, fmt.Errorf("duplicate seat id %q", seat.ID)
		}
		seenSeats[seat.ID] = true
	}
	for _, roleID := range roles {
		if _, ok := setting.Role(roleID); !ok {
			return nil, fmt.Errorf("unknown role %q for setting %s", roleID, setting.ID)
		}
	}

	if keeper == nil {
		keeper = FirstChoiceKeeper{}
	}
	g := &Game{
		ID:           id,
		Setting:      setting,
		Status:       StatusRunning,
		Phase:        PhaseNight,
		Night:        1,
		keeper:       keeper,
		nightChoices: map[string]nightChoice{},
		nightWoke:    map[string]bool{},
	}
	for index, seat := range seats {
		controller := seat.Controller
		if controller == "" {
			controller = ControllerHuman
		}
		g.Players = append(g.Players, &Player{
			ID:         seat.ID,
			Name:       seat.Name,
			Controller: controller,
			Order:      index,
			Role:       roles[index],
			Alive:      true,
		})
	}
	if err := g.assignAmnesiacRoles(ctx); err != nil {
		return nil, err
	}
	g.addEvent("night_started", "", "", fmt.Sprintf("Night %d falls.", g.Night), nil)
	g.beginNight()
	return g, nil
}

func (g *Game) assignAmnesiacRoles(ctx context.Context) error {
	for _, player := range g.Players {
		if player.Role != settings.RoleAmnesiac {
			continue
		}
		inPlay := map[settings.RoleID]bool{}
		for _, other := range g.Players {
			inPlay[other.Role] = true
		}
		options := make([]RulingOption, 0)
		for _, role := range g.Setting.Roles {
			if role.Team != settings.TeamVillage || role.Category != "villager" {
				continue
			}
			if !inPlay[role.ID] {
				options = append(options, RulingOption{Key: string(role.ID), Label: role.Name})
			}
		}
		if len(options) == 0 {
			for _, role := range g.Setting.Roles {
				if role.Team != settings.TeamVillage || role.Category != "villager" {
					continue
				}
				options = append(options, RulingOption{Key: string(role.ID), Label: role.Name})
			}
		}
		if len(options) == 0 {
			return fmt.Errorf("setting %s has no village role available for amnesiac", g.Setting.ID)
		}
		ruling := Ruling{
			ID:       fmt.Sprintf("%s-setup-%s", g.ID, player.ID),
			GameID:   g.ID,
			PlayerID: player.ID,
			Kind:     "amnesiac_role",
			Prompt:   fmt.Sprintf("Choose the false role shown to %s.", player.Name),
			Options:  options,
		}
		option, err := g.resolveRuling(ctx, ruling)
		if err != nil {
			return err
		}
		player.PerceivedRole = settings.RoleID(option.Key)
	}

	return nil
}

func (g *Game) findPlayer(id string) *Player {
	for _, player := range g.Players {
		if player.ID == id {
			return player
		}
	}

	return nil
}

func (g *Game) requirePlayer(id string) (*Player, error) {
	player := g.findPlayer(id)
	if player == nil {
		return nil, fmt.Errorf("unknown player %q", id)
	}
	return player, nil
}

func (g *Game) role(roleID settings.RoleID) settings.Role {
	role, _ := g.Setting.Role(roleID)
	return role
}

func (g *Game) roleName(roleID settings.RoleID) string {
	role, ok := g.Setting.Role(roleID)
	if !ok {
		return string(roleID)
	}
	return role.Name
}

func (g *Game) teamFor(roleID settings.RoleID) settings.Team {
	role, ok := g.Setting.Role(roleID)
	if !ok {
		return ""
	}
	return role.Team
}

func (g *Game) alivePlayers() []*Player {
	alive := make([]*Player, 0, len(g.Players))
	for _, player := range g.Players {
		if player.Alive {
			alive = append(alive, player)
		}
	}
	return alive
}

func (g *Game) sortedPlayers() []*Player {
	players := append([]*Player(nil), g.Players...)
	sort.SliceStable(players, func(i, j int) bool { return players[i].Order < players[j].Order })
	return players
}

func (g *Game) PublicEvents() []Event {
	return append([]Event(nil), g.Events...)
}

func (g *Game) KeeperEvents() []Event {
	return append([]Event(nil), g.keeperEvents...)
}

func (g *Game) PrivateResultsFor(playerID string) []InfoResult {
	results := make([]InfoResult, 0)
	for _, result := range g.privateResults {
		if result.PlayerID == playerID {
			results = append(results, result)
		}
	}
	return results
}

func (g *Game) RoleReveal() []RoleRevealEntry {
	if g.Status != StatusFinished {
		return nil
	}
	entries := make([]RoleRevealEntry, 0, len(g.Players))
	for _, player := range g.sortedPlayers() {
		entries = append(entries, RoleRevealEntry{
			PlayerID:      player.ID,
			Name:          player.Name,
			Role:          player.Role,
			RoleName:      g.roleName(player.Role),
			PerceivedRole: player.PerceivedRole,
			Team:          g.teamFor(player.Role),
		})
	}
	return entries
}

func (g *Game) addEvent(eventType, actorID, targetID, message string, data map[string]any) {
	g.eventSequence++
	g.Events = append(g.Events, Event{
		Sequence: g.eventSequence,
		Phase:    g.Phase,
		Night:    g.Night,
		Day:      g.Day,
		Type:     eventType,
		ActorID:  actorID,
		TargetID: targetID,
		Message:  message,
		Data:     data,
	})
}

func (g *Game) addKeeperEvent(eventType, actorID, targetID, message string, data map[string]any) {
	g.eventSequence++
	g.keeperEvents = append(g.keeperEvents, Event{
		Sequence: g.eventSequence,
		Phase:    g.Phase,
		Night:    g.Night,
		Day:      g.Day,
		Type:     eventType,
		ActorID:  actorID,
		TargetID: targetID,
		Message:  message,
		Data:     data,
	})
}

func (g *Game) checkWin() settings.Team {
	if g.Status == StatusFinished {
		return g.Winner
	}
	packAlive := 0
	villageAlive := 0
	for _, player := range g.Players {
		if !player.Alive {
			continue
		}
		if g.teamFor(player.Role) == settings.TeamPack {
			packAlive++
		} else {
			villageAlive++
		}
	}
	switch {
	case packAlive == 0 && villageAlive > 0:
		g.finish(settings.TeamVillage, "The Village wins — every Pack role is gone.")
	case villageAlive == 0 && packAlive > 0:
		g.finish(settings.TeamPack, "The Pack wins — no Village-aligned players remain.")
	}
	return g.Winner
}

func (g *Game) finish(winner settings.Team, message string) {
	g.Status = StatusFinished
	g.Phase = PhaseGameOver
	g.Winner = winner
	g.addEvent("game_end", "", "", message, map[string]any{"winner": string(winner), "epilogue": true})
}

func (g *Game) PostGameLine(playerID, text string) error {
	if g.Status != StatusFinished {
		return fmt.Errorf("post-game messages are only allowed after the game ends")
	}
	player, err := g.requirePlayer(playerID)
	if err != nil {
		return err
	}
	message := strings.TrimSpace(text)
	if message == "" {
		return fmt.Errorf("message cannot be empty")
	}
	if len([]rune(message)) > 1000 {
		return fmt.Errorf("message must be under 1000 characters")
	}
	g.addEvent("post_game", player.ID, "", message, map[string]any{"alive": player.Alive})
	return nil
}

func (g *Game) SkipPostGame(playerID string) error {
	if g.Status != StatusFinished {
		return fmt.Errorf("post-game messages are only allowed after the game ends")
	}
	player, err := g.requirePlayer(playerID)
	if err != nil {
		return err
	}
	g.addEvent("post_game_pass", player.ID, "", "", nil)
	return nil
}
