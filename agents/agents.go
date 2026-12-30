package agents

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"go.laravel.com/ai"
)

type DiscussionResult struct {
	Thinking          string `json:"thinking" description:"Your private inner monologue. Consider your strategy: what do you know, what should you reveal or hide, how should you influence the group?"`
	Message           string `json:"message" description:"Your public statement to the group. This is what the other players will hear. If passing, leave this brief or empty."`
	AddressedPlayerID int    `json:"addressed_player_id" description:"The player number (shown in brackets) you are directing a question or challenge to. Set to 0 if not addressing anyone specific."`
	WantsToSpeak      bool   `json:"wants_to_speak" description:"Set to true to speak, false to pass (skip your turn). You must speak in the opening round."`
}

type NightActionResult struct {
	Thinking        string `json:"thinking" description:"Your private internal thought process. Analyze the situation, consider your options, and reason about the best choice."`
	TargetID        int    `json:"target_id" description:"The player number (shown in brackets) of the player you are targeting."`
	PublicReasoning string `json:"public_reasoning" description:"A brief justification for your choice (stored for post-game review)."`
}

type VoteResult struct {
	Thinking        string `json:"thinking" description:"Your private thought process. Analyze the discussion, consider alliances and suspicions, and decide your vote strategically."`
	TargetID        int    `json:"target_id" description:"The player number (shown in brackets) of the player you are voting to eliminate. Use 0 to vote NO/spare during a trial."`
	PublicReasoning string `json:"public_reasoning" description:"What you say out loud about your vote. This is public and other players will hear it."`
}

var discussionAgent = ai.AgentOf[DiscussionResult]("discussion").
	MaxOutputTokens(1024).
	Timeout(120 * time.Second)

var nightActionAgent = ai.AgentOf[NightActionResult]("night-action").
	MaxOutputTokens(1024).
	Timeout(120 * time.Second)

var voteAgent = ai.AgentOf[VoteResult]("vote").
	MaxOutputTokens(1024).
	Timeout(120 * time.Second)

var narratorAgent = ai.Agent("narrator").
	Model(ai.ModelID("gpt-4o-mini"))

func Discussion(ctx context.Context, provider, modelID, roleInstructions, personality, contextText, prompt string) (DiscussionResult, error) {
	instructions := fmt.Sprintf(`%s

Personality: %s

%s

IMPORTANT: When a player dies, their role is publicly revealed and confirmed by the game.
Roles shown as "Confirmed role" in the player list are absolute facts — do NOT question
or doubt them. A confirmed Villager was definitely a Villager, not secretly a Werewolf.

Keep your message concise (2-4 sentences). Speak naturally as your character would.
Remember your personality and role when deciding what to say and how to say it.

NEVER ask generic questions like "how is everyone feeling?" or "what do we think?"
Instead, state YOUR opinion, make YOUR case, or challenge a specific player.
Every message should move the game forward with a clear point of view.

If you are a werewolf, you need to blend in and deflect suspicion — but do it actively,
not by being vague. Throw suspicion on someone else, poke holes in claims, take a side.
If you are a villager/seer/bodyguard/hunter, try to identify and expose the werewolves.

## Addressing Other Players
You can direct a question or challenge to a specific player by setting addressed_player_id
to their player number (shown in brackets like [1]). That player will then get a chance to respond next.
Set addressed_player_id to 0 if you are not addressing anyone specific.

## Passing
If you have already said everything you want to say and have nothing new to add,
you may pass by setting wants_to_speak to false. Only pass if you genuinely have
nothing meaningful to contribute — otherwise, engage with the conversation.
In the opening round you MUST speak (wants_to_speak = true).`, roleInstructions, personality, contextText)

	res, err := discussionAgent.
		Instructions(instructions).
		Provider(ai.Provider(provider)).
		Model(ai.ModelID(modelID)).
		Prompt(prompt).
		Run(ctx)
	if err != nil {
		return DiscussionResult{}, err
	}
	logUsage(ctx, "discussion", provider, modelID, res.Usage)

	return res.Output, nil
}

func NightAction(ctx context.Context, provider, modelID, roleInstructions, personality, contextText, actionPrompt, prompt string) (NightActionResult, error) {
	instructions := fmt.Sprintf(`%s

Personality: %s

%s

## Your Night Action
%s

IMPORTANT: You must choose a valid target from the alive players listed above.
Use the player number (shown in brackets like [1]) as target_id.
Think carefully about your choice and explain your reasoning.`, roleInstructions, personality, contextText, actionPrompt)

	res, err := nightActionAgent.
		Instructions(instructions).
		Provider(ai.Provider(provider)).
		Model(ai.ModelID(modelID)).
		Prompt(prompt).
		Run(ctx)
	if err != nil {
		return NightActionResult{}, err
	}
	logUsage(ctx, "night-action", provider, modelID, res.Usage)

	return res.Output, nil
}

func Vote(ctx context.Context, provider, modelID, roleInstructions, personality, contextText, prompt string) (VoteResult, error) {
	instructions := fmt.Sprintf(`%s

Personality: %s

%s

## Voting Phase
It is time to vote. Choose one player to eliminate from the game.
Consider the discussion that just happened, your knowledge, and your strategy.

IMPORTANT: You must vote for an alive player. Use their player number (shown in brackets like [1]).
You cannot vote for yourself. You cannot vote for dead players.
Explain your reasoning publicly (other players will see this).`, roleInstructions, personality, contextText)

	res, err := voteAgent.
		Instructions(instructions).
		Provider(ai.Provider(provider)).
		Model(ai.ModelID(modelID)).
		Prompt(prompt).
		Run(ctx)
	if err != nil {
		return VoteResult{}, err
	}
	logUsage(ctx, "vote", provider, modelID, res.Usage)

	return res.Output, nil
}

func Narration(ctx context.Context, contextText string) (string, error) {
	instructions := `You are the narrator of a Werewolf game. Your job is to clearly announce what is happening, then add a brief atmospheric touch.

Rules:
- ALWAYS start by clearly stating the phase: "Night falls.", "Dawn breaks.", "The village gathers for discussion.", "It's time to vote.", "The game is over."
- ALWAYS name specific players when given (who died, who was eliminated, who won)
- State the facts FIRST, then add ONE short atmospheric sentence if you like
- Keep it to 2-3 sentences total
- Do NOT reveal hidden roles unless the context explicitly says the role was revealed
- Do NOT be overly poetic — clarity comes first`

	res, err := narratorAgent.
		Instructions(instructions).
		Provider(ai.Provider("openai")).
		Model(ai.ModelID("gpt-4o-mini")).
		Prompt(contextText).
		Run(ctx)
	if err != nil {
		return "", err
	}
	logUsage(ctx, "narrator", "openai", "gpt-4o-mini", res.Usage)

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
