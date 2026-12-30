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
func (w DayVotingWindows) IsPastNominationCutoff(phaseStep int) bool {
	return phaseStep >= w.NominationCutoff()
}
func (w DayVotingWindows) IsCollectingSeconds(phaseStep int) bool {
	return phaseStep >= w.SecondWindowStart() && phaseStep < w.SecondWindowEnd()
}
func (w DayVotingWindows) IsPastSecondWindow(phaseStep int) bool {
	return phaseStep >= w.SecondWindowEnd()
}
func (w DayVotingWindows) SeconderIndex(phaseStep int) int { return phaseStep - w.SecondWindowStart() }

func (e *Engine) resolveVotingStage(ctx context.Context, game *models.Game, alive []models.Player, nominationResult *models.GameEvent) (DayVotingStage, error) {
	playerCount := len(alive)
	if nominationResult == nil {
		hasNomination, err := hasEvent(ctx, game.ID, game.Round, string(game.Phase), "nomination")
		if err != nil {
			return "", err
		}
		if hasNomination {
			return DayVotingBuildingNominationResult, nil
		}
		windows := BeforeNominationResultWindows(playerCount)
		if windows.IsCollectingNominations(game.PhaseStep) {
			return DayVotingCollectingNominations, nil
		}
		return DayVotingNominationsExhausted, nil
	}

	if nominationResult.TargetPlayerID == nil {
		return DayVotingComplete, nil
	}
	if _, err := findPlayer(ctx, *nominationResult.TargetPlayerID); err != nil {
		return DayVotingComplete, nil
	}

	secondEvent, err := latestPhaseEvent(ctx, game, "nomination_second")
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

	defenseCount, err := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", string(game.Phase)).
		WhereEq("type", "defense_speech").
		Count(ctx)
	if err != nil {
		return "", err
	}
	if defenseCount < 2 {
		return DayVotingDefense, nil
	}

	votesCast, err := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", string(game.Phase)).
		WhereEq("type", "vote").
		Count(ctx)
	if err != nil {
		return "", err
	}
	if votesCast < len(alive) {
		return DayVotingTrialVote, nil
	}

	trialOutcome, err := latestPhaseEvent(ctx, game, "vote_outcome")
	if err != nil {
		return "", err
	}
	if trialOutcome == nil {
		return DayVotingTrialOutcome, nil
	}

	eliminatedID := parseEliminatedID(trialOutcome.Values())
	if eliminatedID != nil {
		eliminatedPlayer, err := findPlayer(ctx, *eliminatedID)
		if err != nil {
			eliminatedPlayer = nil
		}
		if eliminatedPlayer != nil {
			hasDyingSpeech, err := model.Query[models.GameEvent]().
				WhereEq("game_id", game.ID).
				WhereEq("round", game.Round).
				WhereEq("phase", string(game.Phase)).
				WhereEq("type", "dying_speech").
				WhereEq("actor_player_id", eliminatedPlayer.ID).
				Exists(ctx)
			if err != nil {
				return "", err
			}
			if !hasDyingSpeech {
				return DayVotingDyingSpeech, nil
			}

			if eliminatedPlayer.Role != nil {
				role, err := e.Roles.Get(*eliminatedPlayer.Role)
				if err != nil {
					return "", err
				}
				pending, err := role.PendingEliminationFollowUp(ctx, game, eliminatedPlayer)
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
		}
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

func (e *Engine) buildNominationResult(ctx context.Context, game *models.Game, alive []models.Player, engine *Engine) (bool, error) {
	result, err := e.Day.CreateNominationResult(ctx, game, alive)
	if err != nil {
		return false, err
	}
	if result == nil {
		return true, e.TransitionToPhase(ctx, game, models.PhaseDayDiscussion, true)
	}

	return false, nil
}

func (e *Engine) collectNomination(ctx context.Context, game *models.Game, alive []models.Player, engine *Engine) (bool, error) {
	if game.PhaseStep < len(alive) {
		player := alive[game.PhaseStep]
		if err := e.Day.CreateNomination(ctx, game, &player, engine); err != nil {
			return false, err
		}
	}

	return false, nil
}

func (e *Engine) collectSecond(ctx context.Context, game *models.Game, alive []models.Player, nominationResult *models.GameEvent, engine *Engine) (bool, error) {
	if nominationResult == nil || nominationResult.TargetPlayerID == nil {
		return true, e.TransitionToPhase(ctx, game, models.PhaseDusk, true)
	}
	accused, err := findPlayer(ctx, *nominationResult.TargetPlayerID)
	if err != nil {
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
		if _, err := e.Day.CreateNominationSecond(ctx, game, &seconder, accused, nominatorID, engine); err != nil {
			return false, err
		}
	}

	return false, nil
}

func (e *Engine) runDefense(ctx context.Context, game *models.Game, alive []models.Player, nominationResult *models.GameEvent, engine *Engine) (bool, error) {
	if nominationResult == nil || nominationResult.TargetPlayerID == nil {
		return true, e.TransitionToPhase(ctx, game, models.PhaseDusk, true)
	}
	accused, err := findPlayer(ctx, *nominationResult.TargetPlayerID)
	if err != nil {
		return true, e.TransitionToPhase(ctx, game, models.PhaseDusk, true)
	}

	defenseCount, err := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", string(game.Phase)).
		WhereEq("type", "defense_speech").
		Count(ctx)
	if err != nil {
		return false, err
	}
	if defenseCount == 0 {
		if err := e.Day.CreateDefenseSpeech(ctx, game, accused, engine); err != nil {
			return false, err
		}
		return false, nil
	}

	for i := range alive {
		if alive[i].ID != accused.ID {
			secondary := alive[i]
			if err := e.Day.CreateDefenseDiscussionMessage(ctx, game, &secondary, "Give a brief response to the defense before the vote starts.", engine); err != nil {
				return false, err
			}
			break
		}
	}

	return false, nil
}

func (e *Engine) collectTrialVote(ctx context.Context, game *models.Game, alive []models.Player, nominationResult *models.GameEvent, engine *Engine) (bool, error) {
	if nominationResult == nil || nominationResult.TargetPlayerID == nil {
		return true, e.TransitionToPhase(ctx, game, models.PhaseDusk, true)
	}
	accused, err := findPlayer(ctx, *nominationResult.TargetPlayerID)
	if err != nil {
		return true, e.TransitionToPhase(ctx, game, models.PhaseDusk, true)
	}

	voteActorIDs, err := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", string(game.Phase)).
		WhereEq("type", "vote").
		Pluck[*string](ctx, "actor_player_id")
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
		if !voted[alive[i].ID] {
			voter := alive[i]
			if err := e.Day.CreateTrialVote(ctx, game, &voter, accused, engine); err != nil {
				return false, err
			}
			break
		}
	}

	return false, nil
}

func (e *Engine) recordTrialOutcome(ctx context.Context, game *models.Game, nominationResult *models.GameEvent, engine *Engine) (bool, error) {
	if nominationResult == nil || nominationResult.TargetPlayerID == nil {
		return true, e.TransitionToPhase(ctx, game, models.PhaseDusk, true)
	}
	accused, err := findPlayer(ctx, *nominationResult.TargetPlayerID)
	if err != nil {
		return true, e.TransitionToPhase(ctx, game, models.PhaseDusk, true)
	}

	if _, err := e.Day.CreateTrialOutcome(ctx, game, accused, engine); err != nil {
		return false, err
	}

	return false, nil
}

func (e *Engine) runDyingSpeech(ctx context.Context, game *models.Game, engine *Engine) (bool, error) {
	trialOutcome, err := latestPhaseEvent(ctx, game, "vote_outcome")
	if err != nil || trialOutcome == nil {
		return false, err
	}
	eliminatedID := parseEliminatedID(trialOutcome.Values())
	if eliminatedID != nil {
		if player, err := findPlayer(ctx, *eliminatedID); err == nil {
			if err := e.Elimination.GiveDyingSpeech(ctx, game, player, engine); err != nil {
				return false, err
			}
		}
	}

	return false, nil
}

func (e *Engine) runEliminationFollowUp(ctx context.Context, game *models.Game, engine *Engine) (bool, error) {
	trialOutcome, err := latestPhaseEvent(ctx, game, "vote_outcome")
	if err != nil || trialOutcome == nil {
		return false, err
	}
	eliminatedID := parseEliminatedID(trialOutcome.Values())
	if eliminatedID != nil {
		if player, err := findPlayer(ctx, *eliminatedID); err == nil {
			if err := e.Elimination.ProcessEliminationFollowUp(ctx, game, player, engine); err != nil {
				return false, err
			}
		}
	}

	return false, nil
}

func (e *Engine) finishVoting(ctx context.Context, game *models.Game, alive []models.Player, nominationResult *models.GameEvent, engine *Engine) (bool, error) {
	trialOutcome, err := latestPhaseEvent(ctx, game, "vote_outcome")
	if err != nil {
		return false, err
	}
	var eliminatedPlayer *models.Player
	if trialOutcome != nil {
		if eliminatedID := parseEliminatedID(trialOutcome.Values()); eliminatedID != nil {
			if player, err := findPlayer(ctx, *eliminatedID); err == nil {
				eliminatedPlayer = player
			}
		}
	}
	var accused *models.Player
	if nominationResult != nil && nominationResult.TargetPlayerID != nil {
		if player, err := findPlayer(ctx, *nominationResult.TargetPlayerID); err == nil {
			accused = player
		}
	}

	if accused == nil && eliminatedPlayer == nil {
		return true, e.TransitionToPhase(ctx, game, models.PhaseDusk, true)
	}

	if eliminatedPlayer != nil {
		resolved, err := e.CheckWinCondition(ctx, game, eliminatedPlayer)
		if err != nil || resolved {
			return resolved, err
		}
	} else {
		resolved, err := e.CheckWinCondition(ctx, game, nil)
		if err != nil || resolved {
			return resolved, err
		}
	}

	if eliminatedPlayer != nil {
		return true, e.TransitionToPhase(ctx, game, models.PhaseDusk, true)
	}

	if err := e.Day.AddDiscussionExtension(ctx, game, len(alive)); err != nil {
		return false, err
	}
	var accusedID *string
	if accused != nil {
		accusedID = &accused.ID
	}
	_, err = createEvent(ctx, game, string(game.Phase), "nomination_block", nil, accusedID, nil, false)
	if err != nil {
		return false, err
	}

	return true, e.TransitionToPhase(ctx, game, models.PhaseDayDiscussion, true)
}
