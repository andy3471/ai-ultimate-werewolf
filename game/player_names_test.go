package game

import (
	"context"
	"testing"

	"app/models"
)

func TestSanitizePlayerNumberReferences(t *testing.T) {
	game := &models.Game{
		Players: []models.Player{
			{Name: "Alice", Order: 0},
			{Name: "Test User", Order: 1},
			{Name: "Felix", Order: 2},
		},
	}

	cases := map[string]string{
		"I investigated Test User last night: [1] is Werewolf.": "I investigated Test User last night: Alice is Werewolf.",
		"[2]'s claim makes no sense.":                           "Test User's claim makes no sense.",
		"[#3] and [Player 3] agree.":                            "Felix and Felix agree.",
		"No references here.":                                   "No references here.",
		"Unknown [9] is dropped.":                               "Unknown  is dropped.",
	}
	for input, want := range cases {
		if got := sanitizePlayerNumberReferences(context.Background(), game, input); got != want {
			t.Errorf("sanitize(%q) = %q, want %q", input, got, want)
		}
	}
}
