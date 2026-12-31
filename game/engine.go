package game

import (
	"context"
	"fmt"
	"log/slog"

	"go.laravel.com/model"

	"app/models"
)

const (
	phaseDelaySeconds = 2
	maxRounds         = 20
)

type Engine struct {
	Roles               *RoleRegistry
	Context             *GameContext
	Voice               *VoiceService
	Narration           *NarrationAudioService
	Night               *NightResolver
	Win                 *WinConditionResolver
	Elimination         *EliminationService
	Discussion          *DiscussionService
	Nominations         *NominationService
	Trial               *TrialService
	Setup               *GameSetupService
	PendingDelaySeconds int
	Waiting             bool
	WaitingPlayerID     string
	WaitingAction       string
}

func NewEngine() *Engine {
	roles := NewRoleRegistry()
	contextService := NewGameContext(roles)
	voice := NewVoiceService(roles)
	narration := NewNarrationAudioService(voice)
	return &Engine{
		Roles:       roles,
		Context:     contextService,
		Voice:       voice,
		Narration:   narration,
		Night:       NewNightResolver(roles),
		Win:         NewWinConditionResolver(roles),
		Elimination: NewEliminationService(contextService, narration, roles),
		Discussion:  NewDiscussionService(contextService),
		Nominations: NewNominationService(contextService),
		Trial:       NewTrialService(contextService),
		Setup:       NewGameSetupService(roles, voice),
	}
}

func (e *Engine) StartGame(ctx context.Context, game *models.Game) error {
	if err := e.Setup.Start(ctx, game); err != nil {
		return err
	}

	return e.broadcastPhaseChange(ctx, game, true)
}

func (e *Engine) RunStep(ctx context.Context, game *models.Game) (int, error) {
	e.PendingDelaySeconds = 0
	e.Waiting = false
	if err := refreshGame(ctx, game); err != nil {
		return 0, err
	}
	if game.Phase == models.PhaseGameOver || game.Status == models.StatusFinished || game.Round > maxRounds {
		return 0, nil
	}

	transitioned, err := e.runPhase(ctx, game)
	if err != nil {
		return 0, e.recordRunError(ctx, game, err)
	}
	if !transitioned && !e.Waiting {
		game.PhaseStep++
		if err := model.Save(ctx, game); err != nil {
			return 0, err
		}
	}
	if e.Waiting {
		return 0, nil
	}

	return max(phaseDelaySeconds, e.PendingDelaySeconds), nil
}

func (e *Engine) Wait() {
	e.Waiting = true
}

func (e *Engine) WaitFor(playerID, action string) {
	e.Waiting = true
	e.WaitingPlayerID = playerID
	e.WaitingAction = action
}

func (e *Engine) recordRunError(ctx context.Context, game *models.Game, cause error) error {
	slog.ErrorContext(ctx, "game engine error", "game_id", game.ID, "phase", game.Phase, "round", game.Round, "error", cause)
	_, createErr := createEvent(ctx, game, string(game.Phase), "error", nil, nil, map[string]any{"message": "An error occurred: " + cause.Error()}, true)
	if createErr != nil {
		return createErr
	}

	return fmt.Errorf("run phase %s round %d: %w", game.Phase, game.Round, cause)
}

func (e *Engine) MaxRounds() int { return maxRounds }

func (e *Engine) ExecuteRoleNightAction(ctx context.Context, game *models.Game, roleID models.GameRole, actor *models.Player) error {
	role, err := e.Roles.Get(roleID)
	if err != nil {
		return err
	}
	execution := &RoleExecutionContext{Ctx: ctx, Game: game, Engine: e, Actor: actor}

	return role.OnNightAction(ctx, execution)
}

type agentsDiscussionResult struct {
	Thinking          string
	Message           string
	AddressedPlayerID int
	WantsToSpeak      bool
}

func (e *Engine) RecordDiscussionEvent(ctx context.Context, game *models.Game, player *models.Player, message string, result agentsDiscussionResult, addressedID *string) (*models.GameEvent, error) {
	message = sanitizePlayerNumberReferences(ctx, game, message)
	result.Message = message
	var addressedValue any
	if addressedID != nil {
		addressedValue = *addressedID
	}
	eventModel, err := createEvent(ctx, game, string(game.Phase), "discussion", &player.ID, addressedID, map[string]any{
		"thinking":            result.Thinking,
		"message":             message,
		"addressed_player_id": addressedValue,
	}, true)
	if err != nil {
		return nil, err
	}

	if err := e.GenerateAndAttachAudio(ctx, game, eventModel, player, message); err != nil {
		slog.WarnContext(ctx, "audio generation failed", "event_id", eventModel.ID, "error", err)
	}

	return eventModel, nil
}

func (e *Engine) GenerateAndAttachAudio(ctx context.Context, game *models.Game, eventModel *models.GameEvent, player *models.Player, text string) error {
	return e.Narration.GenerateAndAttachAudio(ctx, eventModel, player, text)
}

func (e *Engine) WaitForAudio(ctx context.Context) {
	e.AddDelaySeconds(e.Narration.ConsumeWaitDelaySeconds(ctx))
}

func (e *Engine) resolvePlayerNumberToID(ctx context.Context, number int, game *models.Game) (*string, error) {
	if number <= 0 {
		return nil, nil
	}
	player, err := model.Query[models.Player]().
		WhereEq("game_id", game.ID).
		WhereEq("order", number-1).
		First(ctx)
	if err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return &player.ID, nil
}

func (e *Engine) ResolveAddressedPlayerID(ctx context.Context, number int, game *models.Game, selfID string) (*string, error) {
	id, err := e.resolvePlayerNumberToID(ctx, number, game)
	if err != nil {
		return nil, err
	}
	if id == nil || *id == selfID {
		return nil, nil
	}

	alive, err := model.Query[models.Player]().
		WhereEq("game_id", game.ID).
		WhereEq("id", *id).
		WhereEq("is_alive", true).
		Exists(ctx)
	if err != nil {
		return nil, err
	}
	if alive {
		return id, nil
	}

	return nil, nil
}

func (e *Engine) GiveDyingSpeech(ctx context.Context, game *models.Game, player *models.Player) error {
	return e.Elimination.GiveDyingSpeech(ctx, game, player, e)
}

func (e *Engine) CheckWinCondition(ctx context.Context, game *models.Game, eliminatedByVillage *models.Player) (bool, error) {
	resolved, err := e.Win.Resolve(ctx, game, eliminatedByVillage)
	if err != nil {
		return false, err
	}
	if resolved {
		if err := e.broadcastPhaseChange(ctx, game, true); err != nil {
			return true, err
		}
	}

	return resolved, nil
}

func (e *Engine) ResolveTargetID(ctx context.Context, game *models.Game, playerNumber int, excludePlayerID *string) (*string, error) {
	targetID, err := e.resolvePlayerNumberToID(ctx, playerNumber, game)
	if err != nil {
		return nil, err
	}
	if targetID != nil && e.isAlivePlayer(ctx, game.ID, *targetID, excludePlayerID) {
		return targetID, nil
	}

	fallback := model.Query[models.Player]().
		WhereEq("game_id", game.ID).
		WhereEq("is_alive", true)
	if excludePlayerID != nil {
		fallback = fallback.WhereNe("id", *excludePlayerID)
	}
	player, err := fallback.InRandomOrder().First(ctx)
	if err != nil {
		if isNotFound(err) {
			return nil, nil
		}
		return nil, err
	}

	return &player.ID, nil
}

func (e *Engine) isAlivePlayer(ctx context.Context, gameID, playerID string, excludePlayerID *string) bool {
	query := model.Query[models.Player]().
		WhereEq("game_id", gameID).
		WhereEq("id", playerID).
		WhereEq("is_alive", true)
	if excludePlayerID != nil {
		query = query.WhereNe("id", *excludePlayerID)
	}
	exists, err := query.Exists(ctx)

	return err == nil && exists
}

func (e *Engine) broadcastPhaseChange(ctx context.Context, game *models.Game, narrate bool) error {
	delay, err := e.Narration.BroadcastPhaseChange(ctx, game, narrate)
	if err != nil {
		return err
	}
	e.AddDelaySeconds(delay)

	return nil
}

func (e *Engine) GenerateAndBroadcastNarration(ctx context.Context, game *models.Game) error {
	delay, err := e.Narration.GenerateAndBroadcastNarration(ctx, game)
	if err != nil {
		return err
	}
	e.AddDelaySeconds(delay)

	return nil
}

func (e *Engine) TransitionToPhase(ctx context.Context, game *models.Game, phase models.GamePhase, narrate bool) error {
	game.Phase = phase
	game.PhaseStep = 0
	if err := model.Save(ctx, game); err != nil {
		return err
	}

	return e.broadcastPhaseChange(ctx, game, narrate)
}

func (e *Engine) ProcessEliminationFollowUp(ctx context.Context, game *models.Game, deadPlayer *models.Player) error {
	return e.Elimination.ProcessEliminationFollowUp(ctx, game, deadPlayer, e)
}

func (e *Engine) AddDelaySeconds(seconds int) {
	if seconds > 0 {
		e.PendingDelaySeconds += seconds
	}
}

func (e *Engine) runPhase(ctx context.Context, game *models.Game) (bool, error) {
	switch game.Phase {
	case models.PhaseNight:
		return e.runNightStep(ctx, game)
	case models.PhaseDawn:
		return e.runDawnStep(ctx, game)
	case models.PhaseDayDiscussion:
		return e.runDayDiscussionStep(ctx, game)
	case models.PhaseDayVoting:
		return e.runDayVotingStep(ctx, game)
	case models.PhaseDusk:
		return e.runDuskStep(ctx, game)
	default:
		return true, nil
	}
}

func (e *Engine) runDuskStep(ctx context.Context, game *models.Game) (bool, error) {
	if game.PhaseStep > 0 {
		return true, nil
	}
	resolved, err := e.CheckWinCondition(ctx, game, nil)
	if err != nil || resolved {
		return resolved, err
	}
	game.Round++
	if err := model.Save(ctx, game); err != nil {
		return false, err
	}
	return true, e.TransitionToPhase(ctx, game, models.PhaseNight, true)
}
