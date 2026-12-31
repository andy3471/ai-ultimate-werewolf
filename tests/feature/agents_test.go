package feature_test

import (
	"testing"

	"go.laravel.com/aitest"

	"app/agents"
	"app/tests"
)

func TestDiscussionRetriesAfterInvalidStructuredOutput(t *testing.T) {
	client := tests.New(t)
	fake := aitest.New(client).PreventStrayPrompts()
	fake.Respond(
		aitest.Text(`{"thinking":"truncated`),
		aitest.Text(`{"thinking":"truncated`),
		aitest.Structured(agents.DiscussionResult{
			Thinking:          "brief",
			Message:           "Hello village.",
			AddressedPlayerID: 0,
			WantsToSpeak:      true,
		}),
	)

	result, err := agents.Discussion(client.Context(), "openai", "gpt-6.2-sol", "role", "personality", "context", "prompt")
	if err != nil {
		t.Fatal(err)
	}
	if result.Message != "Hello village." {
		t.Fatalf("message = %q", result.Message)
	}
	fake.AssertPromptedCount(3)
}
