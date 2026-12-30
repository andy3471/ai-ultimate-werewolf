package game

import (
	"context"
	"fmt"
	"math/rand"
	"sort"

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

type NominationResult struct {
	Accused     *models.Player
	NominatorID string
}

type TrialOutcome struct {
	EliminatedID *string
}

type DayActionService struct {
	context *GameContext
}

func NewDayActionService(gameContext *GameContext) *DayActionService {
	return &DayActionService{context: gameContext}
}

func (s *DayActionService) GetOrCreateDiscussionPlan(ctx context.Context, game *models.Game, alive []models.Player) (DiscussionPlan, error) {
	planEvent, err := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", string(game.Phase)).
		WhereEq("type", "discussion_plan").
		OrderByDesc("id").
		First(ctx)
	if err == nil {
		data := planEvent.Values()
		plan := DiscussionPlan{TotalBudget: intData(data, "total_budget")}
		if order, ok := data["opening_order"]; ok {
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
		}
		return plan, nil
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

func (s *DayActionService) CreateDiscussionMessage(ctx context.Context, game *models.Game, speaker *models.Player, prompt string, engine *Engine) error {
	if speaker.Role == nil {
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
		return err
	}
	engine.WaitForAudio(ctx)

	return nil
}

func (s *DayActionService) CreateNomination(ctx context.Context, game *models.Game, player *models.Player, engine *Engine) error {
	if player.Role == nil {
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
		_, err := createEvent(ctx, game, string(game.Phase), "nomination_skip", &player.ID, nil, map[string]any{
			"thinking": result.Thinking,
		}, false)
		return err
	}

	targetID, err := engine.ResolveTargetID(ctx, game, result.TargetID, &player.ID)
	if err != nil {
		return err
	}
	if targetID == nil {
		_, err := createEvent(ctx, game, string(game.Phase), "nomination_skip", &player.ID, nil, map[string]any{
			"thinking": result.Thinking,
		}, false)
		return err
	}

	reasoning := result.PublicReasoning
	eventModel, err := createEvent(ctx, game, string(game.Phase), "nomination", &player.ID, targetID, map[string]any{
		"thinking":         result.Thinking,
		"public_reasoning": reasoning,
		"phase_step":       game.PhaseStep,
	}, true)
	if err != nil {
		return err
	}
	if reasoning != "" {
		if err := engine.GenerateAndAttachAudio(ctx, game, eventModel, player, reasoning); err != nil {
			return err
		}
	}
	if err := event.Dispatch(ctx, events.PlayerActed{GameID: game.ID, Event: eventModel.ToData()}); err != nil {
		return err
	}
	if reasoning != "" {
		engine.WaitForAudio(ctx)
	}

	return nil
}

func (s *DayActionService) CreateNominationResult(ctx context.Context, game *models.Game, alive []models.Player) (*NominationResult, error) {
	blockedValues, err := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", string(game.Phase)).
		WhereEq("type", "nomination_block").
		Pluck[*string](ctx, "target_player_id")
	if err != nil {
		return nil, err
	}
	blocked := make([]string, 0)
	for _, value := range blockedValues {
		if value != nil {
			blocked = append(blocked, *value)
		}
	}

	query := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", string(game.Phase)).
		WhereEq("type", "nomination")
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

	var accused *models.Player
	for i := range alive {
		if alive[i].ID == *latestNomination.TargetPlayerID {
			p := alive[i]
			accused = &p
			break
		}
	}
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

func (s *DayActionService) CreateNominationSecond(ctx context.Context, game *models.Game, seconder, accused *models.Player, nominatorID string, engine *Engine) (bool, error) {
	if seconder.ID == nominatorID {
		return false, nil
	}
	if seconder.Role == nil {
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
	contextText += fmt.Sprintf("\n\n## SECONDING DECISION\n%s [%d] has been nominated. Choose whether to second this nomination now.\nSet target_id=%d to second, or target_id=0 to continue discussion.", accused.Name, accusedNumber, accusedNumber)

	result, err := agents.Vote(ctx, seconder.Provider, seconder.ModelName, role.BaseInstructions(), seconder.Personality, contextText,
		fmt.Sprintf("Do you second the nomination of %s? target_id=%d to second, target_id=0 to continue discussion.", accused.Name, accusedNumber))
	if err != nil {
		return false, err
	}
	if result.TargetID != accusedNumber {
		_, err := createEvent(ctx, game, string(game.Phase), "nomination_skip", &seconder.ID, nil, map[string]any{
			"thinking": result.Thinking,
		}, false)
		return false, err
	}

	reasoning := result.PublicReasoning
	eventModel, err := createEvent(ctx, game, string(game.Phase), "nomination_second", &seconder.ID, &accused.ID, map[string]any{
		"thinking":         result.Thinking,
		"public_reasoning": reasoning,
		"message":          fmt.Sprintf("%s has seconded the nomination of %s.", seconder.Name, accused.Name),
	}, true)
	if err != nil {
		return false, err
	}
	if reasoning != "" {
		if err := engine.GenerateAndAttachAudio(ctx, game, eventModel, seconder, reasoning); err != nil {
			return false, err
		}
	}
	if err := event.Dispatch(ctx, events.PlayerActed{GameID: game.ID, Event: eventModel.ToData()}); err != nil {
		return false, err
	}
	if reasoning != "" {
		engine.WaitForAudio(ctx)
	}

	return true, nil
}

func (s *DayActionService) CreateDefenseSpeech(ctx context.Context, game *models.Game, accused *models.Player, engine *Engine) error {
	if accused.Role == nil {
		return nil
	}
	role, err := engine.Roles.Get(*accused.Role)
	if err != nil {
		return err
	}
	contextText, err := s.context.BuildForPlayer(ctx, game, accused)
	if err != nil {
		return err
	}
	contextText += "\n\n## YOU ARE ON TRIAL\nThe village has nominated you for elimination. This is your chance to defend yourself. Convince them you are not a werewolf!"

	result, err := agents.Discussion(ctx, accused.Provider, accused.ModelName, role.BaseInstructions(), accused.Personality, contextText,
		"You are on trial! Make your defense speech. Convince the village to spare you.")
	if err != nil {
		return err
	}

	message := result.Message
	eventModel, err := createEvent(ctx, game, string(game.Phase), "defense_speech", &accused.ID, nil, map[string]any{
		"thinking": result.Thinking,
		"message":  message,
	}, true)
	if err != nil {
		return err
	}
	if err := engine.GenerateAndAttachAudio(ctx, game, eventModel, accused, message); err != nil {
		return err
	}
	if err := event.Dispatch(ctx, events.PlayerActed{GameID: game.ID, Event: eventModel.ToData()}); err != nil {
		return err
	}
	engine.WaitForAudio(ctx)

	return nil
}

func (s *DayActionService) CreateDefenseDiscussionMessage(ctx context.Context, game *models.Game, speaker *models.Player, prompt string, engine *Engine) error {
	if speaker.Role == nil {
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
	result, err := agents.Discussion(ctx, speaker.Provider, speaker.ModelName, role.BaseInstructions(), speaker.Personality, contextText, prompt)
	if err != nil {
		return err
	}

	message := result.Message
	eventModel, err := createEvent(ctx, game, string(game.Phase), "defense_speech", &speaker.ID, nil, map[string]any{
		"thinking": result.Thinking,
		"message":  message,
	}, true)
	if err != nil {
		return err
	}
	if err := engine.GenerateAndAttachAudio(ctx, game, eventModel, speaker, message); err != nil {
		return err
	}
	if err := event.Dispatch(ctx, events.PlayerActed{GameID: game.ID, Event: eventModel.ToData()}); err != nil {
		return err
	}
	engine.WaitForAudio(ctx)

	return nil
}

func (s *DayActionService) CreateTrialVote(ctx context.Context, game *models.Game, voter, accused *models.Player, engine *Engine) error {
	if voter.Role == nil {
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
	contextText += fmt.Sprintf("\n\n## TRIAL VOTE\n%s [%d] is on trial. You heard their defense. Vote YES to eliminate them or NO to spare them.\nSet target_id to %d if you vote YES (eliminate), or 0 if you vote NO (spare).", accused.Name, accusedNumber, accusedNumber)

	result, err := agents.Vote(ctx, voter.Provider, voter.ModelName, role.BaseInstructions(), voter.Personality, contextText,
		fmt.Sprintf("Vote on %s's fate. target_id=%d for YES (eliminate), target_id=0 for NO (spare). Do not include any speech or statement.", accused.Name, accusedNumber))
	if err != nil {
		return err
	}

	votedYes := result.TargetID == accusedNumber
	var targetID *string
	if votedYes {
		targetID = &accused.ID
	}
	voteValue := "no"
	if votedYes {
		voteValue = "yes"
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

func (s *DayActionService) CreateTrialOutcome(ctx context.Context, game *models.Game, accused *models.Player, engine *Engine) (*TrialOutcome, error) {
	aliveCount, err := model.Query[models.Player]().WhereEq("game_id", game.ID).WhereEq("is_alive", true).Count(ctx)
	if err != nil {
		return nil, err
	}
	requiredYes := aliveCount/2 + 1
	yesVotes, err := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", string(game.Phase)).
		WhereEq("type", "vote").
		WhereEq("target_player_id", accused.ID).
		Count(ctx)
	if err != nil {
		return nil, err
	}
	totalVotes, err := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", string(game.Phase)).
		WhereEq("type", "vote").
		Count(ctx)
	if err != nil {
		return nil, err
	}
	noVotes := maxInt(0, totalVotes-yesVotes)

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
		accused.IsAlive = false
		if err := model.Save(ctx, accused); err != nil {
			return nil, err
		}
		roleValue := ""
		if accused.Role != nil {
			roleValue = string(*accused.Role)
		}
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

		_, err = createEvent(ctx, game, string(game.Phase), "vote_outcome", nil, nil, map[string]any{
			"eliminated_id": accused.ID,
		}, false)
		if err != nil {
			return nil, err
		}

		id := accused.ID
		return &TrialOutcome{EliminatedID: &id}, nil
	}

	noElimEvent, err := createEvent(ctx, game, string(game.Phase), "no_elimination", nil, &accused.ID, map[string]any{
		"message": fmt.Sprintf("%s has been spared by the village (%d yes, %d no).", accused.Name, yesVotes, noVotes),
	}, true)
	if err != nil {
		return nil, err
	}
	_ = event.Dispatch(ctx, events.PlayerActed{GameID: game.ID, Event: noElimEvent.ToData()})
	engine.AddDelaySeconds(3)

	_, err = createEvent(ctx, game, string(game.Phase), "vote_outcome", nil, nil, map[string]any{
		"eliminated_id": nil,
	}, false)
	if err != nil {
		return nil, err
	}

	return &TrialOutcome{EliminatedID: nil}, nil
}

func (s *DayActionService) AddDiscussionExtension(ctx context.Context, game *models.Game, aliveCount int) error {
	extraBudget := maxInt(2, aliveCount/2)
	_, err := createEvent(ctx, game, string(models.PhaseDayDiscussion), "discussion_extension", nil, nil, map[string]any{
		"extra_budget": extraBudget,
	}, false)

	return err
}

func parseEliminatedID(data map[string]any) *string {
	value, ok := data["eliminated_id"]
	if !ok || value == nil {
		return nil
	}
	if id, ok := value.(string); ok {
		return &id
	}

	return nil
}

func sortAliveByOrder(players []models.Player) []models.Player {
	sorted := append([]models.Player(nil), players...)
	sort.SliceStable(sorted, func(i, j int) bool { return sorted[i].Order < sorted[j].Order })
	return sorted
}
