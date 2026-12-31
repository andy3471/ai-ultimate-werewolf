package events

import (
	"testing"

	"app/models"
)

func TestPlayerActedBroadcastsOnlyPublicEventsAndStripsThinking(t *testing.T) {
	thinking := "secret"
	private := PlayerActed{Event: models.GameEventData{IsPublic: false, Thinking: &thinking}}
	if private.BroadcastWhen() {
		t.Fatal("private events must not broadcast")
	}

	public := PlayerActed{Event: models.GameEventData{IsPublic: true, Thinking: &thinking}}
	if !public.BroadcastWhen() {
		t.Fatal("public events should broadcast")
	}
	payload := public.BroadcastWith().(map[string]any)
	eventData := payload["event"].(models.GameEventData)
	if eventData.Thinking != nil {
		t.Fatal("broadcast event should not include private thinking")
	}
}
