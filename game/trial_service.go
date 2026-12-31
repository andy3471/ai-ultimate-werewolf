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

type TrialOutcome struct {
	EliminatedID *string
}

type TrialService struct {
	context *GameContext
}

func NewTrialService(gameContext *GameContext) *TrialService {
	return &TrialService{context: gameContext}
}

func (s *TrialService) CreateDefenseSpeech(ctx context.Context, game *models.Game, accused *models.Player, engine *Engine) error {
	contextSuffix := "\n\n## YOU ARE ON TRIAL\nThe village has nominated you for elimination. This is your chance to defend yourself. Convince them you are not a werewolf!"
	prompt := "You are on trial! Make a brief defense speech (1-2 sentences) to convince the village to spare you."

	return s.createDefenseSpeech(ctx, game, accused, contextSuffix, prompt, engine)
}

func (s *TrialService) CreateDefenseDiscussionMessage(ctx context.Context, game *models.Game, speaker *models.Player, prompt string, engine *Engine) error {
	return s.createDefenseSpeech(ctx, game, speaker, "", prompt, engine)
}

func (s *TrialService) createDefenseSpeech(ctx context.Context, game *models.Game, speaker *models.Player, contextSuffix, prompt string, engine *Engine) error {
	if speaker.Role == nil {
		return nil
	}
	if speaker.IsHuman() {
		acted, err := hasHumanActionAtStep(ctx, game, speaker.ID, game.PhaseStep, "defense_speech")
		if err != nil {
			return err
		}
		if !acted {
			engine.WaitFor(speaker.ID, "defense")
		}
		return nil
	}
	role, err := engine.Roles.Get(*speaker.Role)
	if err != nil {
		return err
	}
	contextText, err := s.context.BuildForPlayer(ctx, game, speaker)
	if err != nil {
		return err
	}
	contextText += contextSuffix

	result, err := agents.Discussion(ctx, speaker.Provider, speaker.ModelName, role.BaseInstructions(), speaker.Personality, contextText, prompt)
	if err != nil {
		return err
	}

	message := sanitizePlayerNumberReferences(ctx, game, result.Message)
	_, err = recordSpokenAction(ctx, engine, game, "defense_speech", speaker, nil, map[string]any{
		"thinking": result.Thinking,
		"message":  message,
	}, message)

	return err
}

func (s *TrialService) CreateTrialVote(ctx context.Context, game *models.Game, voter, accused *models.Player, engine *Engine) error {
	if voter.Role == nil {
		return nil
	}
	if voter.IsHuman() {
		acted, err := hasHumanActionAtStep(ctx, game, voter.ID, game.PhaseStep, "vote")
		if err != nil {
			return err
		}
		if !acted {
			engine.WaitFor(voter.ID, "vote")
		}
		return nil
	}
	role, err := engine.Roles.Get(*voter.Role)
	if err != nil {
		return err
	}
	accusedNumber := accused.Order + 1
	contextText, err := s.context.BuildForPlayer(ctx, game, voter)
	if err != nil {
		return err
	}
	contextText += fmt.Sprintf("\n\n## TRIAL VOTE\n%s (target_id: %d) is on trial. You heard their defense. Vote YES to eliminate them or NO to spare them.\nSet target_id to %d if you vote YES (eliminate), or 0 if you vote NO (spare).", accused.Name, accusedNumber, accusedNumber)

	result, err := agents.Vote(ctx, voter.Provider, voter.ModelName, role.BaseInstructions(), voter.Personality, contextText,
		fmt.Sprintf("Vote on %s's fate. target_id=%d for YES (eliminate), target_id=0 for NO (spare). Do not include any speech or statement.", accused.Name, accusedNumber))
	if err != nil {
		return err
	}

	votedYes := result.TargetID == accusedNumber
	voteValue := "no"
	var targetID *string
	if votedYes {
		voteValue = "yes"
		targetID = &accused.ID
	}
	eventModel, err := createEvent(ctx, game, string(game.Phase), "vote", &voter.ID, targetID, map[string]any{
		"thinking":         result.Thinking,
		"public_reasoning": "",
		"vote":             voteValue,
	}, true)
	if err != nil {
		return err
	}
	_ = event.Dispatch(ctx, events.PlayerActed{GameID: game.ID, Event: eventModel.ToData()})

	return nil
}

func (s *TrialService) CreateTrialOutcome(ctx context.Context, game *models.Game, accused *models.Player, engine *Engine) (*TrialOutcome, error) {
	aliveCount, err := model.Query[models.Player]().WhereEq("game_id", game.ID).WhereEq("is_alive", true).Count(ctx)
	if err != nil {
		return nil, err
	}
	boundaryID, err := latestVotingBoundaryID(ctx, game)
	if err != nil {
		return nil, err
	}
	requiredYes := aliveCount/2 + 1
	yesVotes, err := countPhaseEventType(ctx, game, "vote", &accused.ID, boundaryID)
	if err != nil {
		return nil, err
	}
	totalVotes, err := countPhaseEventType(ctx, game, "vote", nil, boundaryID)
	if err != nil {
		return nil, err
	}
	noVotes := max(0, totalVotes-yesVotes)

	voteTallyEvent, err := createEvent(ctx, game, string(game.Phase), "vote_tally", nil, &accused.ID, map[string]any{
		"message":      fmt.Sprintf("Trial vote for %s: %d yes, %d no.", accused.Name, yesVotes, noVotes),
		"yes":          yesVotes,
		"no":           noVotes,
		"required_yes": requiredYes,
	}, true)
	if err != nil {
		return nil, err
	}
	_ = event.Dispatch(ctx, events.PlayerActed{GameID: game.ID, Event: voteTallyEvent.ToData()})
	engine.AddDelaySeconds(3)

	if yesVotes >= requiredYes {
		return s.eliminateByVote(ctx, game, accused, yesVotes, noVotes, engine)
	}

	noElimEvent, err := createEvent(ctx, game, string(game.Phase), "no_elimination", nil, &accused.ID, map[string]any{
		"message": fmt.Sprintf("%s has been spared by the village (%d yes, %d no).", accused.Name, yesVotes, noVotes),
	}, true)
	if err != nil {
		return nil, err
	}
	_ = event.Dispatch(ctx, events.PlayerActed{GameID: game.ID, Event: noElimEvent.ToData()})
	engine.AddDelaySeconds(3)

	if _, err := createEvent(ctx, game, string(game.Phase), "vote_outcome", nil, nil, map[string]any{
		"eliminated_id": nil,
	}, false); err != nil {
		return nil, err
	}

	return &TrialOutcome{EliminatedID: nil}, nil
}

func (s *TrialService) eliminateByVote(ctx context.Context, game *models.Game, accused *models.Player, yesVotes, noVotes int, engine *Engine) (*TrialOutcome, error) {
	accused.IsAlive = false
	if err := model.Save(ctx, accused); err != nil {
		return nil, err
	}
	roleValue := roleName(accused)
	eliminationEvent, err := createEvent(ctx, game, string(game.Phase), "elimination", nil, &accused.ID, map[string]any{
		"message":       fmt.Sprintf("%s has been eliminated by the village. Their role is confirmed: %s.", accused.Name, roleValue),
		"role_revealed": roleValue,
		"votes_yes":     yesVotes,
		"votes_no":      noVotes,
	}, true)
	if err != nil {
		return nil, err
	}
	_ = event.Dispatch(ctx, events.PlayerEliminated{
		GameID:   game.ID,
		Event:    eliminationEvent.ToData(),
		PlayerID: accused.ID,
		Role:     roleValue,
	})
	engine.AddDelaySeconds(3)

	if _, err := createEvent(ctx, game, string(game.Phase), "vote_outcome", nil, nil, map[string]any{
		"eliminated_id": accused.ID,
	}, false); err != nil {
		return nil, err
	}

	id := accused.ID
	return &TrialOutcome{EliminatedID: &id}, nil
}

func countPhaseEventType(ctx context.Context, game *models.Game, eventType string, targetID *string, afterID string) (int, error) {
	query := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", string(game.Phase)).
		WhereEq("type", eventType)
	if afterID != "" {
		query = query.WhereGt("id", afterID)
	}
	if targetID != nil {
		query = query.WhereEq("target_player_id", *targetID)
	}

	return query.Count(ctx)
}
