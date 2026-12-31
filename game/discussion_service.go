package game

import (
	"context"
	"log/slog"
	"math/rand"

	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/agents"
	"app/events"
	"app/models"
)

type DiscussionPlan struct {
	OpeningOrder []string
	TotalBudget  int
}

type DiscussionService struct {
	context *GameContext
}

func NewDiscussionService(gameContext *GameContext) *DiscussionService {
	return &DiscussionService{context: gameContext}
}

func (s *DiscussionService) GetOrCreateDiscussionPlan(ctx context.Context, game *models.Game, alive []models.Player) (DiscussionPlan, error) {
	planEvent, err := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", string(game.Phase)).
		WhereEq("type", "discussion_plan").
		OrderByDesc("id").
		First(ctx)
	if err == nil {
		return discussionPlanFromEvent(planEvent), nil
	}
	if !isNotFound(err) {
		return DiscussionPlan{}, err
	}

	order := make([]string, 0, len(alive))
	for _, player := range alive {
		order = append(order, player.ID)
	}
	rand.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
	totalBudget := len(alive) * 2

	_, err = createEvent(ctx, game, string(game.Phase), "discussion_plan", nil, nil, map[string]any{
		"opening_order": order,
		"total_budget":  totalBudget,
	}, false)
	if err != nil {
		return DiscussionPlan{}, err
	}

	return DiscussionPlan{OpeningOrder: order, TotalBudget: totalBudget}, nil
}

func discussionPlanFromEvent(planEvent models.GameEvent) DiscussionPlan {
	data := planEvent.Values()
	plan := DiscussionPlan{TotalBudget: intData(data, "total_budget")}
	order, ok := data["opening_order"]
	if !ok {
		return plan
	}

	switch values := order.(type) {
	case []any:
		for _, value := range values {
			if str, ok := value.(string); ok {
				plan.OpeningOrder = append(plan.OpeningOrder, str)
			}
		}
	case []string:
		plan.OpeningOrder = append(plan.OpeningOrder, values...)
	}

	return plan
}

func (s *DiscussionService) CreateDiscussionMessage(ctx context.Context, game *models.Game, speaker *models.Player, prompt string, engine *Engine) error {
	if speaker.Role == nil {
		return nil
	}
	role, err := engine.Roles.Get(*speaker.Role)
	if err != nil {
		return err
	}
	if speaker.IsHuman() {
		acted, err := hasHumanActionAtStep(ctx, game, speaker.ID, game.PhaseStep, "discussion", "discussion_pass")
		if err != nil {
			return err
		}
		if !acted {
			engine.WaitFor(speaker.ID, "discussion")
		}
		return nil
	}
	contextText, err := s.context.BuildForPlayer(ctx, game, speaker)
	if err != nil {
		return err
	}

	result, err := agents.Discussion(ctx, speaker.Provider, speaker.ModelName, role.BaseInstructions(), speaker.Personality, contextText, prompt)
	if err != nil {
		return err
	}

	if !result.WantsToSpeak {
		_, err := createEvent(ctx, game, string(game.Phase), "discussion_pass", &speaker.ID, nil, map[string]any{
			"thinking": result.Thinking,
		}, false)
		return err
	}

	message := result.Message
	addressedID, err := engine.ResolveAddressedPlayerID(ctx, result.AddressedPlayerID, game, speaker.ID)
	if err != nil {
		return err
	}
	eventModel, err := engine.RecordDiscussionEvent(ctx, game, speaker, message, agentsDiscussionResult{
		Thinking:          result.Thinking,
		Message:           result.Message,
		AddressedPlayerID: result.AddressedPlayerID,
		WantsToSpeak:      result.WantsToSpeak,
	}, addressedID)
	if err != nil {
		return err
	}
	if err := event.Dispatch(ctx, events.PlayerActed{GameID: game.ID, Event: eventModel.ToData()}); err != nil {
		slog.WarnContext(ctx, "broadcast player acted failed", "game_id", game.ID, "event_id", eventModel.ID, "error", err)
	}
	engine.WaitForAudio(ctx)

	return nil
}

func (s *DiscussionService) AddDiscussionExtension(ctx context.Context, game *models.Game, aliveCount int) error {
	extraBudget := max(2, aliveCount/2)
	_, err := createEvent(ctx, game, string(models.PhaseDayDiscussion), "discussion_extension", nil, nil, map[string]any{
		"extra_budget": extraBudget,
	}, false)

	return err
}
