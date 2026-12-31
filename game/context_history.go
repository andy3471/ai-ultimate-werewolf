package game

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"app/models"
)

func (c *GameContext) buildVotingMemory(ctx context.Context, game *models.Game, player *models.Player, events []models.GameEvent) (string, error) {
	visible := votingEvents(visibleEvents(events, player))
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
		if summary := summarizeVotingRound(round, roundMap[round], byID); summary != "" {
			summaries = append(summaries, summary)
		}
	}

	if len(summaries) == 0 {
		return "", nil
	}

	return "## Past Voting Record\n" + strings.Join(summaries, "\n"), nil
}

func votingEvents(events []models.GameEvent) []models.GameEvent {
	voting := make([]models.GameEvent, 0)
	for _, event := range events {
		switch event.Type {
		case "nomination", "nomination_result", "nomination_second", "vote", "vote_tally", "elimination", "no_elimination":
			voting = append(voting, event)
		}
	}

	return voting
}

func summarizeVotingRound(round int, events []models.GameEvent, byID map[string]models.Player) string {
	parts := make([]string, 0)

	nomineeCounts := map[string]int{}
	nomineeOrder := []string{}
	for _, event := range events {
		if event.Type == "nomination" && event.TargetPlayerID != nil {
			id := *event.TargetPlayerID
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

	seconds, yesVotes, noVotes, outcome := 0, 0, 0, ""
	for _, event := range events {
		switch event.Type {
		case "nomination_second":
			seconds++
		case "vote":
			switch stringData(event.Values(), "vote") {
			case "yes":
				yesVotes++
			case "no":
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
	if len(parts) == 0 {
		return ""
	}

	return fmt.Sprintf("- Round %d: %s.", round, strings.Join(parts, "; "))
}

func (c *GameContext) buildHistory(events []models.GameEvent, player *models.Player) string {
	visible := visibleEvents(events, player)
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

func visibleEvents(events []models.GameEvent, player *models.Player) []models.GameEvent {
	visible := make([]models.GameEvent, 0, len(events))
	for _, event := range events {
		if !event.IsPublic && (event.ActorPlayerID == nil || *event.ActorPlayerID != player.ID) {
			continue
		}
		visible = append(visible, event)
	}

	return visible
}

func (c *GameContext) formatEvent(event *models.GameEvent, player *models.Player) string {
	data := event.Values()
	message := stringData(data, "message")
	switch event.Type {
	case "discussion":
		return c.formatDiscussion(event)
	case "dying_speech":
		return fmt.Sprintf("💀 **%s** (dying words): %s", actorName(event), message)
	case "nomination":
		reasoning := stringData(data, "public_reasoning")
		line := fmt.Sprintf("**%s** nominated **%s** for trial", actorName(event), targetName(event))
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
		return fmt.Sprintf("⚖️ **%s** (defense): %s", actorName(event), message)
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
	default:
		return ""
	}
}

func (c *GameContext) formatDiscussion(event *models.GameEvent) string {
	data := event.Values()
	message := stringData(data, "message")
	addressedSuffix := ""
	addressedID := stringData(data, "addressed_player_id")
	if addressedID != "" {
		target := "Player #" + addressedID
		if event.Target != nil {
			target = event.Target.Name
		}
		addressedSuffix = fmt.Sprintf(" (→ addressing %s)", target)
	}

	return fmt.Sprintf("**%s**%s: %s", actorName(event), addressedSuffix, message)
}

func (c *GameContext) formatVote(event *models.GameEvent) string {
	data := event.Values()
	reasoning := stringData(data, "public_reasoning")
	if _, ok := data["vote"]; ok {
		vote := "SPARE"
		if stringData(data, "vote") == "yes" {
			vote = "ELIMINATE"
		}
		line := fmt.Sprintf("**%s** voted to **%s**", actorName(event), vote)
		if reasoning != "" {
			line += fmt.Sprintf(": \"%s\"", reasoning)
		}
		return line
	}

	line := fmt.Sprintf("**%s** voted to eliminate **%s**", actorName(event), targetName(event))
	if reasoning != "" {
		line += fmt.Sprintf(": \"%s\"", reasoning)
	}

	return line
}

func actorName(event *models.GameEvent) string {
	if event.Actor == nil {
		return "Unknown"
	}

	return event.Actor.Name
}

func targetName(event *models.GameEvent) string {
	if event.Target == nil {
		return "Unknown"
	}

	return event.Target.Name
}
