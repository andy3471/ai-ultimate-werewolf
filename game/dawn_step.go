package game

import (
	"context"
	"log/slog"

	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

const (
	dawnNarrationStep  = 0
	dawnDyingSpeech    = 1
	dawnElimination    = 2
	dawnHunterShotStep = 3
)

func (e *Engine) runDawnStep(ctx context.Context, game *models.Game) (bool, error) {
	resolution, err := e.GetOrCreateDawnResolution(ctx, game)
	if err != nil {
		return false, err
	}

	dawnEvents, err := phaseEvents(ctx, game, "death", "bodyguard_save", "no_death")
	if err != nil {
		return false, err
	}
	if game.PhaseStep < len(dawnEvents) {
		e.broadcastDawnEvent(ctx, game, dawnEvents[game.PhaseStep])
		e.AddDelaySeconds(2)
		return false, nil
	}

	followUpStep := game.PhaseStep - len(dawnEvents)
	switch followUpStep {
	case dawnNarrationStep:
		return false, e.GenerateAndBroadcastNarration(ctx, game)
	case dawnDyingSpeech, dawnElimination, dawnHunterShotStep:
		killedID, _ := resolution["killed_player_id"].(string)
		killed := findPlayerOrNil(ctx, killedID)
		if killed != nil {
			return e.runDawnEliminationFollowUp(ctx, game, followUpStep, killed)
		}
	}

	resolved, err := e.CheckWinCondition(ctx, game, nil)
	if err != nil || resolved {
		return resolved, err
	}

	return true, e.TransitionToPhase(ctx, game, models.PhaseDayDiscussion, true)
}

func (e *Engine) broadcastDawnEvent(ctx context.Context, game *models.Game, eventModel models.GameEvent) {
	if eventModel.Type == "death" {
		targetID := ""
		if eventModel.TargetPlayerID != nil {
			targetID = *eventModel.TargetPlayerID
		}
		err := event.Dispatch(ctx, events.PlayerEliminated{
			GameID:   game.ID,
			Event:    eventModel.ToData(),
			PlayerID: targetID,
			Role:     stringData(eventModel.Values(), "role_revealed"),
		})
		if err != nil {
			slog.WarnContext(ctx, "broadcast player eliminated failed", "error", err)
		}
		return
	}

	err := event.Dispatch(ctx, events.PlayerActed{GameID: game.ID, Event: eventModel.ToData()})
	if err != nil {
		slog.WarnContext(ctx, "broadcast player acted failed", "error", err)
	}
}

func (e *Engine) runDawnEliminationFollowUp(ctx context.Context, game *models.Game, step int, killed *models.Player) (bool, error) {
	switch step {
	case dawnDyingSpeech:
		return false, e.GiveDyingSpeech(ctx, game, killed)
	case dawnElimination:
		return false, e.ProcessEliminationFollowUp(ctx, game, killed)
	default:
		_, err := e.Elimination.GiveHunterShotDyingSpeech(ctx, game, e)
		return false, err
	}
}

func (e *Engine) GetOrCreateDawnResolution(ctx context.Context, game *models.Game) (map[string]any, error) {
	resolutionEvent, err := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", string(game.Phase)).
		WhereEq("type", "dawn_resolution").
		OrderByDesc("id").
		First(ctx)
	if err == nil {
		return resolutionEvent.Values(), nil
	}
	if !isNotFound(err) {
		return nil, err
	}

	result, err := e.Night.Resolve(ctx, game)
	if err != nil {
		return nil, err
	}
	var killedID any
	if result.Killed != nil {
		killedID = result.Killed.ID
	}
	resolution := map[string]any{"killed_player_id": killedID}
	created, err := createEvent(ctx, game, string(game.Phase), "dawn_resolution", nil, nil, resolution, false)
	if err != nil {
		return nil, err
	}

	return created.Values(), nil
}
