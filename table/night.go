package table

import (
	"context"
	"fmt"
	"sort"

	"app/settings"
)

type NightPrompt struct {
	PlayerID   string          `json:"player_id"`
	PlayerName string          `json:"player_name"`
	ActualRole settings.RoleID `json:"actual_role"`
	Role       settings.RoleID `json:"role"`
	Prompt     string          `json:"prompt"`
	CanSkip    bool            `json:"can_skip"`
	TargetIDs  []string        `json:"target_ids"`
}

type nightChoice struct {
	TargetID string
	Skipped  bool
}

type NightResult struct {
	Deaths          []string      `json:"deaths"`
	Protected       []string      `json:"protected"`
	Blocked         []string      `json:"blocked"`
	InfoResults     []InfoResult  `json:"info_results"`
	PendingHunterID string        `json:"pending_hunter_id,omitempty"`
	Winner          settings.Team `json:"winner,omitempty"`
	GameOver        bool          `json:"game_over"`
}

func (g *Game) beginNight() {
	g.clearExpiredEffects()
	g.nightPrompts = nil
	g.nightPromptIndex = 0
	g.nightChoices = map[string]nightChoice{}
	g.nightWoke = map[string]bool{}

	for _, roleID := range g.Setting.NightOrder {
		for _, player := range g.sortedPlayers() {
			if !player.Alive || player.EffectiveRole() != roleID {
				continue
			}
			if roleID == settings.RoleMedium && player.MediumUsed {
				continue
			}
			if roleID == settings.RoleAlphaWolf && player.AlphaUsed {
				continue
			}

			if roleID == settings.RoleWerewolf && g.Night == 1 {
				g.nightPrompts = append(g.nightPrompts, NightPrompt{
					PlayerID:   player.ID,
					PlayerName: player.Name,
					ActualRole: player.Role,
					Role:       roleID,
					Prompt:     "Wake and recognise your Pack. There is no kill on Night 1.",
					CanSkip:    true,
					TargetIDs:  nil,
				})
				g.nightWoke[player.ID] = true
				continue
			}

			targetIDs := g.nightTargetIDs(player, roleID)
			if roleID == settings.RoleMedium && len(targetIDs) == 0 {
				continue
			}
			canSkip := roleID == settings.RoleMedium || roleID == settings.RoleAlphaWolf || roleID == settings.RoleEmpath || len(targetIDs) == 0
			g.nightPrompts = append(g.nightPrompts, NightPrompt{
				PlayerID:   player.ID,
				PlayerName: player.Name,
				ActualRole: player.Role,
				Role:       roleID,
				Prompt:     nightPromptText(roleID),
				CanSkip:    canSkip,
				TargetIDs:  targetIDs,
			})
			g.nightWoke[player.ID] = true
		}
	}
}

func (g *Game) nightTargetIDs(player *Player, roleID settings.RoleID) []string {
	if roleID == settings.RoleEmpath {
		return nil
	}
	if roleID == settings.RoleMedium {
		ids := make([]string, 0)
		for _, other := range g.sortedPlayers() {
			if !other.Alive {
				ids = append(ids, other.ID)
			}
		}
		return ids
	}

	ids := make([]string, 0)
	for _, other := range g.sortedPlayers() {
		if !other.Alive || other.ID == player.ID {
			continue
		}
		if roleID == settings.RoleBodyguard && other.ID == player.BodyguardLastTarget {
			continue
		}
		ids = append(ids, other.ID)
	}
	return ids
}

func nightPromptText(roleID settings.RoleID) string {
	switch roleID {
	case settings.RoleSeer:
		return "Choose a living player to investigate."
	case settings.RoleBodyguard:
		return "Choose a living player to protect."
	case settings.RoleTracker:
		return "Choose a living player to watch."
	case settings.RoleMedium:
		return "Choose a dead player to learn about."
	case settings.RoleWerewolf:
		return "Choose a living player to kill."
	case settings.RoleAlphaWolf:
		return "Choose a living player to curse, or skip."
	case settings.RoleVenomfang:
		return "Choose a living player to poison tonight."
	case settings.RoleBrewer:
		return "Choose a living player to make drunk tonight."
	case settings.RoleEmpath:
		return "Wake and sense how many of your living neighbours are Pack."
	default:
		return "Choose a target."
	}
}

func (g *Game) CurrentNightPrompt() *NightPrompt {
	if g.Phase != PhaseNight || g.nightPromptIndex >= len(g.nightPrompts) {
		return nil
	}
	prompt := g.nightPrompts[g.nightPromptIndex]
	prompt.TargetIDs = append([]string(nil), prompt.TargetIDs...)
	return &prompt
}

func (g *Game) SubmitNightAction(playerID, targetID string) error {
	if g.Phase != PhaseNight {
		return fmt.Errorf("night actions are only allowed at night")
	}
	prompt := g.CurrentNightPrompt()
	if prompt == nil {
		return fmt.Errorf("there is no pending night action")
	}
	if prompt.PlayerID != playerID {
		return fmt.Errorf("it is not %s's night action", playerID)
	}
	if !containsString(prompt.TargetIDs, targetID) {
		return fmt.Errorf("invalid night target %q", targetID)
	}

	g.nightChoices[playerID] = nightChoice{TargetID: targetID}
	player := g.findPlayer(playerID)
	if player != nil {
		if prompt.Role == settings.RoleMedium {
			player.MediumUsed = true
		}
		if prompt.Role == settings.RoleAlphaWolf {
			player.AlphaUsed = true
		}
		targetName := targetID
		if target := g.findPlayer(targetID); target != nil {
			targetName = target.Name
		}
		g.addKeeperEvent("keeper_action", playerID, targetID, fmt.Sprintf("%s woke as %s and chose %s.", player.Name, g.roleName(prompt.Role), targetName), map[string]any{"role": string(prompt.Role)})
	}
	g.nightPromptIndex++
	return nil
}

func (g *Game) SkipNightAction(playerID string) error {
	if g.Phase != PhaseNight {
		return fmt.Errorf("night actions are only allowed at night")
	}
	prompt := g.CurrentNightPrompt()
	if prompt == nil {
		return fmt.Errorf("there is no pending night action")
	}
	if prompt.PlayerID != playerID {
		return fmt.Errorf("it is not %s's night action", playerID)
	}
	if !prompt.CanSkip {
		return fmt.Errorf("%s cannot skip this night action", playerID)
	}

	g.nightChoices[playerID] = nightChoice{Skipped: true}
	if player := g.findPlayer(playerID); player != nil {
		message := fmt.Sprintf("%s woke as %s and did not act.", player.Name, g.roleName(prompt.Role))
		if prompt.Role == settings.RoleEmpath {
			message = fmt.Sprintf("%s woke as Empath and read the room.", player.Name)
		}
		if prompt.Role == settings.RoleWerewolf && g.Night == 1 {
			message = fmt.Sprintf("%s woke as Werewolf and learned the Pack. No kill on Night 1.", player.Name)
		}
		g.addKeeperEvent("keeper_action", playerID, "", message, map[string]any{"role": string(prompt.Role)})
	}
	g.nightPromptIndex++
	return nil
}

func (g *Game) NightReady() bool {
	return g.Phase == PhaseNight && g.nightPromptIndex >= len(g.nightPrompts)
}

func (g *Game) ResolveNight(ctx context.Context) (NightResult, error) {
	if g.Phase != PhaseNight {
		return NightResult{}, fmt.Errorf("night can only be resolved at night")
	}
	if !g.NightReady() {
		return NightResult{}, fmt.Errorf("night actions are still pending")
	}

	blockedNow := map[string]bool{}
	for _, player := range g.sortedPlayers() {
		if g.playerHasActiveEffect(player) {
			blockedNow[player.ID] = true
		}
	}
	blocked := map[string]bool{}
	for _, prompt := range g.nightPrompts {
		actor := g.findPlayer(prompt.PlayerID)
		if actor == nil {
			continue
		}
		if blockedNow[actor.ID] {
			blocked[actor.ID] = true
			continue
		}
		choice := g.nightChoices[actor.ID]
		if choice.Skipped || choice.TargetID == "" {
			continue
		}
		target := g.findPlayer(choice.TargetID)
		if target == nil {
			continue
		}
		switch actor.Role {
		case settings.RoleAlphaWolf:
			blockedNow[target.ID] = true
			g.addKeeperEvent("keeper_effect", actor.ID, target.ID, fmt.Sprintf("%s cursed %s.", actor.Name, target.Name), map[string]any{"effect": "cursed"})
		case settings.RoleVenomfang:
			g.applyEffect(target, EffectPoisoned, actor.ID, false)
			blockedNow[target.ID] = true
			g.addKeeperEvent("keeper_effect", actor.ID, target.ID, fmt.Sprintf("%s poisoned %s.", actor.Name, target.Name), map[string]any{"effect": string(EffectPoisoned)})
		case settings.RoleBrewer:
			g.applyEffect(target, EffectDrunk, actor.ID, false)
			blockedNow[target.ID] = true
			g.addKeeperEvent("keeper_effect", actor.ID, target.ID, fmt.Sprintf("%s made %s Drunk.", actor.Name, target.Name), map[string]any{"effect": string(EffectDrunk)})
		}
	}

	protected := map[string]bool{}
	for _, player := range g.sortedPlayers() {
		if player.Role != settings.RoleBodyguard || blocked[player.ID] {
			continue
		}
		choice := g.nightChoices[player.ID]
		if choice.Skipped || choice.TargetID == "" {
			continue
		}
		protected[choice.TargetID] = true
		player.BodyguardLastTarget = choice.TargetID
	}

	kills := map[string]bool{}
	for _, player := range g.sortedPlayers() {
		if g.Night == 1 || player.Role != settings.RoleWerewolf || blocked[player.ID] {
			continue
		}
		choice := g.nightChoices[player.ID]
		if choice.Skipped || choice.TargetID == "" {
			continue
		}
		if !protected[choice.TargetID] {
			kills[choice.TargetID] = true
		}
	}

	infoResults := make([]InfoResult, 0)
	for _, player := range g.sortedPlayers() {
		roleID := player.EffectiveRole()
		targetID := ""
		switch roleID {
		case settings.RoleSeer, settings.RoleTracker, settings.RoleMedium:
			choice := g.nightChoices[player.ID]
			if choice.Skipped || choice.TargetID == "" {
				continue
			}
			targetID = choice.TargetID
		case settings.RoleEmpath:
		default:
			continue
		}
		result, err := g.resolveInfoResult(ctx, player, roleID, targetID, blocked[player.ID])
		if err != nil {
			return NightResult{}, err
		}
		infoResults = append(infoResults, result)
		g.privateResults = append(g.privateResults, result)
	}

	deaths := make([]string, 0)
	for _, player := range g.sortedPlayers() {
		if !kills[player.ID] {
			continue
		}
		player.Alive = false
		deaths = append(deaths, player.ID)
		g.addEvent("death", "", player.ID, fmt.Sprintf("%s died during the night.", player.Name), nil)
	}
	if len(deaths) == 0 {
		g.addEvent("no_death", "", "", "Dawn breaks with no deaths.", nil)
	}
	for _, deathID := range deaths {
		g.applyWretchCurse(g.findPlayer(deathID))
	}

	g.Phase = PhaseDawn
	g.PendingHunterID = ""
	for _, deathID := range deaths {
		dead := g.findPlayer(deathID)
		if dead != nil && dead.Role == settings.RoleHunter && len(g.alivePlayers()) > 0 {
			g.PendingHunterID = dead.ID
			break
		}
	}

	result := NightResult{
		Deaths:          deaths,
		Protected:       sortedStringSet(protected),
		Blocked:         sortedStringSet(blocked),
		InfoResults:     infoResults,
		PendingHunterID: g.PendingHunterID,
	}
	if g.PendingHunterID == "" {
		result.Winner = g.checkWin()
	}
	result.GameOver = g.Status == StatusFinished
	result.Winner = g.Winner
	return result, nil
}

func (g *Game) resolveInfoResult(ctx context.Context, player *Player, roleID settings.RoleID, targetID string, blocked bool) (InfoResult, error) {
	genuine := player.Role == roleID && player.Role != settings.RoleAmnesiac && !blocked
	if genuine {
		switch roleID {
		case settings.RoleSeer:
			target, err := g.requirePlayer(targetID)
			if err != nil {
				return InfoResult{}, err
			}
			value := "village"
			label := "No shadow clings to them"
			if g.hasShadowReading(target) {
				value = "pack"
				label = "A shadow hangs over them"
			}
			return InfoResult{PlayerID: player.ID, Role: roleID, TargetID: targetID, Kind: "seer", Value: value, Label: label, Night: g.Night}, nil
		case settings.RoleTracker:
			target, err := g.requirePlayer(targetID)
			if err != nil {
				return InfoResult{}, err
			}
			if g.unclearTrail(target) {
				return InfoResult{PlayerID: player.ID, Role: roleID, TargetID: targetID, Kind: "tracker", Value: "unclear", Label: "The trail is hard to read", Night: g.Night}, nil
			}
			value := "did_not_wake"
			label := "They did not stir"
			if g.nightWoke[targetID] {
				value = "woke"
				label = "They left tracks in the night"
			}
			return InfoResult{PlayerID: player.ID, Role: roleID, TargetID: targetID, Kind: "tracker", Value: value, Label: label, Night: g.Night}, nil
		case settings.RoleMedium:
			target, err := g.requirePlayer(targetID)
			if err != nil {
				return InfoResult{}, err
			}
			value := "quiet"
			label := "They rested quietly"
			if g.roleActsAtNight(target.EffectiveRole()) {
				value = "walked"
				label = "They walked in the night"
			}
			return InfoResult{PlayerID: player.ID, Role: roleID, TargetID: targetID, Kind: "medium", Value: value, Label: label, Night: g.Night}, nil
		case settings.RoleEmpath:
			value := "clear"
			label := "Your neighbours seem clear"
			if g.empathHasShadowNeighbour(player) {
				value = "shadow"
				label = "A shadow touches your neighbours"
			}
			return InfoResult{PlayerID: player.ID, Role: roleID, Kind: "empath", Value: value, Label: label, Night: g.Night}, nil
		}
	}

	options := g.infoOptions(roleID)
	ruling := Ruling{
		ID:       fmt.Sprintf("%s-n%d-%s-info", g.ID, g.Night, player.ID),
		GameID:   g.ID,
		PlayerID: player.ID,
		Kind:     "info_result",
		Prompt:   fmt.Sprintf("Choose the result %s receives from their %s ability.", player.Name, g.roleName(roleID)),
		Options:  options,
	}
	option, err := g.resolveRuling(ctx, ruling)
	if err != nil {
		return InfoResult{}, err
	}
	return InfoResult{
		PlayerID: player.ID,
		Role:     roleID,
		TargetID: targetID,
		Kind:     string(roleID),
		Value:    option.Key,
		Label:    option.Label,
		False:    true,
		Night:    g.Night,
	}, nil
}

func (g *Game) infoOptions(roleID settings.RoleID) []RulingOption {
	switch roleID {
	case settings.RoleSeer:
		return []RulingOption{
			{Key: "pack", Label: "A shadow hangs over them"},
			{Key: "village", Label: "No shadow clings to them"},
			{Key: "unclear", Label: "The omen is clouded"},
		}
	case settings.RoleTracker:
		return []RulingOption{
			{Key: "woke", Label: "They left tracks in the night"},
			{Key: "did_not_wake", Label: "They did not stir"},
			{Key: "unclear", Label: "The trail is hard to read"},
		}
	case settings.RoleMedium:
		return []RulingOption{
			{Key: "walked", Label: "They walked in the night"},
			{Key: "quiet", Label: "They rested quietly"},
			{Key: "silent", Label: "The grave gives no answer"},
		}
	case settings.RoleEmpath:
		return []RulingOption{
			{Key: "shadow", Label: "A shadow touches your neighbours"},
			{Key: "clear", Label: "Your neighbours seem clear"},
			{Key: "unclear", Label: "The sense is clouded"},
		}
	default:
		return nil
	}
}

func sortedStringSet(values map[string]bool) []string {
	out := make([]string, 0, len(values))
	for value := range values {
		out = append(out, value)
	}
	sort.Strings(out)
	return out
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
