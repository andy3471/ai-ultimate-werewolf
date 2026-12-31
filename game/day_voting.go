package game

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

type DayVotingStage string

const (
	DayVotingCollectingNominations    DayVotingStage = "collecting_nominations"
	DayVotingBuildingNominationResult DayVotingStage = "building_nomination_result"
	DayVotingNominationsExhausted     DayVotingStage = "nominations_exhausted"
	DayVotingAwaitingSecondWindow     DayVotingStage = "awaiting_second_window"
	DayVotingCollectingSeconds        DayVotingStage = "collecting_seconds"
	DayVotingSecondsExhausted         DayVotingStage = "seconds_exhausted"
	DayVotingDefense                  DayVotingStage = "defense"
	DayVotingTrialVote                DayVotingStage = "trial_vote"
	DayVotingTrialOutcome             DayVotingStage = "trial_outcome"
	DayVotingDyingSpeech              DayVotingStage = "dying_speech"
	DayVotingEliminationFollowUp      DayVotingStage = "elimination_follow_up"
	DayVotingHunterShotDyingSpeech    DayVotingStage = "hunter_shot_dying_speech"
	DayVotingComplete                 DayVotingStage = "complete"
)

type DayVotingWindows struct {
	PlayerCount          int
	NominationResultStep int
}

func BeforeNominationResultWindows(playerCount int) DayVotingWindows {
	return DayVotingWindows{PlayerCount: playerCount, NominationResultStep: playerCount}
}

func AfterNominationResultWindows(playerCount, nominationResultStep int) DayVotingWindows {
	return DayVotingWindows{PlayerCount: playerCount, NominationResultStep: nominationResultStep}
}

func (w DayVotingWindows) NominationCutoff() int  { return w.PlayerCount }
func (w DayVotingWindows) SecondWindowStart() int { return w.NominationResultStep + 1 }
func (w DayVotingWindows) SecondWindowEnd() int   { return w.SecondWindowStart() + w.PlayerCount }
func (w DayVotingWindows) IsCollectingNominations(phaseStep int) bool {
	return phaseStep < w.NominationCutoff()
}
func (w DayVotingWindows) IsCollectingSeconds(phaseStep int) bool {
	return phaseStep >= w.SecondWindowStart() && phaseStep < w.SecondWindowEnd()
}
func (w DayVotingWindows) IsPastSecondWindow(phaseStep int) bool {
	return phaseStep >= w.SecondWindowEnd()
}
func (w DayVotingWindows) SeconderIndex(phaseStep int) int { return phaseStep - w.SecondWindowStart() }

func (e *Engine) runDayVotingStep(ctx context.Context, game *models.Game) (bool, error) {
	alive, err := alivePlayers(ctx, game.ID)
	if err != nil {
		return false, err
	}
	if len(alive) <= 1 {
		return true, e.TransitionToPhase(ctx, game, models.PhaseDusk, true)
	}

	boundaryID, err := latestVotingBoundaryID(ctx, game)
	if err != nil {
		return false, err
	}
	nominationResult, err := latestVotingEvent(ctx, game, "nomination_result", boundaryID)
	if err != nil {
		return false, err
	}
	stage, err := e.resolveVotingStage(ctx, game, alive, nominationResult, boundaryID)
	if err != nil {
		return false, err
	}

	switch stage {
	case DayVotingBuildingNominationResult:
		return e.buildNominationResult(ctx, game, alive)
	case DayVotingCollectingNominations:
		return e.collectNomination(ctx, game, alive)
	case DayVotingNominationsExhausted:
		return true, e.TransitionToPhase(ctx, game, models.PhaseDusk, true)
	case DayVotingAwaitingSecondWindow:
		return false, nil
	case DayVotingCollectingSeconds:
		return e.collectSecond(ctx, game, alive, nominationResult)
	case DayVotingSecondsExhausted:
		return true, e.TransitionToPhase(ctx, game, models.PhaseDusk, true)
	case DayVotingDefense:
		return e.runDefense(ctx, game, alive, nominationResult)
	case DayVotingTrialVote:
		return e.collectTrialVote(ctx, game, alive, nominationResult)
	case DayVotingTrialOutcome:
		return e.recordTrialOutcome(ctx, game, nominationResult)
	case DayVotingDyingSpeech:
		return e.runDyingSpeech(ctx, game)
	case DayVotingEliminationFollowUp:
		return e.runEliminationFollowUp(ctx, game)
	case DayVotingHunterShotDyingSpeech:
		_, err := e.Elimination.GiveHunterShotDyingSpeech(ctx, game, e)
		return false, err
	case DayVotingComplete:
		return e.finishVoting(ctx, game, alive, nominationResult)
	default:
		return true, nil
	}
}

func (e *Engine) resolveVotingStage(ctx context.Context, game *models.Game, alive []models.Player, nominationResult *models.GameEvent, boundaryID string) (DayVotingStage, error) {
	playerCount := len(alive)
	if nominationResult == nil {
		nomination, err := latestVotingEvent(ctx, game, "nomination", boundaryID)
		if err != nil {
			return "", err
		}
		if nomination != nil {
			if intData(nomination.Values(), "phase_step") != game.PhaseStep {
				return DayVotingBuildingNominationResult, nil
			}
			windows := BeforeNominationResultWindows(playerCount)
			if windows.IsCollectingNominations(game.PhaseStep) {
				return DayVotingCollectingNominations, nil
			}
			return DayVotingNominationsExhausted, nil
		}
		windows := BeforeNominationResultWindows(playerCount)
		if windows.IsCollectingNominations(game.PhaseStep) {
			return DayVotingCollectingNominations, nil
		}
		return DayVotingNominationsExhausted, nil
	}

	if nominationResult.TargetPlayerID == nil || findPlayerOrNil(ctx, *nominationResult.TargetPlayerID) == nil {
		return DayVotingComplete, nil
	}

	secondEvent, err := latestVotingEvent(ctx, game, "nomination_second", boundaryID)
	if err != nil {
		return "", err
	}
	nominationResultStep := intData(nominationResult.Values(), "nomination_result_step")
	if nominationResultStep == 0 {
		nominationResultStep = playerCount
	}
	windows := AfterNominationResultWindows(playerCount, nominationResultStep)
	if secondEvent == nil {
		if windows.IsCollectingSeconds(game.PhaseStep) {
			return DayVotingCollectingSeconds, nil
		}
		if windows.IsPastSecondWindow(game.PhaseStep) {
			return DayVotingSecondsExhausted, nil
		}
		return DayVotingAwaitingSecondWindow, nil
	}

	defenseCount, err := countPhaseEventType(ctx, game, "defense_speech", nil, boundaryID)
	if err != nil {
		return "", err
	}
	if defenseCount < 2 {
		return DayVotingDefense, nil
	}

	votesCast, err := countPhaseEventType(ctx, game, "vote", nil, boundaryID)
	if err != nil {
		return "", err
	}
	if votesCast < len(alive) {
		return DayVotingTrialVote, nil
	}

	trialOutcome, err := latestVotingEvent(ctx, game, "vote_outcome", boundaryID)
	if err != nil {
		return "", err
	}
	if trialOutcome == nil {
		return DayVotingTrialOutcome, nil
	}

	eliminated := findPlayerOrNil(ctx, pointerValue(parseEliminatedID(trialOutcome.Values())))
	if eliminated == nil {
		return DayVotingComplete, nil
	}

	hasDyingSpeech, err := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", string(game.Phase)).
		WhereEq("type", "dying_speech").
		WhereEq("actor_player_id", eliminated.ID).
		Exists(ctx)
	if err != nil {
		return "", err
	}
	if !hasDyingSpeech {
		return DayVotingDyingSpeech, nil
	}

	if eliminated.Role != nil {
		role, err := e.Roles.Get(*eliminated.Role)
		if err != nil {
			return "", err
		}
		pending, err := role.PendingEliminationFollowUp(ctx, game, eliminated)
		if err != nil {
			return "", err
		}
		if pending {
			return DayVotingEliminationFollowUp, nil
		}
	}

	pendingHunter, err := e.hasPendingHunterShotDyingSpeech(ctx, game)
	if err != nil {
		return "", err
	}
	if pendingHunter {
		return DayVotingHunterShotDyingSpeech, nil
	}

	return DayVotingComplete, nil
}

func (e *Engine) hasPendingHunterShotDyingSpeech(ctx context.Context, game *models.Game) (bool, error) {
	done, err := hasEvent(ctx, game.ID, game.Round, string(game.Phase), "hunter_shot_followup_done")
	if err != nil {
		return false, err
	}
	if done {
		return false, nil
	}

	return hasEvent(ctx, game.ID, game.Round, string(game.Phase), "hunter_shot")
}

func (e *Engine) buildNominationResult(ctx context.Context, game *models.Game, alive []models.Player) (bool, error) {
	result, err := e.Nominations.CreateNominationResult(ctx, game, alive)
	if err != nil {
		return false, err
	}
	if result == nil {
		return true, e.TransitionToPhase(ctx, game, models.PhaseDusk, true)
	}

	return false, nil
}

func (e *Engine) collectNomination(ctx context.Context, game *models.Game, alive []models.Player) (bool, error) {
	if game.PhaseStep < len(alive) {
		player := alive[game.PhaseStep]
		if err := e.Nominations.CreateNomination(ctx, game, &player, e); err != nil {
			return false, err
		}
	}

	return false, nil
}

func (e *Engine) collectSecond(ctx context.Context, game *models.Game, alive []models.Player, nominationResult *models.GameEvent) (bool, error) {
	accused, err := e.accusedFromNomination(ctx, game, nominationResult)
	if err != nil {
		return false, err
	}
	if accused == nil {
		return true, e.TransitionToPhase(ctx, game, models.PhaseDusk, true)
	}

	step := intData(nominationResult.Values(), "nomination_result_step")
	if step == 0 {
		step = len(alive)
	}
	windows := AfterNominationResultWindows(len(alive), step)
	nominatorID := stringData(nominationResult.Values(), "nominator_id")
	index := windows.SeconderIndex(game.PhaseStep)
	if index >= 0 && index < len(alive) {
		seconder := alive[index]
		if _, err := e.Nominations.CreateNominationSecond(ctx, game, &seconder, accused, nominatorID, e); err != nil {
			return false, err
		}
	}

	return false, nil
}

func (e *Engine) runDefense(ctx context.Context, game *models.Game, alive []models.Player, nominationResult *models.GameEvent) (bool, error) {
	accused, err := e.accusedFromNomination(ctx, game, nominationResult)
	if err != nil {
		return false, err
	}
	if accused == nil {
		return true, e.TransitionToPhase(ctx, game, models.PhaseDusk, true)
	}

	boundaryID, err := latestVotingBoundaryID(ctx, game)
	if err != nil {
		return false, err
	}
	defenseCount, err := countPhaseEventType(ctx, game, "defense_speech", nil, boundaryID)
	if err != nil {
		return false, err
	}
	if defenseCount == 0 {
		if err := e.Trial.CreateDefenseSpeech(ctx, game, accused, e); err != nil {
			return false, err
		}
		return false, nil
	}

	for i := range alive {
		if alive[i].ID == accused.ID {
			continue
		}
		responder := alive[i]
		if err := e.Trial.CreateDefenseDiscussionMessage(ctx, game, &responder, "Give a brief response to the defense before the vote starts.", e); err != nil {
			return false, err
		}
		break
	}

	return false, nil
}

func (e *Engine) collectTrialVote(ctx context.Context, game *models.Game, alive []models.Player, nominationResult *models.GameEvent) (bool, error) {
	accused, err := e.accusedFromNomination(ctx, game, nominationResult)
	if err != nil {
		return false, err
	}
	if accused == nil {
		return true, e.TransitionToPhase(ctx, game, models.PhaseDusk, true)
	}

	boundaryID, err := latestVotingBoundaryID(ctx, game)
	if err != nil {
		return false, err
	}
	voteQuery := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", string(game.Phase)).
		WhereEq("type", "vote")
	if boundaryID != "" {
		voteQuery = voteQuery.WhereGt("id", boundaryID)
	}
	voteActorIDs, err := voteQuery.Pluck[*string](ctx, "actor_player_id")
	if err != nil {
		return false, err
	}
	voted := map[string]bool{}
	for _, id := range voteActorIDs {
		if id != nil {
			voted[*id] = true
		}
	}

	for i := range alive {
		if voted[alive[i].ID] {
			continue
		}
		voter := alive[i]
		if err := e.Trial.CreateTrialVote(ctx, game, &voter, accused, e); err != nil {
			return false, err
		}
		break
	}

	return false, nil
}

func (e *Engine) recordTrialOutcome(ctx context.Context, game *models.Game, nominationResult *models.GameEvent) (bool, error) {
	accused, err := e.accusedFromNomination(ctx, game, nominationResult)
	if err != nil {
		return false, err
	}
	if accused == nil {
		return true, e.TransitionToPhase(ctx, game, models.PhaseDusk, true)
	}

	if _, err := e.Trial.CreateTrialOutcome(ctx, game, accused, e); err != nil {
		return false, err
	}

	return false, nil
}

func (e *Engine) runDyingSpeech(ctx context.Context, game *models.Game) (bool, error) {
	eliminated, err := e.trialEliminatedPlayer(ctx, game)
	if err != nil {
		return false, err
	}
	if eliminated != nil {
		if err := e.Elimination.GiveDyingSpeech(ctx, game, eliminated, e); err != nil {
			return false, err
		}
	}

	return false, nil
}

func (e *Engine) runEliminationFollowUp(ctx context.Context, game *models.Game) (bool, error) {
	eliminated, err := e.trialEliminatedPlayer(ctx, game)
	if err != nil {
		return false, err
	}
	if eliminated != nil {
		if err := e.ProcessEliminationFollowUp(ctx, game, eliminated); err != nil {
			return false, err
		}
	}

	return false, nil
}

func (e *Engine) finishVoting(ctx context.Context, game *models.Game, alive []models.Player, nominationResult *models.GameEvent) (bool, error) {
	eliminated, err := e.trialEliminatedPlayer(ctx, game)
	if err != nil {
		return false, err
	}
	accused, err := e.accusedFromNomination(ctx, game, nominationResult)
	if err != nil {
		return false, err
	}

	if accused == nil && eliminated == nil {
		return true, e.TransitionToPhase(ctx, game, models.PhaseDusk, true)
	}

	resolved, err := e.CheckWinCondition(ctx, game, eliminated)
	if err != nil || resolved {
		return resolved, err
	}
	if eliminated != nil {
		return true, e.TransitionToPhase(ctx, game, models.PhaseDusk, true)
	}

	if err := e.Discussion.AddDiscussionExtension(ctx, game, len(alive)); err != nil {
		return false, err
	}
	var accusedID *string
	if accused != nil {
		accusedID = &accused.ID
	}
	if _, err := createEvent(ctx, game, string(game.Phase), "nomination_block", nil, accusedID, nil, true); err != nil {
		return false, err
	}

	return true, e.TransitionToPhase(ctx, game, models.PhaseDayDiscussion, false)
}

func (e *Engine) accusedFromNomination(ctx context.Context, game *models.Game, nominationResult *models.GameEvent) (*models.Player, error) {
	if nominationResult == nil || nominationResult.TargetPlayerID == nil {
		return nil, nil
	}

	player, err := findPlayer(ctx, *nominationResult.TargetPlayerID)
	if err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return player, nil
}

func (e *Engine) trialEliminatedPlayer(ctx context.Context, game *models.Game) (*models.Player, error) {
	boundaryID, err := latestVotingBoundaryID(ctx, game)
	if err != nil {
		return nil, err
	}
	trialOutcome, err := latestVotingEvent(ctx, game, "vote_outcome", boundaryID)
	if err != nil || trialOutcome == nil {
		return nil, err
	}

	return findPlayerOrNil(ctx, pointerValue(parseEliminatedID(trialOutcome.Values()))), nil
}

func latestVotingBoundaryID(ctx context.Context, game *models.Game) (string, error) {
	blockEvent, err := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", string(game.Phase)).
		WhereEq("type", "nomination_block").
		OrderByDesc("id").
		First(ctx)
	if err != nil {
		if isNotFound(err) {
			return "", nil
		}
		return "", err
	}

	return blockEvent.ID, nil
}

func latestVotingEvent(ctx context.Context, game *models.Game, eventType, boundaryID string) (*models.GameEvent, error) {
	query := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", string(game.Phase)).
		WhereEq("type", eventType)
	if boundaryID != "" {
		query = query.WhereGt("id", boundaryID)
	}
	event, err := query.OrderByDesc("id").First(ctx)
	if err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return &event, nil
}

func hasVotingEvent(ctx context.Context, game *models.Game, eventType, boundaryID string) (bool, error) {
	query := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", string(game.Phase)).
		WhereEq("type", eventType)
	if boundaryID != "" {
		query = query.WhereGt("id", boundaryID)
	}

	return query.Exists(ctx)
}

func pointerValue(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}
