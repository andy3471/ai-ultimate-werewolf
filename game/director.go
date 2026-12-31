package game

import (
	"sort"

	"app/models"
)

type Director struct {
	MaxSpeechesPerPlayer int
}

func NewDirector() Director {
	return Director{MaxSpeechesPerPlayer: maxSpeechesPerPlayer}
}

func (d Director) NextSpeaker(alive []models.Player, speechCounts map[string]int, lastSpeakerID *string, addressedID string) (*models.Player, bool) {
	limit := d.MaxSpeechesPerPlayer
	if limit <= 0 {
		limit = maxSpeechesPerPlayer
	}
	eligible := make([]models.Player, 0, len(alive))
	for _, player := range alive {
		if speechCounts[player.ID] < limit {
			eligible = append(eligible, player)
		}
	}
	if len(eligible) == 0 {
		return nil, false
	}

	if addressedID != "" {
		for i := range eligible {
			player := eligible[i]
			if player.ID == addressedID && (lastSpeakerID == nil || player.ID != *lastSpeakerID) {
				return &player, true
			}
		}
	}

	sorted := append([]models.Player(nil), eligible...)
	sort.SliceStable(sorted, func(i, j int) bool {
		return speechCounts[sorted[i].ID] < speechCounts[sorted[j].ID]
	})
	for i := range sorted {
		if lastSpeakerID == nil || sorted[i].ID != *lastSpeakerID {
			player := sorted[i]
			return &player, false
		}
	}

	player := eligible[0]
	return &player, false
}
