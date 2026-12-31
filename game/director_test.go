package game

import (
	"testing"

	"app/models"
)

func TestDirectorPrefersAddressedPlayer(t *testing.T) {
	players := []models.Player{
		{Name: "Mara"},
		{Name: "Felix"},
		{Name: "June"},
	}
	players[0].ID = "mara"
	players[1].ID = "felix"
	players[2].ID = "june"
	counts := map[string]int{"mara": 2, "felix": 0, "june": 0}
	last := "june"

	speaker, addressed := NewDirector().NextSpeaker(players, counts, &last, "felix")
	if speaker == nil || speaker.ID != "felix" || !addressed {
		t.Fatalf("speaker = %+v addressed=%v, want felix addressed", speaker, addressed)
	}
}

func TestDirectorFallsBackToLowestSpeechCount(t *testing.T) {
	players := []models.Player{{ID: "a"}, {ID: "b"}, {ID: "c"}}
	counts := map[string]int{"a": 2, "b": 1, "c": 0}
	last := "a"

	speaker, addressed := NewDirector().NextSpeaker(players, counts, &last, "")
	if speaker == nil || speaker.ID != "c" || addressed {
		t.Fatalf("speaker = %+v addressed=%v, want c", speaker, addressed)
	}
}
