package table

import "app/settings"

type ViewerPlayer struct {
	ID               string          `json:"id"`
	Name             string          `json:"name"`
	Order            int             `json:"order"`
	Controller       string          `json:"controller"`
	Role             settings.RoleID `json:"role,omitempty"`
	PerceivedRole    settings.RoleID `json:"perceived_role,omitempty"`
	Alive            bool            `json:"alive"`
	FinalVoteUsed    bool            `json:"final_vote_used"`
	ChargesUsedToday int             `json:"charges_used_today"`
	ChargedToday     bool            `json:"charged_today,omitempty"`
	MarksmanUsed     bool            `json:"marksman_used"`
	Effects          []Effect        `json:"effects,omitempty"`
}

type ViewerResult struct {
	PlayerID string          `json:"player_id,omitempty"`
	Role     settings.RoleID `json:"role,omitempty"`
	TargetID string          `json:"target_id"`
	Kind     string          `json:"kind"`
	Value    string          `json:"value"`
	Label    string          `json:"label"`
	False    bool            `json:"false,omitempty"`
	Night    int             `json:"night"`
}

type ViewerState struct {
	ID                  string           `json:"id"`
	SettingID           string           `json:"setting_id"`
	Status              Status           `json:"status"`
	Phase               Phase            `json:"phase"`
	Night               int              `json:"night"`
	Day                 int              `json:"day"`
	Winner              settings.Team    `json:"winner,omitempty"`
	Players             []ViewerPlayer   `json:"players"`
	Events              []Event          `json:"events"`
	ActiveCharge        *Charge          `json:"active_charge,omitempty"`
	BanishmentUsedToday bool             `json:"banishment_used_today"`
	PendingHunter       bool             `json:"pending_hunter"`
	PendingHunterID     string           `json:"pending_hunter_id,omitempty"`
	MyPrompt            *NightPrompt     `json:"my_prompt,omitempty"`
	CurrentPrompt       *NightPrompt     `json:"current_prompt,omitempty"`
	NightPrompts        []NightPrompt    `json:"night_prompts,omitempty"`
	NightPromptIndex    int              `json:"night_prompt_index,omitempty"`
	MyResults           []ViewerResult   `json:"my_results,omitempty"`
	Decisions           []KeeperDecision `json:"decisions,omitempty"`
	KeeperEvents        []Event          `json:"keeper_events,omitempty"`
	ChargeSequence      int              `json:"charge_sequence"`
	CategoryCounts      map[string]int   `json:"category_counts,omitempty"`
}

func (g *Game) ViewerSnapshot(viewerPlayerID string, keeper bool) ViewerState {
	fullReveal := keeper || g.Status == StatusFinished
	players := make([]ViewerPlayer, 0, len(g.Players))
	for _, player := range g.sortedPlayers() {
		viewerPlayer := ViewerPlayer{
			ID:               player.ID,
			Name:             player.Name,
			Order:            player.Order,
			Controller:       player.Controller,
			Alive:            player.Alive,
			FinalVoteUsed:    player.FinalVoteUsed,
			ChargesUsedToday: player.ChargesUsedToday,
			ChargedToday:     player.ChargedToday,
			MarksmanUsed:     player.MarksmanUsed,
		}
		switch {
		case fullReveal:
			viewerPlayer.Role = player.Role
			viewerPlayer.PerceivedRole = player.PerceivedRole
			viewerPlayer.Effects = append([]Effect(nil), player.Effects...)
		case viewerPlayerID != "" && player.ID == viewerPlayerID:
			viewerPlayer.Role = player.EffectiveRole()
		}
		players = append(players, viewerPlayer)
	}

	results := make([]ViewerResult, 0)
	if keeper {
		for _, result := range g.privateResults {
			results = append(results, ViewerResult{
				PlayerID: result.PlayerID,
				Role:     result.Role,
				TargetID: result.TargetID,
				Kind:     result.Kind,
				Value:    result.Value,
				Label:    result.Label,
				False:    result.False,
				Night:    result.Night,
			})
		}
	} else if viewerPlayerID != "" {
		for _, result := range g.PrivateResultsFor(viewerPlayerID) {
			results = append(results, ViewerResult{
				Role:     result.Role,
				TargetID: result.TargetID,
				Kind:     result.Kind,
				Value:    result.Value,
				Label:    result.Label,
				Night:    result.Night,
			})
		}
	}

	state := ViewerState{
		ID:                  g.ID,
		SettingID:           g.Setting.ID,
		Status:              g.Status,
		Phase:               g.Phase,
		Night:               g.Night,
		Day:                 g.Day,
		Winner:              g.Winner,
		Players:             players,
		Events:              append([]Event(nil), g.Events...),
		ActiveCharge:        cloneCharge(g.ActiveCharge),
		BanishmentUsedToday: g.BanishmentUsedToday,
		PendingHunter:       g.PendingHunterID != "",
		MyResults:           results,
		ChargeSequence:      g.chargeSequence,
		CategoryCounts:      g.CategoryCounts(),
	}
	if keeper {
		state.Decisions = append([]KeeperDecision(nil), g.Decisions...)
		state.KeeperEvents = append([]Event(nil), g.keeperEvents...)
		state.CurrentPrompt = g.CurrentNightPrompt()
		state.NightPrompts = append([]NightPrompt(nil), g.nightPrompts...)
		state.NightPromptIndex = g.nightPromptIndex
		state.PendingHunterID = g.PendingHunterID
	}
	if viewerPlayerID != "" {
		if prompt := g.CurrentNightPrompt(); prompt != nil && prompt.PlayerID == viewerPlayerID {
			state.MyPrompt = prompt
		}
		if g.PendingHunterID == viewerPlayerID {
			state.PendingHunterID = g.PendingHunterID
		}
	}
	return state
}

func (g *Game) CategoryCounts() map[string]int {
	counts := map[string]int{"pack": 0, "villager": 0, "misled": 0}
	for _, player := range g.Players {
		role, ok := g.Setting.Role(player.Role)
		if !ok {
			continue
		}
		if role.Team == settings.TeamPack {
			counts["pack"]++
			continue
		}
		if role.Category == "misled" {
			counts["misled"]++
			continue
		}
		counts["villager"]++
	}
	return counts
}

func (g *Game) ViewerSnapshotWithKeeperReadonly(viewerPlayerID string, keeper, readonly bool) ViewerState {
	state := g.ViewerSnapshot(viewerPlayerID, keeper)
	if keeper || !readonly {
		return state
	}
	byID := make(map[string]*Player, len(g.Players))
	for _, player := range g.Players {
		byID[player.ID] = player
	}
	for i := range state.Players {
		player := byID[state.Players[i].ID]
		if player == nil {
			continue
		}
		state.Players[i].Role = player.Role
		state.Players[i].PerceivedRole = player.PerceivedRole
		state.Players[i].Effects = append([]Effect(nil), player.Effects...)
	}
	state.Decisions = append([]KeeperDecision(nil), g.Decisions...)
	state.KeeperEvents = append([]Event(nil), g.keeperEvents...)
	state.CurrentPrompt = g.CurrentNightPrompt()
	state.NightPrompts = append([]NightPrompt(nil), g.nightPrompts...)
	state.NightPromptIndex = g.nightPromptIndex
	state.PendingHunterID = g.PendingHunterID
	for _, result := range g.privateResults {
		state.MyResults = append(state.MyResults, ViewerResult{
			PlayerID: result.PlayerID,
			Role:     result.Role,
			TargetID: result.TargetID,
			Kind:     result.Kind,
			Value:    result.Value,
			Label:    result.Label,
			False:    result.False,
			Night:    result.Night,
		})
	}
	return state
}
