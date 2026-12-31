package game

import (
	"context"
	"regexp"
	"strconv"

	"app/models"
)

var bracketedPlayerNumberPattern = regexp.MustCompile(`(?i)\[\s*(?:player\s*)?#?\s*(\d+)\s*\]`)

func sanitizePlayerNumberReferences(ctx context.Context, game *models.Game, text string) string {
	if text == "" {
		return text
	}

	players := game.Players
	if len(players) == 0 {
		loaded, err := loadPlayers(ctx, game.ID)
		if err != nil {
			return text
		}
		players = loaded
	}

	namesByNumber := make(map[int]string, len(players))
	for _, player := range players {
		namesByNumber[player.Order+1] = player.Name
	}

	return bracketedPlayerNumberPattern.ReplaceAllStringFunc(text, func(match string) string {
		parts := bracketedPlayerNumberPattern.FindStringSubmatch(match)
		if len(parts) < 2 {
			return match
		}
		number, err := strconv.Atoi(parts[1])
		if err != nil {
			return match
		}
		if name, ok := namesByNumber[number]; ok {
			return name
		}
		return ""
	})
}
