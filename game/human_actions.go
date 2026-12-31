package game

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

type ActionError struct {
	Message string
}

func (e *ActionError) Error() string { return e.Message }

type HumanAction struct {
	Type      string
	Message   string
	TargetID  string
	Vote      string
	Pass      bool
	Skip      bool
	Interrupt bool
}

func SubmitHumanAction(ctx context.Context, game *models.Game, player *models.Player, action HumanAction) error {
	if err := refreshGame(ctx, game); err != nil {
		return err
	}
	if err := model.Refresh(ctx, player); err != nil {
		return err
	}
	if game.Status.IsTerminal() || game.Phase == models.PhaseGameOver {
		return actionError("The game has ended.")
	}

	engine := NewEngine()
	var err error
	switch action.Type {
	case "discussion":
		err = submitHumanDiscussion(ctx, engine, game, player, action)
	case "nomination":
		err = submitHumanNomination(ctx, engine, game, player, action)
	case "second":
		err = submitHumanSecond(ctx, engine, game, player, action)
	case "vote":
		err = submitHumanVote(ctx, engine, game, player, action)
	case "defense":
		err = submitHumanDefense(ctx, engine, game, player, action)
	case "night_action":
		err = submitHumanNightAction(ctx, engine, game, player, action)
	case "dying_speech":
		err = submitHumanDyingSpeech(ctx, engine, game, player, action)
	case "hunter_shot":
		err = submitHumanHunterShot(ctx, engine, game, player, action)
	default:
		return actionError("Unknown action.")
	}
	if err != nil {
		return err
	}

	game.PhaseStep++
	return model.Save(ctx, game)
}

func actionError(format string, args ...any) error {
	return &ActionError{Message: fmt.Sprintf(format, args...)}
}

func hasEventForActor(ctx context.Context, game *models.Game, actorID, eventType string) (bool, error) {
	return model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", string(game.Phase)).
		WhereEq("actor_player_id", actorID).
		WhereEq("type", eventType).
		Exists(ctx)
}

func hasHumanActionAtStep(ctx context.Context, game *models.Game, actorID string, phaseStep int, eventTypes ...string) (bool, error) {
	events, err := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", string(game.Phase)).
		WhereEq("actor_player_id", actorID).
		WhereIn("type", eventTypes).
		Get(ctx)
	if err != nil {
		return false, err
	}
	for _, eventModel := range events {
		if intData(eventModel.Values(), "phase_step") == phaseStep {
			return true, nil
		}
	}

	return false, nil
}

func submitHumanDiscussion(ctx context.Context, engine *Engine, game *models.Game, player *models.Player, action HumanAction) error {
	if !player.IsAlive {
		return actionError("Dead players cannot speak.")
	}
	if game.Phase != models.PhaseDayDiscussion {
		return actionError("It is not the discussion phase.")
	}

	if action.Pass {
		expected, err := engine.expectedDiscussionSpeaker(ctx, game)
		if err != nil {
			return err
		}
		if expected == nil || expected.ID != player.ID {
			return actionError("You can only pass when it is your turn.")
		}
	}
	acted, err := hasHumanActionAtStep(ctx, game, player.ID, game.PhaseStep, "discussion", "discussion_pass")
	if err != nil {
		return err
	}
	if acted && !action.Interrupt {
		return actionError("You have already acted for this turn.")
	}
	if acted && action.Pass {
		return actionError("You have already acted for this turn.")
	}

	if action.Pass {
		_, err := createEvent(ctx, game, string(game.Phase), "discussion_pass", &player.ID, nil, map[string]any{
			"thinking":   "",
			"phase_step": game.PhaseStep,
		}, false)
		return err
	}

	message := strings.TrimSpace(action.Message)
	if message == "" {
		return actionError("Enter a message to speak.")
	}
	if len([]rune(message)) > 1000 {
		return actionError("Keep your message under 1000 characters.")
	}

	var targetID *string
	var addressedValue any
	if action.TargetID != "" {
		target, err := findAliveTarget(ctx, game, action.TargetID, player.ID)
		if err != nil {
			return err
		}
		targetID = &target.ID
		addressedValue = target.ID
	}
	eventModel, err := createEvent(ctx, game, string(game.Phase), "discussion", &player.ID, targetID, map[string]any{
		"thinking":            "",
		"message":             message,
		"addressed_player_id": addressedValue,
		"phase_step":          game.PhaseStep,
	}, true)
	if err != nil {
		return err
	}
	_ = event.Dispatch(ctx, events.PlayerActed{GameID: game.ID, Event: eventModel.ToData()})

	return nil
}

func (e *Engine) expectedDiscussionSpeaker(ctx context.Context, game *models.Game) (*models.Player, error) {
	alive, err := alivePlayers(ctx, game.ID)
	if err != nil {
		return nil, err
	}
	if len(alive) == 0 {
		return nil, nil
	}

	plan, err := e.Discussion.GetOrCreateDiscussionPlan(ctx, game, alive)
	if err != nil {
		return nil, err
	}
	budget, err := e.discussionBudget(ctx, game, len(alive), plan.TotalBudget)
	if err != nil {
		return nil, err
	}
	trialSpared, err := hasEvent(ctx, game.ID, game.Round, string(models.PhaseDayVoting), "no_elimination")
	if err != nil {
		return nil, err
	}

	if !trialSpared && game.PhaseStep < len(plan.OpeningOrder) {
		expectedID := plan.OpeningOrder[game.PhaseStep]
		for i := range alive {
			if alive[i].ID == expectedID {
				return &alive[i], nil
			}
		}
		return nil, nil
	}

	discussionCount, err := e.discussionCount(ctx, game)
	if err != nil {
		return nil, err
	}
	passStreak, err := e.trailingPassStreak(ctx, game, budget.passStreak)
	if err != nil {
		return nil, err
	}
	if passStreak >= budget.passStreak || discussionCount >= budget.hard {
		return nil, nil
	}
	if discussionCount >= budget.base && e.discussionCanClose(ctx, game) {
		return nil, nil
	}

	speechCounts, err := e.speechCounts(ctx, game)
	if err != nil {
		return nil, err
	}
	lastSpeakerID, addressedID := e.lastDiscussionSpeaker(ctx, game)
	speaker, _ := selectDiscussionSpeaker(alive, speechCounts, lastSpeakerID, addressedID)

	return speaker, nil
}

func submitHumanNomination(ctx context.Context, engine *Engine, game *models.Game, player *models.Player, action HumanAction) error {
	if !player.IsAlive {
		return actionError("Dead players cannot nominate.")
	}
	if game.Phase != models.PhaseDayVoting {
		return actionError("Nominations are not open.")
	}
	alive, err := alivePlayers(ctx, game.ID)
	if err != nil {
		return err
	}
	boundaryID, err := latestVotingBoundaryID(ctx, game)
	if err != nil {
		return err
	}
	nominationResult, err := latestVotingEvent(ctx, game, "nomination_result", boundaryID)
	if err != nil {
		return err
	}
	stage, err := engine.resolveVotingStage(ctx, game, alive, nominationResult, boundaryID)
	if err != nil {
		return err
	}
	if stage != DayVotingCollectingNominations || game.PhaseStep >= len(alive) {
		return actionError("Nominations are not open.")
	}
	if alive[game.PhaseStep].ID != player.ID {
		return actionError("It is not your turn to nominate.")
	}
	acted, err := hasHumanActionAtStep(ctx, game, player.ID, game.PhaseStep, "nomination", "nomination_skip")
	if err != nil {
		return err
	}
	if acted {
		return actionError("You have already acted for this turn.")
	}

	if action.Skip {
		_, err := createEvent(ctx, game, string(game.Phase), "nomination_skip", &player.ID, nil, map[string]any{
			"thinking":   "",
			"phase_step": game.PhaseStep,
			"stage":      "nomination",
		}, false)
		return err
	}
	if action.TargetID == "" {
		return actionError("Choose a player to nominate.")
	}
	target, err := findAliveTarget(ctx, game, action.TargetID, player.ID)
	if err != nil {
		return err
	}
	blocked, err := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", string(game.Phase)).
		WhereEq("type", "nomination_block").
		WhereEq("target_player_id", target.ID).
		Exists(ctx)
	if err != nil {
		return err
	}
	if blocked {
		return actionError("That player cannot be nominated again today.")
	}

	reasoning := strings.TrimSpace(action.Message)
	eventModel, err := createEvent(ctx, game, string(game.Phase), "nomination", &player.ID, &target.ID, map[string]any{
		"thinking":         "",
		"public_reasoning": reasoning,
		"phase_step":       game.PhaseStep,
	}, true)
	if err != nil {
		return err
	}
	_ = event.Dispatch(ctx, events.PlayerActed{GameID: game.ID, Event: eventModel.ToData()})

	return nil
}

func submitHumanSecond(ctx context.Context, engine *Engine, game *models.Game, player *models.Player, action HumanAction) error {
	if !player.IsAlive {
		return actionError("Dead players cannot second nominations.")
	}
	if game.Phase != models.PhaseDayVoting {
		return actionError("There is no nomination to second.")
	}
	alive, err := alivePlayers(ctx, game.ID)
	if err != nil {
		return err
	}
	boundaryID, err := latestVotingBoundaryID(ctx, game)
	if err != nil {
		return err
	}
	nominationResult, err := latestVotingEvent(ctx, game, "nomination_result", boundaryID)
	if err != nil || nominationResult == nil {
		return actionError("There is no nomination to second.")
	}
	stage, err := engine.resolveVotingStage(ctx, game, alive, nominationResult, boundaryID)
	if err != nil {
		return err
	}
	if stage != DayVotingCollectingSeconds {
		return actionError("There is no nomination to second.")
	}
	step := intData(nominationResult.Values(), "nomination_result_step")
	if step == 0 {
		step = len(alive)
	}
	windows := AfterNominationResultWindows(len(alive), step)
	index := windows.SeconderIndex(game.PhaseStep)
	if index < 0 || index >= len(alive) || alive[index].ID != player.ID {
		return actionError("It is not your turn to respond to the nomination.")
	}
	nominatorID := stringData(nominationResult.Values(), "nominator_id")
	if nominatorID == player.ID {
		return actionError("You cannot second your own nomination.")
	}
	acted, err := hasHumanActionAtStep(ctx, game, player.ID, game.PhaseStep, "nomination_second", "nomination_skip")
	if err != nil {
		return err
	}
	if acted {
		return actionError("You have already acted for this turn.")
	}
	if action.Skip {
		_, err := createEvent(ctx, game, string(game.Phase), "nomination_skip", &player.ID, nil, map[string]any{
			"thinking":   "",
			"phase_step": game.PhaseStep,
			"stage":      "second",
		}, false)
		return err
	}

	accused, err := engine.accusedFromNomination(ctx, game, nominationResult)
	if err != nil || accused == nil {
		return actionError("There is no nomination to second.")
	}
	eventModel, err := createEvent(ctx, game, string(game.Phase), "nomination_second", &player.ID, &accused.ID, map[string]any{
		"thinking":         "",
		"public_reasoning": strings.TrimSpace(action.Message),
		"message":          fmt.Sprintf("%s has seconded the nomination of %s.", player.Name, accused.Name),
		"phase_step":       game.PhaseStep,
		"stage":            "second",
	}, true)
	if err != nil {
		return err
	}
	_ = event.Dispatch(ctx, events.PlayerActed{GameID: game.ID, Event: eventModel.ToData()})

	return nil
}

func submitHumanDefense(ctx context.Context, engine *Engine, game *models.Game, player *models.Player, action HumanAction) error {
	if !player.IsAlive {
		return actionError("Dead players cannot defend.")
	}
	if game.Phase != models.PhaseDayVoting {
		return actionError("There is no trial defense in progress.")
	}
	alive, err := alivePlayers(ctx, game.ID)
	if err != nil {
		return err
	}
	boundaryID, err := latestVotingBoundaryID(ctx, game)
	if err != nil {
		return err
	}
	nominationResult, err := latestVotingEvent(ctx, game, "nomination_result", boundaryID)
	if err != nil || nominationResult == nil {
		return actionError("There is no trial defense in progress.")
	}
	stage, err := engine.resolveVotingStage(ctx, game, alive, nominationResult, boundaryID)
	if err != nil {
		return err
	}
	if stage != DayVotingDefense {
		return actionError("There is no trial defense in progress.")
	}
	accused, err := engine.accusedFromNomination(ctx, game, nominationResult)
	if err != nil || accused == nil {
		return actionError("There is no trial defense in progress.")
	}
	defenseCount, err := countPhaseEventType(ctx, game, "defense_speech", nil, boundaryID)
	if err != nil {
		return err
	}
	expected := accused
	if defenseCount > 0 {
		expected = nil
		for i := range alive {
			if alive[i].ID != accused.ID {
				expected = &alive[i]
				break
			}
		}
	}
	if expected == nil || expected.ID != player.ID {
		return actionError("It is not your turn to give a defense.")
	}
	acted, err := hasHumanActionAtStep(ctx, game, player.ID, game.PhaseStep, "defense_speech")
	if err != nil {
		return err
	}
	if acted {
		return actionError("You have already acted for this turn.")
	}
	message := strings.TrimSpace(action.Message)
	if message == "" {
		return actionError("Enter your defense.")
	}
	eventModel, err := createEvent(ctx, game, string(game.Phase), "defense_speech", &player.ID, nil, map[string]any{
		"thinking":   "",
		"message":    message,
		"phase_step": game.PhaseStep,
	}, true)
	if err != nil {
		return err
	}
	_ = event.Dispatch(ctx, events.PlayerActed{GameID: game.ID, Event: eventModel.ToData()})

	return nil
}

func submitHumanVote(ctx context.Context, engine *Engine, game *models.Game, player *models.Player, action HumanAction) error {
	if !player.IsAlive {
		return actionError("Dead players cannot vote.")
	}
	if game.Phase != models.PhaseDayVoting {
		return actionError("There is no trial vote in progress.")
	}
	if action.Vote != "yes" && action.Vote != "no" {
		return actionError("Vote must be yes or no.")
	}
	alive, err := alivePlayers(ctx, game.ID)
	if err != nil {
		return err
	}
	boundaryID, err := latestVotingBoundaryID(ctx, game)
	if err != nil {
		return err
	}
	nominationResult, err := latestVotingEvent(ctx, game, "nomination_result", boundaryID)
	if err != nil || nominationResult == nil {
		return actionError("There is no trial vote in progress.")
	}
	stage, err := engine.resolveVotingStage(ctx, game, alive, nominationResult, boundaryID)
	if err != nil {
		return err
	}
	if stage != DayVotingTrialVote {
		return actionError("There is no trial vote in progress.")
	}
	accused, err := engine.accusedFromNomination(ctx, game, nominationResult)
	if err != nil || accused == nil {
		return actionError("There is no trial vote in progress.")
	}
	voteQuery := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", string(game.Phase)).
		WhereEq("type", "vote").
		WhereEq("actor_player_id", player.ID)
	if boundaryID != "" {
		voteQuery = voteQuery.WhereGt("id", boundaryID)
	}
	voted, err := voteQuery.Exists(ctx)
	if err != nil {
		return err
	}
	if voted {
		return actionError("You have already voted.")
	}

	expected := firstAliveWithoutVote(ctx, game, alive, boundaryID)
	if expected == nil || expected.ID != player.ID {
		return actionError("It is not your turn to vote.")
	}

	var targetID *string
	if action.Vote == "yes" {
		targetID = &accused.ID
	}
	eventModel, err := createEvent(ctx, game, string(game.Phase), "vote", &player.ID, targetID, map[string]any{
		"thinking":         "",
		"public_reasoning": strings.TrimSpace(action.Message),
		"vote":             action.Vote,
		"phase_step":       game.PhaseStep,
	}, true)
	if err != nil {
		return err
	}
	_ = event.Dispatch(ctx, events.PlayerActed{GameID: game.ID, Event: eventModel.ToData()})

	return nil
}

func firstAliveWithoutVote(ctx context.Context, game *models.Game, alive []models.Player, boundaryID string) *models.Player {
	query := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", string(game.Phase)).
		WhereEq("type", "vote")
	if boundaryID != "" {
		query = query.WhereGt("id", boundaryID)
	}
	voteActorIDs, err := query.Pluck[*string](ctx, "actor_player_id")
	if err != nil {
		return nil
	}
	voted := make(map[string]bool)
	for _, id := range voteActorIDs {
		if id != nil {
			voted[*id] = true
		}
	}
	for i := range alive {
		if !voted[alive[i].ID] {
			return &alive[i]
		}
	}

	return nil
}

func (e *Engine) expectedNightActor(ctx context.Context, game *models.Game) (*models.Player, error) {
	slots := make([]*models.Player, 0)
	for _, role := range e.nightRoles() {
		if role.SkipNightPhase(game) {
			continue
		}
		actors, err := role.NightActors(ctx, game)
		if err != nil {
			return nil, err
		}
		if len(actors) == 0 {
			continue
		}
		if role.RequiresAllActorsBeforeResolve() {
			for i := range actors {
				actor := actors[i]
				slots = append(slots, &actor)
			}
			slots = append(slots, nil)
			continue
		}
		actor := actors[0]
		slots = append(slots, &actor)
	}
	if game.PhaseStep < 0 || game.PhaseStep >= len(slots) {
		return nil, nil
	}

	return slots[game.PhaseStep], nil
}

func submitHumanNightAction(ctx context.Context, engine *Engine, game *models.Game, player *models.Player, action HumanAction) error {
	if !player.IsAlive {
		return actionError("Dead players cannot take night actions.")
	}
	if game.Phase != models.PhaseNight {
		return actionError("It is not night.")
	}
	if player.Role == nil {
		return actionError("You have no night action.")
	}
	role, err := engine.Roles.Get(*player.Role)
	if err != nil {
		return err
	}
	if !role.HasNightAction() || role.SkipNightPhase(game) {
		return actionError("You have no night action tonight.")
	}
	expected, err := engine.expectedNightActor(ctx, game)
	if err != nil {
		return err
	}
	if expected == nil || expected.ID != player.ID {
		return actionError("It is not your turn for a night action.")
	}
	if action.TargetID == "" {
		return actionError("Choose a target.")
	}
	target, err := findAliveTarget(ctx, game, action.TargetID, "")
	if err != nil {
		return err
	}

	eventType := ""
	data := map[string]any{
		"thinking":         "",
		"public_reasoning": strings.TrimSpace(action.Message),
		"phase_step":       game.PhaseStep,
	}
	switch *player.Role {
	case models.RoleWerewolf:
		if target.ID == player.ID {
			return actionError("You cannot target yourself.")
		}
		if target.Role != nil && *target.Role == models.RoleWerewolf {
			return actionError("You cannot target another werewolf.")
		}
		eventType = "werewolf_kill"
	case models.RoleSeer:
		if target.ID == player.ID {
			return actionError("You cannot investigate yourself.")
		}
		eventType = "seer_investigate"
		data["result"], _ = investigationResult(target, engine.Roles)
		data["requested_target_id"] = target.Order + 1
		data["resolved_target_id"] = target.ID
	case models.RoleBodyguard:
		lastProtected, err := lastProtectedPlayerID(ctx, game, player)
		if err != nil {
			return err
		}
		if lastProtected != nil && *lastProtected == target.ID {
			return actionError("You cannot protect the same player two nights in a row.")
		}
		eventType = "bodyguard_protect"
	default:
		return actionError("You have no night action tonight.")
	}

	acted, err := hasEventForActor(ctx, game, player.ID, eventType)
	if err != nil {
		return err
	}
	if acted {
		return actionError("You have already submitted your night action.")
	}

	eventModel, err := createEvent(ctx, game, string(game.Phase), eventType, &player.ID, &target.ID, data, false)
	if err != nil {
		return err
	}
	_ = event.Dispatch(ctx, events.PlayerActed{GameID: game.ID, Event: eventModel.ToData()})

	return nil
}

func submitHumanDyingSpeech(ctx context.Context, engine *Engine, game *models.Game, player *models.Player, action HumanAction) error {
	if player.IsAlive {
		return actionError("You are still alive.")
	}
	if game.Phase == models.PhaseDawn {
		dawnEvents, err := phaseEvents(ctx, game, "death", "bodyguard_save", "no_death")
		if err != nil {
			return err
		}
		if game.PhaseStep-len(dawnEvents) != dawnDyingSpeech {
			return actionError("You cannot give a dying speech right now.")
		}
		resolution, err := engine.GetOrCreateDawnResolution(ctx, game)
		if err != nil {
			return err
		}
		if killedID, _ := resolution["killed_player_id"].(string); killedID != player.ID {
			return actionError("You cannot give a dying speech right now.")
		}
	} else if game.Phase == models.PhaseDayVoting {
		alive, err := alivePlayers(ctx, game.ID)
		if err != nil {
			return err
		}
		boundaryID, err := latestVotingBoundaryID(ctx, game)
		if err != nil {
			return err
		}
		nominationResult, err := latestVotingEvent(ctx, game, "nomination_result", boundaryID)
		if err != nil || nominationResult == nil {
			return actionError("You cannot give a dying speech right now.")
		}
		stage, err := engine.resolveVotingStage(ctx, game, alive, nominationResult, boundaryID)
		if err != nil {
			return err
		}
		eliminated, err := engine.trialEliminatedPlayer(ctx, game)
		if err != nil {
			return err
		}
		if stage != DayVotingDyingSpeech || eliminated == nil || eliminated.ID != player.ID {
			return actionError("You cannot give a dying speech right now.")
		}
	} else {
		return actionError("You cannot give a dying speech right now.")
	}
	acted, err := hasEventForActor(ctx, game, player.ID, "dying_speech")
	if err != nil {
		return err
	}
	if acted {
		return actionError("You have already given your last words.")
	}
	message := strings.TrimSpace(action.Message)
	if message == "" {
		return actionError("Enter your last words.")
	}
	eventModel, err := createEvent(ctx, game, string(game.Phase), "dying_speech", &player.ID, nil, map[string]any{
		"thinking":   "",
		"message":    message,
		"phase_step": game.PhaseStep,
	}, true)
	if err != nil {
		return err
	}
	_ = event.Dispatch(ctx, events.PlayerActed{GameID: game.ID, Event: eventModel.ToData()})

	return nil
}

func submitHumanHunterShot(ctx context.Context, engine *Engine, game *models.Game, player *models.Player, action HumanAction) error {
	if player.IsAlive {
		return actionError("Only an eliminated Hunter can shoot.")
	}
	if player.Role == nil || *player.Role != models.RoleHunter {
		return actionError("Only the Hunter can shoot.")
	}
	if game.Phase == models.PhaseDawn {
		dawnEvents, err := phaseEvents(ctx, game, "death", "bodyguard_save", "no_death")
		if err != nil {
			return err
		}
		if game.PhaseStep-len(dawnEvents) != dawnElimination {
			return actionError("You cannot shoot right now.")
		}
		resolution, err := engine.GetOrCreateDawnResolution(ctx, game)
		if err != nil {
			return err
		}
		if killedID, _ := resolution["killed_player_id"].(string); killedID != player.ID {
			return actionError("You cannot shoot right now.")
		}
	} else if game.Phase == models.PhaseDayVoting {
		alive, err := alivePlayers(ctx, game.ID)
		if err != nil {
			return err
		}
		boundaryID, err := latestVotingBoundaryID(ctx, game)
		if err != nil {
			return err
		}
		nominationResult, err := latestVotingEvent(ctx, game, "nomination_result", boundaryID)
		if err != nil || nominationResult == nil {
			return actionError("You cannot shoot right now.")
		}
		stage, err := engine.resolveVotingStage(ctx, game, alive, nominationResult, boundaryID)
		if err != nil {
			return err
		}
		if stage != DayVotingEliminationFollowUp {
			return actionError("You cannot shoot right now.")
		}
	} else {
		return actionError("You cannot shoot right now.")
	}
	acted, err := hasEventForActor(ctx, game, player.ID, "hunter_shot")
	if err != nil {
		return err
	}
	if acted {
		return actionError("You have already taken your shot.")
	}
	if action.TargetID == "" {
		return actionError("Choose a player to shoot.")
	}
	target, err := findAliveTarget(ctx, game, action.TargetID, player.ID)
	if err != nil {
		return err
	}

	target.IsAlive = false
	if err := model.Save(ctx, target); err != nil {
		return err
	}
	roleValue := roleName(target)
	message := fmt.Sprintf("%s was the Hunter and shoots %s with their dying breath! %s was a %s.", player.Name, target.Name, target.Name, roleValue)
	eventModel, err := createEvent(ctx, game, string(game.Phase), "hunter_shot", &player.ID, &target.ID, map[string]any{
		"thinking":         "",
		"public_reasoning": strings.TrimSpace(action.Message),
		"message":          message,
		"role_revealed":    roleValue,
		"phase_step":       game.PhaseStep,
	}, true)
	if err != nil {
		return err
	}
	_ = event.Dispatch(ctx, events.PlayerEliminated{
		GameID:   game.ID,
		Event:    eventModel.ToData(),
		PlayerID: target.ID,
		Role:     roleValue,
	})

	return nil
}

func findAliveTarget(ctx context.Context, game *models.Game, targetID, excludeID string) (*models.Player, error) {
	target, err := findPlayer(ctx, targetID)
	if err != nil {
		if isNotFound(err) {
			return nil, actionError("Choose a valid player.")
		}
		return nil, err
	}
	if target.GameID != game.ID || !target.IsAlive {
		return nil, actionError("Choose a living player in this game.")
	}
	if excludeID != "" && target.ID == excludeID {
		return nil, actionError("You cannot target yourself.")
	}

	return target, nil
}

func ClaimFirstHumanSeat(ctx context.Context, gameID string, user *models.User) error {
	seat, err := model.Query[models.Player]().
		WhereEq("game_id", gameID).
		WhereEq("controller", string(models.PlayerControllerHuman)).
		WhereNull("user_id").
		OrderBy("order").
		First(ctx)
	if err != nil {
		if isNotFound(err) {
			return nil
		}
		return err
	}

	name := strings.TrimSpace(user.Name)
	if name == "" {
		name = "Player"
	}
	if runes := []rune(name); len(runes) > 30 {
		name = string(runes[:30])
	}
	seat.UserID = &user.ID
	seat.Name = name
	now := date.Now(ctx).UTC()
	seat.ReadyAt = &now

	return model.Save(ctx, &seat)
}

func SubmitHumanActionTimeout(ctx context.Context, game *models.Game, player *models.Player, action string) error {
	switch action {
	case "discussion":
		return SubmitHumanAction(ctx, game, player, HumanAction{Type: "discussion", Pass: true})
	case "nomination":
		return SubmitHumanAction(ctx, game, player, HumanAction{Type: "nomination", Skip: true})
	case "second":
		return SubmitHumanAction(ctx, game, player, HumanAction{Type: "second", Skip: true})
	case "defense":
		return SubmitHumanAction(ctx, game, player, HumanAction{Type: "defense", Message: "I have nothing further to add."})
	case "vote":
		return SubmitHumanAction(ctx, game, player, HumanAction{Type: "vote", Vote: "no"})
	case "night_action":
		return submitTimeoutTargetAction(ctx, game, player, "night_action")
	case "hunter_shot":
		return submitTimeoutTargetAction(ctx, game, player, "hunter_shot")
	case "dying_speech":
		return SubmitHumanAction(ctx, game, player, HumanAction{Type: "dying_speech", Message: "No last words."})
	}

	return nil
}

func submitTimeoutTargetAction(ctx context.Context, game *models.Game, player *models.Player, actionType string) error {
	alive, err := alivePlayers(ctx, game.ID)
	if err != nil {
		return err
	}
	ordered := make([]models.Player, 0, len(alive))
	for _, target := range alive {
		if target.ID != player.ID {
			ordered = append(ordered, target)
		}
	}
	if *player.Role == models.RoleBodyguard {
		ordered = append(ordered, *player)
	}
	for _, target := range ordered {
		err := SubmitHumanAction(ctx, game, player, HumanAction{
			Type:     actionType,
			TargetID: target.ID,
		})
		if err == nil {
			return nil
		}
		var actionErr *ActionError
		if !errors.As(err, &actionErr) {
			return err
		}
	}

	return nil
}
