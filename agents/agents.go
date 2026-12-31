package agents

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"go.laravel.com/ai"
)

type DiscussionResult struct {
	Thinking          string `json:"thinking" description:"Brief private strategy note. Keep it short."`
	Message           string `json:"message" description:"Short public statement to the group, usually 1-2 sentences and under 35 words. This is what other players hear. If passing, leave blank."`
	AddressedPlayerID int    `json:"addressed_player_id" description:"The target_id number from the Players list of the player you are directing a question or challenge to. Set to 0 if not addressing anyone specific. In your public message, use player names only, never bracketed numbers."`
	WantsToSpeak      bool   `json:"wants_to_speak" description:"Set to true to speak, false to pass (skip your turn). You must speak in the opening round."`
}

type NightActionResult struct {
	Thinking        string `json:"thinking" description:"Your private internal thought process. Analyze the situation, consider your options, and reason about the best choice."`
	TargetID        int    `json:"target_id" description:"The target_id number from the Players list of the player you are targeting. In public reasoning, use player names only, never bracketed numbers."`
	PublicReasoning string `json:"public_reasoning" description:"One very short sentence explaining your choice."`
}

type VoteResult struct {
	Thinking        string `json:"thinking" description:"Your private thought process. Analyze the discussion, consider alliances and suspicions, and decide your vote strategically."`
	TargetID        int    `json:"target_id" description:"The target_id number from the Players list of the player you are voting to eliminate. Use 0 to vote NO/spare during a trial."`
	PublicReasoning string `json:"public_reasoning" description:"What you say out loud about your vote. This is public and other players will hear it."`
}

const (
	structuredMaxOutputTokens = 4096
	structuredOutputAttempts  = 3
)

var discussionAgent = ai.AgentOf[DiscussionResult]("discussion").
	MaxOutputTokens(structuredMaxOutputTokens).
	Timeout(120 * time.Second)

var nightActionAgent = ai.AgentOf[NightActionResult]("night-action").
	MaxOutputTokens(structuredMaxOutputTokens).
	Timeout(120 * time.Second)

var voteAgent = ai.AgentOf[VoteResult]("vote").
	MaxOutputTokens(structuredMaxOutputTokens).
	Timeout(120 * time.Second)

var narratorAgent = ai.Agent("narrator").
	Model(ai.ModelID(narratorModel))

func Discussion(ctx context.Context, provider, modelID, roleInstructions, personality, contextText, prompt string) (DiscussionResult, error) {
	instructions := fmt.Sprintf(discussionInstructions, roleInstructions, personality, contextText)
	agent := discussionAgent.
		Instructions(instructions).
		Provider(ai.Provider(provider)).
		Model(ai.ModelID(modelID))

	res, err := runStructured(ctx, func() (*ai.Response[DiscussionResult], error) {
		return agent.Prompt(prompt).Run(ctx)
	})
	if err != nil {
		return DiscussionResult{}, err
	}
	logUsage(ctx, "discussion", provider, modelID, res.Usage)

	return res.Output, nil
}

func NightAction(ctx context.Context, provider, modelID, roleInstructions, personality, contextText, actionPrompt, prompt string) (NightActionResult, error) {
	instructions := fmt.Sprintf(nightActionInstructions, roleInstructions, personality, contextText, actionPrompt)
	agent := nightActionAgent.
		Instructions(instructions).
		Provider(ai.Provider(provider)).
		Model(ai.ModelID(modelID))

	res, err := runStructured(ctx, func() (*ai.Response[NightActionResult], error) {
		return agent.Prompt(prompt).Run(ctx)
	})
	if err != nil {
		return NightActionResult{}, err
	}
	logUsage(ctx, "night-action", provider, modelID, res.Usage)

	return res.Output, nil
}

func Vote(ctx context.Context, provider, modelID, roleInstructions, personality, contextText, prompt string) (VoteResult, error) {
	instructions := fmt.Sprintf(voteInstructions, roleInstructions, personality, contextText)
	agent := voteAgent.
		Instructions(instructions).
		Provider(ai.Provider(provider)).
		Model(ai.ModelID(modelID))

	res, err := runStructured(ctx, func() (*ai.Response[VoteResult], error) {
		return agent.Prompt(prompt).Run(ctx)
	})
	if err != nil {
		return VoteResult{}, err
	}
	logUsage(ctx, "vote", provider, modelID, res.Usage)

	return res.Output, nil
}

func runStructured[T any](ctx context.Context, run func() (*ai.Response[T], error)) (*ai.Response[T], error) {
	var lastErr error
	for attempt := 1; attempt <= structuredOutputAttempts; attempt++ {
		res, err := run()
		if err == nil {
			return res, nil
		}
		lastErr = err
		var invalid *ai.InvalidOutputError
		if !errors.As(err, &invalid) || attempt == structuredOutputAttempts {
			return nil, err
		}
		slog.WarnContext(ctx, "retrying invalid structured output", "attempt", attempt, "error", err)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Duration(attempt) * 500 * time.Millisecond):
		}
	}

	return nil, lastErr
}

func Narration(ctx context.Context, contextText string) (string, error) {
	res, err := narratorAgent.
		Instructions(narrationInstructions).
		Provider(ai.Provider(narratorProvider)).
		Model(ai.ModelID(narratorModel)).
		Prompt(contextText).
		Run(ctx)
	if err != nil {
		return "", err
	}
	logUsage(ctx, "narrator", narratorProvider, narratorModel, res.Usage)

	return res.Text, nil
}

func logUsage(ctx context.Context, agent, provider, modelID string, usage ai.Usage) {
	slog.InfoContext(ctx, "ai_usage",
		"agent", agent,
		"provider", provider,
		"model", modelID,
		"input_tokens", usage.InputTokens,
		"output_tokens", usage.OutputTokens,
		"cache_read_tokens", usage.CacheReadTokens,
		"cache_write_tokens", usage.CacheWriteTokens,
		"total_tokens", usage.TotalTokens(),
	)
}
