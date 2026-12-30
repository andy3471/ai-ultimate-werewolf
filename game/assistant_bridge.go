package game

import (
	"context"

	"app/agents"
)

func agentsNarration(ctx context.Context, contextText string) (string, error) {
	return agents.Narration(ctx, contextText)
}
