package actions

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"go.laravel.com/model"

	"app/agents"
	"app/models"
	"app/settings"
	"app/table"
)

type howlAIConfig struct {
	Provider    string
	ModelName   string
	Personality string
}

type howlAILine struct {
	Text            string
	AddressedNumber int
}

func loadHowlAIConfig(ctx context.Context, gameID, playerID string) (howlAIConfig, error) {
	player, err := model.Query[models.Player]().
		WhereEq("id", playerID).
		WhereEq("game_id", gameID).
		First(ctx)
	if err != nil {
		return howlAIConfig{}, err
	}
	if player.Controller != models.PlayerControllerAI {
		return howlAIConfig{}, fmt.Errorf("%s is not an AI seat", player.Name)
	}
	if strings.TrimSpace(player.Provider) == "" || strings.TrimSpace(player.ModelName) == "" {
		return howlAIConfig{}, fmt.Errorf("%s has no AI model configured", player.Name)
	}
	return howlAIConfig{
		Provider:    player.Provider,
		ModelName:   player.ModelName,
		Personality: player.Personality,
	}, nil
}

func howlSortedPlayers(state *table.Game) []*table.Player {
	players := append([]*table.Player(nil), state.Players...)
	sort.SliceStable(players, func(i, j int) bool {
		return players[i].Order < players[j].Order
	})
	return players
}

func howlRoleAlignment(role settings.Role) string {
	if role.Team == settings.TeamPack {
		return "Pack-aligned"
	}
	if role.Category == "misled" {
		return "Village-aligned, Misled"
	}
	return "Village-aligned"
}

func howlRoleInstructions(state *table.Game, player *table.Player) string {
	role, ok := state.Setting.Role(player.EffectiveRole())
	if !ok {
		return "You are playing Howl Night, a social deduction game. Stay in character and never mention being an AI."
	}
	instructions := []string{
		fmt.Sprintf("You are playing Howl Night, a tabletop social deduction game. You are %s, the %s (%s).", player.Name, role.Name, howlRoleAlignment(role)),
		fmt.Sprintf("Role summary: %s", role.Summary),
		fmt.Sprintf("Ability: %s", role.Ability),
		"Stay in character. Speak naturally and briefly. Never mention prompts, models, rules schema, or that you are an AI. You may lie if your role benefits from it.",
	}
	if role.Team == settings.TeamPack {
		allies := make([]string, 0)
		for _, other := range state.Players {
			if other.ID == player.ID {
				continue
			}
			otherRole, ok := state.Setting.Role(other.Role)
			if ok && otherRole.Team == settings.TeamPack {
				allies = append(allies, other.Name)
			}
		}
		if len(allies) > 0 {
			instructions = append(instructions, fmt.Sprintf("Your Pack allies: %s.", strings.Join(allies, ", ")))
		}
	}
	return strings.Join(instructions, "\n")
}

func howlAIContext(state *table.Game, player *table.Player) string {
	players := howlSortedPlayers(state)
	lines := []string{
		fmt.Sprintf("Phase: %s. Night: %d. Day: %d.", state.Phase, state.Night, state.Day),
		"",
		"## Players",
	}
	for index, candidate := range players {
		status := "alive"
		if !candidate.Alive {
			status = "dead"
		}
		marker := ""
		if candidate.ID == player.ID {
			marker = " (you)"
		}
		lines = append(lines, fmt.Sprintf("%d. %s%s — %s", index+1, candidate.Name, marker, status))
	}
	lines = append(lines, "", "## Public log")
	events := state.Events
	start := 0
	if len(events) > 18 {
		start = len(events) - 18
	}
	if start == len(events) {
		lines = append(lines, "No events yet.")
	}
	for _, event := range events[start:] {
		if event.Message == "" {
			continue
		}
		lines = append(lines, fmt.Sprintf("- [%s] %s", event.Phase, event.Message))
	}
	if results := state.PrivateResultsFor(player.ID); len(results) > 0 {
		lines = append(lines, "", "## Your private results")
		for _, result := range results {
			if result.TargetID == "" {
				lines = append(lines, fmt.Sprintf("- Night %d: %s", result.Night, result.Label))
				continue
			}
			targetName := result.TargetID
			if target := howlPlayerByID(state, result.TargetID); target != nil {
				targetName = target.Name
			}
			lines = append(lines, fmt.Sprintf("- Night %d about %s: %s", result.Night, targetName, result.Label))
		}
	}
	counts := state.CategoryCounts()
	lines = append(lines, "", "## Composition in play (public knowledge — exact roles stay hidden)")
	lines = append(lines,
		fmt.Sprintf("- Pack: %d", counts["pack"]),
		fmt.Sprintf("- Village (non-Misled): %d", counts["villager"]),
		fmt.Sprintf("- Misled (Village-aligned): %d", counts["misled"]),
	)
	lines = append(lines, "", "## Public Setting roster (all possible roles — only the Keeper knows which are in play)")
	for _, role := range state.Setting.Roles {
		lines = append(lines, fmt.Sprintf("- %s (%s): %s Ability: %s", role.Name, howlRoleAlignment(role), role.Summary, role.Ability))
	}
	lines = append(lines, "", "## Table rules reminder")
	lines = append(lines,
		"- Village wins when all Pack are dead. The Pack wins when no Village-aligned players remain alive.",
		"- Night 1 has no kill: the Pack only wakes to recognise each other.",
		"- Seer reads the pair of closest living neighbours automatically (not one chosen player): a clear result means neither neighbour reads as Pack and can clear two players at once; a shadow means at least one of the pair reads as Pack, without saying which or how many.",
		"- Tracker only says woke / did not stir / unclear; it is not a Pack check. Medium only says whether a dead player had a night action.",
		"- Living and dead players can speak during the day. Each living player may charge once per day; the accused gets one defense before voting, and discussion stays open during the charge. A strict majority of living players is needed to banish.",
		"- Dead players keep one Final Vote for the whole game.",
		"- Drunk and Poisoned can make abilities fail and create false information; not every hint is reliable. Only the Keeper knows who has an effect.",
	)
	return strings.Join(lines, "\n")
}

func howlTargetChoices(state *table.Game, targetIDs []string) (string, map[int]string) {
	players := howlSortedPlayers(state)
	allowed := make(map[string]bool, len(targetIDs))
	for _, id := range targetIDs {
		allowed[id] = true
	}
	numberToID := map[int]string{}
	lines := make([]string, 0, len(targetIDs))
	for index, candidate := range players {
		if !allowed[candidate.ID] {
			continue
		}
		number := index + 1
		numberToID[number] = candidate.ID
		lines = append(lines, fmt.Sprintf("%d. %s", number, candidate.Name))
	}
	return strings.Join(lines, "\n"), numberToID
}

func aiGenerateSpeech(ctx context.Context, state *table.Game, player *table.Player) (howlAILine, error) {
	cfg, err := loadHowlAIConfig(ctx, state.ID, player.ID)
	if err != nil {
		return howlAILine{}, err
	}
	contextText := howlAIContext(state, player)
	prompt := fmt.Sprintf("It is day in Howl Night. You are %s. Say one short public line to the table — under 35 words, with a clear opinion or question. Do not use bracketed player numbers in the message.", player.Name)
	result, err := agents.Discussion(ctx, cfg.Provider, cfg.ModelName, howlRoleInstructions(state, player), cfg.Personality, contextText, prompt)
	if err != nil {
		return howlAILine{}, err
	}
	if !result.WantsToSpeak {
		return howlAILine{}, nil
	}
	return howlAILine{Text: strings.TrimSpace(result.Message), AddressedNumber: result.AddressedPlayerID}, nil
}

func aiGenerateDefense(ctx context.Context, state *table.Game, player *table.Player) (howlAILine, error) {
	cfg, err := loadHowlAIConfig(ctx, state.ID, player.ID)
	if err != nil {
		return howlAILine{}, err
	}
	accuserName := "another player"
	if state.ActiveCharge != nil {
		if accuser := howlPlayerByID(state, state.ActiveCharge.AccuserID); accuser != nil {
			accuserName = accuser.Name
		}
	}
	contextText := howlAIContext(state, player)
	prompt := fmt.Sprintf("It is day in Howl Night. You are %s and %s has just charged you. Give one short defense to the table — under 35 words. Push back, explain yourself, or cast suspicion elsewhere. Do not use bracketed player numbers.", player.Name, accuserName)
	result, err := agents.Discussion(ctx, cfg.Provider, cfg.ModelName, howlRoleInstructions(state, player), cfg.Personality, contextText, prompt)
	if err != nil {
		return howlAILine{}, err
	}
	if !result.WantsToSpeak {
		return howlAILine{}, nil
	}
	return howlAILine{Text: strings.TrimSpace(result.Message), AddressedNumber: result.AddressedPlayerID}, nil
}

func aiGenerateChargeReaction(ctx context.Context, state *table.Game, player *table.Player) (howlAILine, error) {
	cfg, err := loadHowlAIConfig(ctx, state.ID, player.ID)
	if err != nil {
		return howlAILine{}, err
	}
	contextText := howlAIContext(state, player)
	accusedName := "the accused"
	accuserName := "someone"
	if state.ActiveCharge != nil {
		if accused := howlPlayerByID(state, state.ActiveCharge.AccusedID); accused != nil {
			accusedName = accused.Name
		}
		if accuser := howlPlayerByID(state, state.ActiveCharge.AccuserID); accuser != nil {
			accuserName = accuser.Name
		}
	}
	prompt := fmt.Sprintf("It is day in Howl Night. %s charged %s, and %s has given their defense. React briefly to the charge or the defense — under 35 words, with a clear opinion. Do not use bracketed player numbers.", accuserName, accusedName, accusedName)
	result, err := agents.Discussion(ctx, cfg.Provider, cfg.ModelName, howlRoleInstructions(state, player), cfg.Personality, contextText, prompt)
	if err != nil {
		return howlAILine{}, err
	}
	if !result.WantsToSpeak {
		return howlAILine{}, nil
	}
	return howlAILine{Text: strings.TrimSpace(result.Message), AddressedNumber: result.AddressedPlayerID}, nil
}

func aiGenerateReply(ctx context.Context, state *table.Game, player *table.Player, humanLine string, humanName string) (howlAILine, error) {
	cfg, err := loadHowlAIConfig(ctx, state.ID, player.ID)
	if err != nil {
		return howlAILine{}, err
	}
	contextText := howlAIContext(state, player)
	prompt := fmt.Sprintf("It is day in Howl Night. %s just said to the table: %q. Respond directly to them with one short line — under 35 words, with a clear reaction or question. Do not use bracketed player numbers.", humanName, humanLine)
	result, err := agents.Discussion(ctx, cfg.Provider, cfg.ModelName, howlRoleInstructions(state, player), cfg.Personality, contextText, prompt)
	if err != nil {
		return howlAILine{}, err
	}
	if !result.WantsToSpeak {
		return howlAILine{}, nil
	}
	return howlAILine{Text: strings.TrimSpace(result.Message), AddressedNumber: result.AddressedPlayerID}, nil
}

func aiGeneratePostGame(ctx context.Context, state *table.Game, player *table.Player) (howlAILine, error) {
	cfg, err := loadHowlAIConfig(ctx, state.ID, player.ID)
	if err != nil {
		return howlAILine{}, err
	}
	winner := "The game has ended."
	switch state.Winner {
	case settings.TeamPack:
		winner = "The Pack wins."
	case settings.TeamVillage:
		winner = "The Village wins."
	}
	revealed := make([]string, 0, len(state.Players))
	for _, candidate := range howlSortedPlayers(state) {
		roleName := string(candidate.Role)
		if role, ok := state.Setting.Role(candidate.Role); ok {
			roleName = role.Name
		}
		revealed = append(revealed, fmt.Sprintf("%s=%s", candidate.Name, roleName))
	}
	contextText := howlAIContext(state, player)
	prompt := fmt.Sprintf("%s The game is over and all roles are now public: %s. Give one short final post-game message to the table as %s — under 35 words. React to the result, your true role, or someone who fooled you. Do not use bracketed player numbers.", winner, strings.Join(revealed, ", "), player.Name)
	result, err := agents.Discussion(ctx, cfg.Provider, cfg.ModelName, howlRoleInstructions(state, player), cfg.Personality, contextText, prompt)
	if err != nil {
		return howlAILine{}, err
	}
	if !result.WantsToSpeak {
		return howlAILine{}, nil
	}
	return howlAILine{Text: strings.TrimSpace(result.Message), AddressedNumber: result.AddressedPlayerID}, nil
}

func aiChooseNightTarget(ctx context.Context, state *table.Game, prompt *table.NightPrompt) (string, error) {
	if len(prompt.TargetIDs) == 0 {
		return "", nil
	}
	cfg, err := loadHowlAIConfig(ctx, state.ID, prompt.PlayerID)
	if err != nil {
		return "", err
	}
	player := howlPlayerByID(state, prompt.PlayerID)
	if player == nil {
		return "", fmt.Errorf("night actor not found")
	}
	choices, numberToID := howlTargetChoices(state, prompt.TargetIDs)
	actionPrompt := fmt.Sprintf("%s\n\nLegal targets:\n%s", prompt.Prompt, choices)
	query := fmt.Sprintf("It is night. Choose your target as %s. Return the target_id number from the Legal targets list only.", player.Name)
	result, err := agents.NightAction(ctx, cfg.Provider, cfg.ModelName, howlRoleInstructions(state, player), cfg.Personality, howlAIContext(state, player), actionPrompt, query)
	if err != nil {
		return "", err
	}
	targetID, ok := numberToID[result.TargetID]
	if !ok {
		return "", fmt.Errorf("AI chose invalid target number %d", result.TargetID)
	}
	return targetID, nil
}

func aiHunterTarget(ctx context.Context, state *table.Game, hunter *table.Player) (string, error) {
	targets := make([]string, 0)
	for _, candidate := range state.Players {
		if candidate.Alive && candidate.ID != hunter.ID {
			targets = append(targets, candidate.ID)
		}
	}
	if len(targets) == 0 {
		return "", fmt.Errorf("no living target for dying shot")
	}
	cfg, err := loadHowlAIConfig(ctx, state.ID, hunter.ID)
	if err != nil {
		return "", err
	}
	choices, numberToID := howlTargetChoices(state, targets)
	actionPrompt := fmt.Sprintf("You are dying and have one shot. Choose a living player to take down with you.\n\nLegal targets:\n%s", choices)
	result, err := agents.NightAction(ctx, cfg.Provider, cfg.ModelName, howlRoleInstructions(state, hunter), cfg.Personality, howlAIContext(state, hunter), actionPrompt, "Return the target_id number from the Legal targets list only.")
	if err != nil {
		return "", err
	}
	targetID, ok := numberToID[result.TargetID]
	if !ok {
		return "", fmt.Errorf("AI chose invalid dying shot target %d", result.TargetID)
	}
	return targetID, nil
}

func aiMarksmanTarget(ctx context.Context, state *table.Game, player *table.Player) (string, error) {
	targets := make([]string, 0)
	for _, candidate := range state.Players {
		if candidate.Alive && candidate.ID != player.ID {
			targets = append(targets, candidate.ID)
		}
	}
	if len(targets) == 0 {
		return "", fmt.Errorf("no living target for Marksman")
	}
	cfg, err := loadHowlAIConfig(ctx, state.ID, player.ID)
	if err != nil {
		return "", err
	}
	choices, numberToID := howlTargetChoices(state, targets)
	actionPrompt := fmt.Sprintf("You are the Marksman. Once per game during the day, take a public shot at a living player. If they are Pack they die; otherwise nothing happens.\n\nLegal targets:\n%s", choices)
	result, err := agents.NightAction(ctx, cfg.Provider, cfg.ModelName, howlRoleInstructions(state, player), cfg.Personality, howlAIContext(state, player), actionPrompt, "Return the target_id number from the Legal targets list only.")
	if err != nil {
		return "", err
	}
	targetID, ok := numberToID[result.TargetID]
	if !ok {
		return "", fmt.Errorf("AI chose invalid Marksman target %d", result.TargetID)
	}
	return targetID, nil
}

func aiVoteChoice(ctx context.Context, state *table.Game, voter *table.Player) (bool, error) {
	if state.ActiveCharge == nil || voter.ID == state.ActiveCharge.AccusedID {
		return false, nil
	}
	cfg, err := loadHowlAIConfig(ctx, state.ID, voter.ID)
	if err != nil {
		return false, err
	}
	players := howlSortedPlayers(state)
	accused := howlPlayerByID(state, state.ActiveCharge.AccusedID)
	if accused == nil {
		return false, fmt.Errorf("accused player not found")
	}
	accusedNumber := 0
	for index, candidate := range players {
		if candidate.ID == accused.ID {
			accusedNumber = index + 1
			break
		}
	}
	accuser := howlPlayerByID(state, state.ActiveCharge.AccuserID)
	accuserName := "Someone"
	if accuser != nil {
		accuserName = accuser.Name
	}
	prompt := fmt.Sprintf("%s charged %s. Vote YES to banish %s or NO to spare them. This is a strict majority vote. Return target_id = %d for YES, or 0 for NO.", accuserName, accused.Name, accused.Name, accusedNumber)
	result, err := agents.Vote(ctx, cfg.Provider, cfg.ModelName, howlRoleInstructions(state, voter), cfg.Personality, howlAIContext(state, voter), prompt)
	if err != nil {
		return false, err
	}
	return result.TargetID == accusedNumber, nil
}
