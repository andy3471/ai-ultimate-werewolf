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

type EliminationService struct {
	context   *GameContext
	narration *NarrationAudioService
	roles     *RoleRegistry
}

func NewEliminationService(gameContext *GameContext, narration *NarrationAudioService, roles *RoleRegistry) *EliminationService {
	return &EliminationService{context: gameContext, narration: narration, roles: roles}
}

func (s *EliminationService) GiveDyingSpeech(ctx context.Context, game *models.Game, player *models.Player, engine *Engine) error {
	if player.Role == nil {
		return nil
	}
	if player.IsHuman() {
		acted, err := hasEventForActor(ctx, game, player.ID, "dying_speech")
		if err != nil {
			return err
		}
		if !acted {
			engine.WaitFor(player.ID, "dying_speech")
		}
		return nil
	}
	role, err := s.roles.Get(*player.Role)
	if err != nil {
		return err
	}

	contextText, err := s.context.BuildForPlayer(ctx, game, player)
	if err != nil {
		return err
	}
	contextText += "\n\n## YOUR FINAL WORDS\nYou have been eliminated from the game. Your role was " + string(*player.Role) + ". You may now give your dying speech — your last chance to influence the game."

	result, err := agents.Discussion(ctx, player.Provider, player.ModelName, role.BaseInstructions(), player.Personality, contextText, "You have been eliminated. Give your dying speech — your last words to the village.")
	if err != nil {
		slog.WarnContext(ctx, "failed to get dying speech", "player_id", player.ID, "error", err)
		return nil
	}

	message := sanitizePlayerNumberReferences(ctx, game, result.Message)
	eventModel, err := createEvent(ctx, game, string(game.Phase), "dying_speech", &player.ID, nil, map[string]any{
		"thinking": result.Thinking,
		"message":  message,
	}, true)
	if err != nil {
		return err
	}

	if err := s.narration.GenerateAndAttachAudio(ctx, eventModel, player, message); err != nil {
		slog.WarnContext(ctx, "failed to attach dying speech audio", "error", err)
	}
	if err := event.Dispatch(ctx, events.PlayerActed{GameID: game.ID, Event: eventModel.ToData()}); err != nil {
		slog.WarnContext(ctx, "broadcast dying speech failed", "error", err)
	}
	engine.AddDelaySeconds(s.narration.ConsumeWaitDelaySeconds(ctx))

	return nil
}

func (s *EliminationService) ProcessEliminationFollowUp(ctx context.Context, game *models.Game, deadPlayer *models.Player, engine *Engine) error {
	if deadPlayer.Role == nil {
		return nil
	}
	role, err := s.roles.Get(*deadPlayer.Role)
	if err != nil {
		return err
	}

	return role.OnElimination(ctx, game, deadPlayer, engine)
}

func (s *EliminationService) GiveHunterShotDyingSpeech(ctx context.Context, game *models.Game, engine *Engine) (bool, error) {
	done, err := hasEvent(ctx, game.ID, game.Round, string(game.Phase), "hunter_shot_followup_done")
	if err != nil {
		return false, err
	}
	if done {
		return false, nil
	}

	shotEvent, err := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", string(game.Phase)).
		WhereEq("type", "hunter_shot").
		OrderByDesc("id").
		First(ctx)
	if err == nil && shotEvent.TargetPlayerID != nil {
		if shotPlayer, err := findPlayer(ctx, *shotEvent.TargetPlayerID); err == nil {
			if err := s.GiveDyingSpeech(ctx, game, shotPlayer, engine); err != nil {
				return false, err
			}
		}
	}

	_, err = createEvent(ctx, game, string(game.Phase), "hunter_shot_followup_done", nil, nil, nil, false)
	if err != nil {
		return false, err
	}

	return true, nil
}
