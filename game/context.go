package game

import (
	"context"
	"fmt"
	"sort"
	"strings"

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
		c.buildGameOverview(game, player),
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
	sections = append(sections, roleKnowledge, votingMemory, c.buildHistory(events, player))

	return strings.Join(nonEmptySections(sections), "\n\n"), nil
}

func nonEmptySections(sections []string) []string {
	filtered := make([]string, 0, len(sections))
	for _, section := range sections {
		if section != "" {
			filtered = append(filtered, section)
		}
	}

	return filtered
}

func (c *GameContext) buildGameOverview(game *models.Game, player *models.Player) string {
	alive := 0
	for _, other := range game.Players {
		if other.IsAlive {
			alive++
		}
	}
	total := len(game.Players)

	return fmt.Sprintf(`## Game State
- Round: %d
- Current Phase: %s
- Rule Reminder: There is no werewolf kill on Night 1. Werewolf kills begin on Night 2.
- Players Alive: %d / %d
- Players Dead: %d
- Your Name: %s
- Your Role: %s`, game.Round, game.Phase.Label(), alive, total, total-alive, player.Name, roleName(player))
}

func (c *GameContext) buildSameDayAfterTrialReminder(ctx context.Context, game *models.Game) string {
	if game.Phase != models.PhaseDayDiscussion {
		return ""
	}

	spared, err := hasEvent(ctx, game.ID, game.Round, string(models.PhaseDayVoting), "no_elimination")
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
	for _, roleName := range sortedRoleNames(game.RoleDistribution.V) {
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
	for _, roleName := range sortedRoleNames(game.RoleDistribution.V) {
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
		"(Use the target_id number only in structured fields like target_id and addressed_player_id. In public messages, always refer to players by name — never write bracketed numbers like [1]. Dead players' roles are publicly revealed and confirmed.)",
	}

	players := append([]models.Player(nil), game.Players...)
	sortPlayers(players)
	for _, p := range players {
		status := "ALIVE"
		if !p.IsAlive {
			status = "DEAD"
		}
		roleInfo := ""
		if !p.IsAlive {
			roleInfo = fmt.Sprintf(" (Confirmed role: %s, target_id: %d)", roleName(&p), p.Order+1)
		} else if p.ID == player.ID {
			roleInfo = fmt.Sprintf(" (you - %s, target_id: %d)", roleName(&p), p.Order+1)
		} else {
			roleInfo = fmt.Sprintf(" (target_id: %d)", p.Order+1)
		}
		lines = append(lines, fmt.Sprintf("- %s - %s%s", p.Name, status, roleInfo))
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

func sortedRoleNames(distribution map[string]int) []string {
	names := make([]string, 0, len(distribution))
	for roleName := range distribution {
		names = append(names, roleName)
	}
	sort.Strings(names)

	return names
}
