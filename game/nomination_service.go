package game

import (
	"context"
	"fmt"

	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/agents"
	"app/events"
	"app/models"
)

type NominationResult struct {
	Accused     *models.Player
	NominatorID string
}

type NominationService struct {
	context *GameContext
}

func NewNominationService(gameContext *GameContext) *NominationService {
	return &NominationService{context: gameContext}
}

func (s *NominationService) CreateNomination(ctx context.Context, game *models.Game, player *models.Player, engine *Engine) error {
	if player.Role == nil {
		return nil
	}
	if player.IsHuman() {
		acted, err := hasHumanActionAtStep(ctx, game, player.ID, game.PhaseStep, "nomination", "nomination_skip")
		if err != nil {
			return err
		}
		if !acted {
			engine.WaitFor(player.ID, "nomination")
		}
		return nil
	}
	role, err := engine.Roles.Get(*player.Role)
	if err != nil {
		return err
	}
	contextText, err := s.context.BuildForPlayer(ctx, game, player)
	if err != nil {
		return err
	}
	result, err := agents.Vote(ctx, player.Provider, player.ModelName, role.BaseInstructions(), player.Personality, contextText,
		"Nominate a player you want to put on trial for elimination. If you think discussion should continue without a nomination yet, set target_id to 0.")
	if err != nil {
		return err
	}

	if result.TargetID <= 0 {
		return recordSkippedAction(ctx, game, "nomination_skip", player, result.Thinking)
	}

	targetID, err := engine.ResolveTargetID(ctx, game, result.TargetID, &player.ID)
	if err != nil {
		return err
	}
	if targetID == nil {
		return recordSkippedAction(ctx, game, "nomination_skip", player, result.Thinking)
	}

	reasoning := sanitizePlayerNumberReferences(ctx, game, result.PublicReasoning)
	_, err = recordSpokenAction(ctx, engine, game, "nomination", player, targetID, map[string]any{
		"thinking":         result.Thinking,
		"public_reasoning": reasoning,
		"phase_step":       game.PhaseStep,
	}, reasoning)

	return err
}

func (s *NominationService) CreateNominationResult(ctx context.Context, game *models.Game, alive []models.Player) (*NominationResult, error) {
	blockedValues, err := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", string(game.Phase)).
		WhereEq("type", "nomination_block").
		Pluck[*string](ctx, "target_player_id")
	if err != nil {
		return nil, err
	}
	blocked := make([]string, 0, len(blockedValues))
	for _, value := range blockedValues {
		if value != nil {
			blocked = append(blocked, *value)
		}
	}

	boundaryID, err := latestVotingBoundaryID(ctx, game)
	if err != nil {
		return nil, err
	}
	query := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", string(game.Phase)).
		WhereEq("type", "nomination")
	if boundaryID != "" {
		query = query.WhereGt("id", boundaryID)
	}
	if len(blocked) > 0 {
		query = query.WhereNotIn("target_player_id", blocked)
	}
	latestNomination, err := query.OrderByDesc("id").First(ctx)
	if err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	if latestNomination.TargetPlayerID == nil {
		return nil, nil
	}

	accused := findAliveByID(alive, *latestNomination.TargetPlayerID)
	if accused == nil {
		return nil, nil
	}

	nominatorID := ""
	if latestNomination.ActorPlayerID != nil {
		nominatorID = *latestNomination.ActorPlayerID
	}
	eventModel, err := createEvent(ctx, game, string(game.Phase), "nomination_result", nil, &accused.ID, map[string]any{
		"message":                fmt.Sprintf("%s has been nominated for trial and awaits a second.", accused.Name),
		"nominator_id":           nominatorID,
		"nomination_result_step": game.PhaseStep,
	}, true)
	if err != nil {
		return nil, err
	}
	_ = event.Dispatch(ctx, events.PlayerActed{GameID: game.ID, Event: eventModel.ToData()})

	return &NominationResult{Accused: accused, NominatorID: nominatorID}, nil
}

func (s *NominationService) CreateNominationSecond(ctx context.Context, game *models.Game, seconder, accused *models.Player, nominatorID string, engine *Engine) (bool, error) {
	if seconder.ID == nominatorID || seconder.Role == nil {
		return false, nil
	}
	if seconder.IsHuman() {
		acted, err := hasHumanActionAtStep(ctx, game, seconder.ID, game.PhaseStep, "nomination_second", "nomination_skip")
		if err != nil {
			return false, err
		}
		if !acted {
			engine.WaitFor(seconder.ID, "second")
		}
		return false, nil
	}
	role, err := engine.Roles.Get(*seconder.Role)
	if err != nil {
		return false, err
	}
	contextText, err := s.context.BuildForPlayer(ctx, game, seconder)
	if err != nil {
		return false, err
	}
	accusedNumber := accused.Order + 1
	contextText += fmt.Sprintf("\n\n## SECONDING DECISION\n%s (target_id: %d) has been nominated. Choose whether to second this nomination now.\nSet target_id=%d to second, or target_id=0 to continue discussion.", accused.Name, accusedNumber, accusedNumber)

	result, err := agents.Vote(ctx, seconder.Provider, seconder.ModelName, role.BaseInstructions(), seconder.Personality, contextText,
		fmt.Sprintf("Do you second the nomination of %s? target_id=%d to second, target_id=0 to continue discussion.", accused.Name, accusedNumber))
	if err != nil {
		return false, err
	}
	if result.TargetID != accusedNumber {
		return false, recordSkippedAction(ctx, game, "nomination_skip", seconder, result.Thinking)
	}

	reasoning := sanitizePlayerNumberReferences(ctx, game, result.PublicReasoning)
	_, err = recordSpokenAction(ctx, engine, game, "nomination_second", seconder, &accused.ID, map[string]any{
		"thinking":         result.Thinking,
		"public_reasoning": reasoning,
		"message":          fmt.Sprintf("%s has seconded the nomination of %s.", seconder.Name, accused.Name),
	}, reasoning)
	if err != nil {
		return false, err
	}

	return true, nil
}

func findAliveByID(players []models.Player, id string) *models.Player {
	for i := range players {
		if players[i].ID == id {
			player := players[i]
			return &player
		}
	}

	return nil
}
