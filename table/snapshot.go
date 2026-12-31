package table

import (
	"fmt"

	"app/settings"
)

type NightChoiceSnapshot struct {
	TargetID string `json:"target_id"`
	Skipped  bool   `json:"skipped"`
}

type GameSnapshot struct {
	ID                  string                         `json:"id"`
	SettingID           string                         `json:"setting_id"`
	Status              Status                         `json:"status"`
	Phase               Phase                          `json:"phase"`
	Night               int                            `json:"night"`
	Day                 int                            `json:"day"`
	Winner              settings.Team                  `json:"winner,omitempty"`
	Players             []Player                       `json:"players"`
	Events              []Event                        `json:"events"`
	KeeperEvents        []Event                        `json:"keeper_events,omitempty"`
	Decisions           []KeeperDecision               `json:"decisions"`
	ActiveCharge        *Charge                        `json:"active_charge,omitempty"`
	BanishmentUsedToday bool                           `json:"banishment_used_today"`
	PendingHunterID     string                         `json:"pending_hunter_id,omitempty"`
	PrivateResults      []InfoResult                   `json:"private_results,omitempty"`
	ChargeSequence      int                            `json:"charge_sequence"`
	NightPrompts        []NightPrompt                  `json:"night_prompts,omitempty"`
	NightPromptIndex    int                            `json:"night_prompt_index"`
	NightChoices        map[string]NightChoiceSnapshot `json:"night_choices,omitempty"`
	NightWoke           map[string]bool                `json:"night_woke,omitempty"`
	EventSequence       int                            `json:"event_sequence"`
}

func (g *Game) Snapshot() GameSnapshot {
	players := make([]Player, 0, len(g.Players))
	for _, player := range g.Players {
		if player != nil {
			players = append(players, *player)
		}
	}
	choices := make(map[string]NightChoiceSnapshot, len(g.nightChoices))
	for id, choice := range g.nightChoices {
		choices[id] = NightChoiceSnapshot{TargetID: choice.TargetID, Skipped: choice.Skipped}
	}
	return GameSnapshot{
		ID:                  g.ID,
		SettingID:           g.Setting.ID,
		Status:              g.Status,
		Phase:               g.Phase,
		Night:               g.Night,
		Day:                 g.Day,
		Winner:              g.Winner,
		Players:             players,
		Events:              append([]Event(nil), g.Events...),
		KeeperEvents:        append([]Event(nil), g.keeperEvents...),
		Decisions:           append([]KeeperDecision(nil), g.Decisions...),
		ActiveCharge:        cloneCharge(g.ActiveCharge),
		BanishmentUsedToday: g.BanishmentUsedToday,
		PendingHunterID:     g.PendingHunterID,
		PrivateResults:      append([]InfoResult(nil), g.privateResults...),
		ChargeSequence:      g.chargeSequence,
		NightPrompts:        append([]NightPrompt(nil), g.nightPrompts...),
		NightPromptIndex:    g.nightPromptIndex,
		NightChoices:        choices,
		NightWoke:           copyBoolMap(g.nightWoke),
		EventSequence:       g.eventSequence,
	}
}

func RestoreSnapshot(snapshot GameSnapshot, setting settings.Setting, keeper Keeper) (*Game, error) {
	if snapshot.SettingID != "" && snapshot.SettingID != setting.ID {
		return nil, fmt.Errorf("snapshot setting %q does not match %q", snapshot.SettingID, setting.ID)
	}
	if len(snapshot.Players) < setting.MinPlayers || len(snapshot.Players) > setting.MaxPlayers {
		return nil, fmt.Errorf("snapshot has %d players, setting %s expects %d-%d", len(snapshot.Players), setting.ID, setting.MinPlayers, setting.MaxPlayers)
	}
	if keeper == nil {
		keeper = FirstChoiceKeeper{}
	}
	g := &Game{
		ID:                  snapshot.ID,
		Setting:             setting,
		Status:              snapshot.Status,
		Phase:               snapshot.Phase,
		Night:               snapshot.Night,
		Day:                 snapshot.Day,
		Winner:              snapshot.Winner,
		Events:              append([]Event(nil), snapshot.Events...),
		keeperEvents:        append([]Event(nil), snapshot.KeeperEvents...),
		Decisions:           append([]KeeperDecision(nil), snapshot.Decisions...),
		ActiveCharge:        cloneCharge(snapshot.ActiveCharge),
		BanishmentUsedToday: snapshot.BanishmentUsedToday,
		PendingHunterID:     snapshot.PendingHunterID,
		keeper:              keeper,
		privateResults:      append([]InfoResult(nil), snapshot.PrivateResults...),
		chargeSequence:      snapshot.ChargeSequence,
		nightPrompts:        append([]NightPrompt(nil), snapshot.NightPrompts...),
		nightPromptIndex:    snapshot.NightPromptIndex,
		nightChoices:        make(map[string]nightChoice, len(snapshot.NightChoices)),
		nightWoke:           copyBoolMap(snapshot.NightWoke),
		eventSequence:       snapshot.EventSequence,
	}
	for i := range snapshot.Players {
		player := snapshot.Players[i]
		g.Players = append(g.Players, &player)
	}
	for id, choice := range snapshot.NightChoices {
		g.nightChoices[id] = nightChoice{TargetID: choice.TargetID, Skipped: choice.Skipped}
	}
	return g, nil
}

func cloneCharge(charge *Charge) *Charge {
	if charge == nil {
		return nil
	}
	clone := &Charge{
		Sequence:  charge.Sequence,
		AccuserID: charge.AccuserID,
		AccusedID: charge.AccusedID,
		Votes:     make(map[string]Vote, len(charge.Votes)),
		Defended:  charge.Defended,
	}
	for id, vote := range charge.Votes {
		clone.Votes[id] = vote
	}
	return clone
}

func copyBoolMap(source map[string]bool) map[string]bool {
	if source == nil {
		return map[string]bool{}
	}
	copied := make(map[string]bool, len(source))
	for key, value := range source {
		copied[key] = value
	}
	return copied
}
