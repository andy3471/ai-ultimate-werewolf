package game

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"go.laravel.com/model"

	"app/models"
)

type GameContext struct {
	roles *RoleRegistry
}

func NewGameContext(roles *RoleRegistry) *GameContext {
	return &GameContext{roles: roles}
}

func (c *GameContext) BuildForPlayer(ctx context.Context, game *models.Game, player *models.Player) (string, error) {
	players, err := loadPlayers(ctx, game.ID)
	if err != nil {
		return "", err
	}
	game.Players = players

	events, err := loadEventsWithRelations(ctx, game.ID)
	if err != nil {
		return "", err
	}

	sections := []string{
		c.buildGameOverview(ctx, game, player),
		c.buildSameDayAfterTrialReminder(ctx, game),
		c.buildRulesReference(),
		c.buildRolesInPlay(game),
		c.buildRoleReference(game),
		c.buildPlayerList(game, player),
	}
	roleKnowledge, err := c.buildRoleKnowledge(ctx, game, player)
	if err != nil {
		return "", err
	}
	votingMemory, err := c.buildVotingMemory(ctx, game, player, events)
	if err != nil {
		return "", err
	}
	history := c.buildHistory(events, player)
	sections = append(sections, roleKnowledge, votingMemory, history)

	filtered := make([]string, 0, len(sections))
	for _, section := range sections {
		if section != "" {
			filtered = append(filtered, section)
		}
	}

	return strings.Join(filtered, "\n\n"), nil
}

func (c *GameContext) buildGameOverview(ctx context.Context, game *models.Game, player *models.Player) string {
	alive, _ := model.Query[models.Player]().WhereEq("game_id", game.ID).WhereEq("is_alive", true).Count(ctx)
	total, _ := model.Query[models.Player]().WhereEq("game_id", game.ID).Count(ctx)
	roleValue := ""
	if player.Role != nil {
		roleValue = string(*player.Role)
	}

	return fmt.Sprintf(`## Game State
- Round: %d
- Current Phase: %s
- Rule Reminder: There is no werewolf kill on Night 1. Werewolf kills begin on Night 2.
- Players Alive: %d / %d
- Players Dead: %d
- Your Name: %s
- Your Role: %s`, game.Round, game.Phase.Label(), alive, total, total-alive, player.Name, roleValue)
}

func (c *GameContext) buildSameDayAfterTrialReminder(ctx context.Context, game *models.Game) string {
	if game.Phase != models.PhaseDayDiscussion {
		return ""
	}

	spared, err := hasEvent(ctx, game.ID, game.Round, "day_voting", "no_elimination")
	if err != nil || !spared {
		return ""
	}

	return `## Same-day discussion (trial spared — no new night)
A **trial vote already spared** someone this round, and the village returned to **discussion the same day**. **No night or dawn has occurred since the earlier morning** in this round. In your public reasoning, **do not** claim "another peaceful night", "last night again", or otherwise imply a new overnight period. Anchor your points in **trial defenses, votes, nominations, and prior discussion** from the log.`
}

func (c *GameContext) buildRulesReference() string {
	return `## Game Rules
- Objective: Village wins by eliminating all werewolves. Werewolves win when they equal or outnumber the village.
- Night order: Werewolves -> Seer -> Bodyguard, then Dawn resolves outcomes.
- Night 1 exception: Werewolves only identify each other; there is NO werewolf kill on Night 1.
- Bodyguard rule: The Bodyguard cannot protect the same player on consecutive nights.
- Day flow: Discussion -> nominations -> latest nominee awaits a second -> defense (accused + one responder) -> trial YES/NO vote.
- Nomination pressure: During nomination windows, players may choose to continue discussion instead of nominating.
- Consequence of stalling: If the village does not produce a valid nomination/second/vote outcome in time, the day can end with no elimination.
- Failed trial: If the vote spares the accused, discussion continues the **same day** with no new night until dusk ends the day.
- Voting rule: Strict majority of all living players must vote YES to eliminate the accused; otherwise no elimination occurs.
- Public information: Eliminated players are dead and their role is confirmed publicly.`
}

func (c *GameContext) buildRolesInPlay(game *models.Game) string {
	if game.RoleDistribution == nil || len(game.RoleDistribution.V) == 0 {
		return ""
	}

	lines := []string{"## Roles In Play"}
	keys := make([]string, 0, len(game.RoleDistribution.V))
	for roleName := range game.RoleDistribution.V {
		keys = append(keys, roleName)
	}
	sort.Strings(keys)
	for _, roleName := range keys {
		lines = append(lines, fmt.Sprintf("- %dx %s", game.RoleDistribution.V[roleName], roleName))
	}

	return strings.Join(lines, "\n")
}

func (c *GameContext) buildRoleReference(game *models.Game) string {
	if game.RoleDistribution == nil || len(game.RoleDistribution.V) == 0 {
		return ""
	}

	byName := make(map[string]Role)
	for _, role := range c.roles.All() {
		byName[role.Name()] = role
	}

	lines := []string{"## Role Reference"}
	keys := make([]string, 0, len(game.RoleDistribution.V))
	for roleName := range game.RoleDistribution.V {
		keys = append(keys, roleName)
	}
	sort.Strings(keys)
	for _, roleName := range keys {
		role, ok := byName[roleName]
		if !ok {
			continue
		}
		prompt := strings.TrimSpace(role.RulesPrompt())
		if prompt == "" {
			continue
		}
		lines = append(lines, fmt.Sprintf("- %s: %s", roleName, prompt))
	}

	if len(lines) <= 1 {
		return ""
	}

	return strings.Join(lines, "\n")
}

func (c *GameContext) buildPlayerList(game *models.Game, player *models.Player) string {
	lines := []string{
		"## Players",
		"(Use the number in brackets to reference a player. Dead players' roles are publicly revealed and confirmed.)",
	}

	players := append([]models.Player(nil), game.Players...)
	sortPlayers(players)
	for _, p := range players {
		playerNumber := p.Order + 1
		status := "ALIVE"
		if !p.IsAlive {
			status = "DEAD"
		}
		roleInfo := ""
		roleValue := ""
		if p.Role != nil {
			roleValue = string(*p.Role)
		}
		if !p.IsAlive {
			roleInfo = fmt.Sprintf(" (Confirmed role: %s)", roleValue)
		} else if p.ID == player.ID {
			roleInfo = fmt.Sprintf(" (you - %s)", roleValue)
		}
		lines = append(lines, fmt.Sprintf("- [%d] %s - %s%s", playerNumber, p.Name, status, roleInfo))
	}

	return strings.Join(lines, "\n")
}

func (c *GameContext) buildRoleKnowledge(ctx context.Context, game *models.Game, player *models.Player) (string, error) {
	if player.Role == nil {
		return "", nil
	}
	role, err := c.roles.Get(*player.Role)
	if err != nil {
		return "", err
	}

	knowledge, err := role.SecretKnowledge(ctx, game, player)
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(knowledge), nil
}

func (c *GameContext) buildVotingMemory(ctx context.Context, game *models.Game, player *models.Player, events []models.GameEvent) (string, error) {
	visible := make([]models.GameEvent, 0)
	for _, event := range events {
		if !event.IsPublic && (event.ActorPlayerID == nil || *event.ActorPlayerID != player.ID) {
			continue
		}
		switch event.Type {
		case "nomination", "nomination_result", "nomination_second", "vote", "vote_tally", "elimination", "no_elimination":
			visible = append(visible, event)
		}
	}
	if len(visible) == 0 {
		return "", nil
	}

	byID := make(map[string]models.Player)
	for _, p := range game.Players {
		byID[p.ID] = p
	}

	roundMap := make(map[int][]models.GameEvent)
	rounds := make([]int, 0)
	for _, event := range visible {
		if _, ok := roundMap[event.Round]; !ok {
			rounds = append(rounds, event.Round)
		}
		roundMap[event.Round] = append(roundMap[event.Round], event)
	}
	sort.Ints(rounds)

	summaries := make([]string, 0)
	for _, round := range rounds {
		evs := roundMap[round]
		parts := make([]string, 0)

		nomineeCounts := map[string]int{}
		nomineeOrder := []string{}
		for _, ev := range evs {
			if ev.Type == "nomination" && ev.TargetPlayerID != nil {
				id := *ev.TargetPlayerID
				if nomineeCounts[id] == 0 {
					nomineeOrder = append(nomineeOrder, id)
				}
				nomineeCounts[id]++
			}
		}
		if len(nomineeCounts) > 0 {
			topID := nomineeOrder[0]
			for _, id := range nomineeOrder {
				if nomineeCounts[id] > nomineeCounts[topID] {
					topID = id
				}
			}
			name := "Unknown"
			if p, ok := byID[topID]; ok {
				name = p.Name
			}
			parts = append(parts, "top nomination: "+name)
		}

		seconds := 0
		yesVotes := 0
		noVotes := 0
		outcome := ""
		for _, ev := range evs {
			switch ev.Type {
			case "nomination_second":
				seconds++
			case "vote":
				vote := stringData(ev.Values(), "vote")
				if vote == "yes" {
					yesVotes++
				} else if vote == "no" {
					noVotes++
				}
			case "elimination":
				outcome = "outcome: elimination passed"
			case "no_elimination":
				outcome = "outcome: no elimination"
			}
		}
		if seconds > 0 {
			parts = append(parts, fmt.Sprintf("seconds received: %d", seconds))
		}
		if yesVotes > 0 || noVotes > 0 {
			parts = append(parts, fmt.Sprintf("trial votes yes/no: %d/%d", yesVotes, noVotes))
		}
		if outcome != "" {
			parts = append(parts, outcome)
		}
		if len(parts) > 0 {
			summaries = append(summaries, fmt.Sprintf("- Round %d: %s.", round, strings.Join(parts, "; ")))
		}
	}

	if len(summaries) == 0 {
		return "", nil
	}

	return "## Past Voting Record\n" + strings.Join(summaries, "\n"), nil
}

func (c *GameContext) buildHistory(events []models.GameEvent, player *models.Player) string {
	visible := make([]models.GameEvent, 0)
	for _, event := range events {
		if !event.IsPublic && (event.ActorPlayerID == nil || *event.ActorPlayerID != player.ID) {
			continue
		}
		visible = append(visible, event)
	}
	if len(visible) == 0 {
		return ""
	}

	lines := []string{"## Game History"}
	currentRound := -1
	for _, event := range visible {
		if event.Round != currentRound {
			currentRound = event.Round
			lines = append(lines, fmt.Sprintf("\n### Round %d", currentRound))
		}
		line := c.formatEvent(&event, player)
		if line != "" {
			lines = append(lines, line)
		}
	}

	return strings.Join(lines, "\n")
}

func (c *GameContext) formatEvent(event *models.GameEvent, player *models.Player) string {
	data := event.Values()
	message := stringData(data, "message")
	switch event.Type {
	case "discussion":
		return c.formatDiscussion(event)
	case "dying_speech":
		name := "Unknown"
		if event.Actor != nil {
			name = event.Actor.Name
		}
		return fmt.Sprintf("💀 **%s** (dying words): %s", name, message)
	case "nomination":
		actorName, targetName := "Unknown", "Unknown"
		if event.Actor != nil {
			actorName = event.Actor.Name
		}
		if event.Target != nil {
			targetName = event.Target.Name
		}
		reasoning := stringData(data, "public_reasoning")
		line := fmt.Sprintf("**%s** nominated **%s** for trial", actorName, targetName)
		if reasoning != "" {
			line += fmt.Sprintf(": \"%s\"", reasoning)
		}
		return line
	case "nomination_result", "nomination_second", "death", "elimination", "bodyguard_save", "hunter_shot", "no_death", "vote_tally", "vote_tie", "no_elimination", "game_end":
		if message == "" {
			return ""
		}
		return message
	case "defense_speech":
		name := "Unknown"
		if event.Actor != nil {
			name = event.Actor.Name
		}
		return fmt.Sprintf("⚖️ **%s** (defense): %s", name, message)
	case "vote":
		return c.formatVote(event)
	case "seer_investigate":
		if event.ActorPlayerID != nil && *event.ActorPlayerID == player.ID {
			result := stringData(data, "result")
			if result == "" {
				result = "nothing"
			}
			return "You investigated and learned: " + result
		}
		return ""
	case "narration":
		return ""
	default:
		return ""
	}
}

func (c *GameContext) formatDiscussion(event *models.GameEvent) string {
	data := event.Values()
	name := "Unknown"
	if event.Actor != nil {
		name = event.Actor.Name
	}
	message := stringData(data, "message")
	addressedSuffix := ""
	addressedID := stringData(data, "addressed_player_id")
	if addressedID != "" {
		targetName := "Player #" + addressedID
		if event.Target != nil {
			targetName = event.Target.Name
		}
		addressedSuffix = fmt.Sprintf(" (→ addressing %s)", targetName)
	}

	return fmt.Sprintf("**%s**%s: %s", name, addressedSuffix, message)
}

func (c *GameContext) formatVote(event *models.GameEvent) string {
	data := event.Values()
	actorName := "Unknown"
	if event.Actor != nil {
		actorName = event.Actor.Name
	}
	reasoning := stringData(data, "public_reasoning")
	if _, ok := data["vote"]; ok {
		vote := "SPARE"
		if stringData(data, "vote") == "yes" {
			vote = "ELIMINATE"
		}
		line := fmt.Sprintf("**%s** voted to **%s**", actorName, vote)
		if reasoning != "" {
			line += fmt.Sprintf(": \"%s\"", reasoning)
		}
		return line
	}
	targetName := "Unknown"
	if event.Target != nil {
		targetName = event.Target.Name
	}
	line := fmt.Sprintf("**%s** voted to eliminate **%s**", actorName, targetName)
	if reasoning != "" {
		line += fmt.Sprintf(": \"%s\"", reasoning)
	}

	return line
}
