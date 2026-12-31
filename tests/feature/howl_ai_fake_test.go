package feature_test

import (
	"fmt"

	"go.laravel.com/aitest"
	"go.laravel.com/laraveltest"

	"app/agents"
)

func fakeHowlAI(client *laraveltest.Client) {
	aitest.New(client).PreventStrayPrompts().RespondFunc(func(req aitest.RecordedRequest) (aitest.Reply, error) {
		switch req.Agent {
		case "discussion":
			return aitest.Structured(agents.DiscussionResult{
				Thinking:          "keep it short",
				Message:           "I have a bad feeling about this table.",
				AddressedPlayerID: 0,
				WantsToSpeak:      true,
			}), nil
		case "night-action":
			return aitest.Structured(agents.NightActionResult{
				Thinking:        "pick a target",
				TargetID:        1,
				PublicReasoning: "That is my choice.",
			}), nil
		case "vote":
			return aitest.Structured(agents.VoteResult{
				Thinking:        "vote no",
				TargetID:        0,
				PublicReasoning: "I am not convinced.",
			}), nil
		default:
			return aitest.Reply{}, fmt.Errorf("unexpected AI agent %q", req.Agent)
		}
	})
}
