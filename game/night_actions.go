package game

import (
	"context"
	"log/slog"

	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/agents"
	"app/events"
	"app/models"
)

func executeNightActionAgent(ctx context.Context, role Role, actor *models.Player, contextText, actionPrompt, userPrompt string) (agents.NightActionResult, error) {
	return agents.NightAction(ctx, actor.Provider, actor.ModelName, role.BaseInstructions(), actor.Personality, contextText, actionPrompt, userPrompt)
}

func performNightAction(ctx context.Context, execution *RoleExecutionContext, opts nightActionOptions) error {
	actor := execution.Actor
	if actor == nil {
		return nil
	}
	if actor.Role == nil {
		return nil
	}

	role, err := execution.Engine.Roles.Get(*actor.Role)
	if err != nil {
		return err
	}

	engine := execution.Engine
	if actor.IsHuman() {
		acted, err := hasEventForActor(ctx, execution.Game, actor.ID, opts.eventType)
		if err != nil {
			return err
		}
		if !acted {
			engine.WaitFor(actor.ID, "night_action")
		}
		return nil
	}
	contextText, err := engine.Context.BuildForPlayer(ctx, execution.Game, actor)
	if err != nil {
		return err
	}
	contextText += opts.contextSuffix

	result, err := executeNightActionAgent(ctx, role, actor, contextText, opts.actionPrompt, opts.userPrompt)
	if err != nil {
		slog.WarnContext(ctx, "night action agent failed", "player_id", actor.ID, "error", err)
		return err
	}

	var excludePlayerID *string
	if opts.excludeActor {
		excludePlayerID = &actor.ID
	}

	targetID, err := engine.ResolveTargetID(ctx, execution.Game, result.TargetID, excludePlayerID)
	if err != nil {
		return err
	}

	if opts.adjustTargetID != nil {
		targetID, err = opts.adjustTargetID(targetID)
		if err != nil {
			return err
		}
	}

	publicReasoning := sanitizePlayerNumberReferences(ctx, execution.Game, result.PublicReasoning)
	result.PublicReasoning = publicReasoning
	data := map[string]any{
		"thinking":         result.Thinking,
		"public_reasoning": publicReasoning,
	}
	if opts.buildExtraData != nil {
		extra, err := opts.buildExtraData(targetID, actor, agentsNightResult{
			Thinking:        result.Thinking,
			TargetID:        result.TargetID,
			PublicReasoning: result.PublicReasoning,
		})
		if err != nil {
			return err
		}
		for key, value := range extra {
			data[key] = value
		}
	}

	gameEvent, err := createEvent(ctx, execution.Game, string(execution.Game.Phase), opts.eventType, &actor.ID, targetID, data, false)
	if err != nil {
		return err
	}

	if err := event.Dispatch(ctx, events.PlayerActed{
		GameID: execution.Game.ID,
		Event:  gameEvent.ToData(),
	}); err != nil {
		slog.WarnContext(ctx, "broadcast player acted failed", "error", err)
	}

	return nil
}

func loadEvent(ctx context.Context, id string) (*models.GameEvent, error) {
	eventModel, err := model.Find[models.GameEvent](ctx, id)
	if err != nil {
		return nil, err
	}

	return &eventModel, nil
}
