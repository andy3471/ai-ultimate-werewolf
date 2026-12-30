package game

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"strings"

	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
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
	Day                 *DayActionService
	Setup               *GameSetupService
	PendingDelaySeconds int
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
		Day:         NewDayActionService(contextService),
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
	if err := refreshGame(ctx, game); err != nil {
		return 0, err
	}
	if game.Phase == models.PhaseGameOver || game.Status == models.StatusFinished || game.Round > maxRounds {
		return 0, nil
	}

	transitioned, err := e.runPhase(ctx, game)
	if err != nil {
		slog.ErrorContext(ctx, "game engine error", "game_id", game.ID, "phase", game.Phase, "round", game.Round, "error", err)
		_, createErr := createEvent(ctx, game, string(game.Phase), "error", nil, nil, map[string]any{"message": "An error occurred: " + err.Error()}, true)
		if createErr != nil {
			return 0, createErr
		}
		return 0, fmt.Errorf("run phase %s round %d: %w", game.Phase, game.Round, err)
	} else if !transitioned {
		game.PhaseStep++
		if err := model.Save(ctx, game); err != nil {
			return 0, err
		}
	}

	delay := phaseDelaySeconds
	if e.PendingDelaySeconds > delay {
		delay = e.PendingDelaySeconds
	}

	return delay, nil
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

func (e *Engine) RecordDiscussionEvent(ctx context.Context, game *models.Game, player *models.Player, message string, result agentsDiscussionResult, addressedID *string) (*models.GameEvent, error) {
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

type agentsDiscussionResult struct {
	Thinking          string
	Message           string
	AddressedPlayerID int
	WantsToSpeak      bool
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
	if targetID != nil {
		query := model.Query[models.Player]().
			WhereEq("game_id", game.ID).
			WhereEq("id", *targetID).
			WhereEq("is_alive", true)
		if excludePlayerID != nil {
			query = query.WhereNe("id", *excludePlayerID)
		}
		exists, err := query.Exists(ctx)
		if err != nil {
			return nil, err
		}
		if exists {
			return targetID, nil
		}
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

func (e *Engine) ProcessEliminationFollowUp(ctx context.Context, game *models.Game, deadPlayer *models.Player) error {
	if deadPlayer.Role == nil {
		return nil
	}
	role, err := e.Roles.Get(*deadPlayer.Role)
	if err != nil {
		return err
	}

	return role.OnElimination(ctx, game, deadPlayer, e)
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

func (e *Engine) runNightStep(ctx context.Context, game *models.Game) (bool, error) {
	type nightRole struct {
		role  Role
		order int
	}
	roles := make([]nightRole, 0)
	for _, role := range e.Roles.All() {
		if !role.HasNightAction() {
			continue
		}
		order, ok := role.NightActionPipelineOrder()
		if !ok {
			continue
		}
		roles = append(roles, nightRole{role: role, order: order})
	}
	// insertion sort by pipeline order
	for i := 1; i < len(roles); i++ {
		for j := i; j > 0 && roles[j].order < roles[j-1].order; j-- {
			roles[j], roles[j-1] = roles[j-1], roles[j]
		}
	}

	slots := make([]func() error, 0)
	for _, entry := range roles {
		role := entry.role
		if role.SkipNightPhase(game) {
			continue
		}
		actors, err := role.NightActors(ctx, game)
		if err != nil {
			return false, err
		}
		if len(actors) == 0 {
			continue
		}
		if role.RequiresAllActorsBeforeResolve() {
			for _, actor := range actors {
				actor := actor
				roleID := role.ID()
				slots = append(slots, func() error {
					return e.ExecuteRoleNightAction(ctx, game, roleID, &actor)
				})
			}
			slots = append(slots, func() error {
				return role.ResolveNightPhase(ctx, game)
			})
			continue
		}
		roleID := role.ID()
		firstActor := actors[0]
		slots = append(slots, func() error {
			if err := e.ExecuteRoleNightAction(ctx, game, roleID, &firstActor); err != nil {
				return err
			}
			return role.ResolveNightPhase(ctx, game)
		})
	}

	if len(slots) == 0 {
		return true, e.TransitionToPhase(ctx, game, models.PhaseDawn, false)
	}

	step := game.PhaseStep
	if step < len(slots) {
		if err := slots[step](); err != nil {
			return false, err
		}
		if step == len(slots)-1 {
			return true, e.TransitionToPhase(ctx, game, models.PhaseDawn, false)
		}
		return false, nil
	}

	return true, e.TransitionToPhase(ctx, game, models.PhaseDawn, false)
}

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
		eventModel := dawnEvents[game.PhaseStep]
		if eventModel.Type == "death" {
			roleRevealed := stringData(eventModel.Values(), "role_revealed")
			targetID := ""
			if eventModel.TargetPlayerID != nil {
				targetID = *eventModel.TargetPlayerID
			}
			if err := event.Dispatch(ctx, events.PlayerEliminated{
				GameID:   game.ID,
				Event:    eventModel.ToData(),
				PlayerID: targetID,
				Role:     roleRevealed,
			}); err != nil {
				slog.WarnContext(ctx, "broadcast player eliminated failed", "error", err)
			}
		} else {
			if err := event.Dispatch(ctx, events.PlayerActed{GameID: game.ID, Event: eventModel.ToData()}); err != nil {
				slog.WarnContext(ctx, "broadcast player acted failed", "error", err)
			}
		}
		e.AddDelaySeconds(2)
		return false, nil
	}

	followUpBase := len(dawnEvents)
	relativeStep := game.PhaseStep - followUpBase
	switch relativeStep {
	case 0:
		return false, e.GenerateAndBroadcastNarration(ctx, game)
	case 1, 2, 3:
		killedID, _ := resolution["killed_player_id"].(string)
		var killedPlayer *models.Player
		if killedID != "" {
			if p, err := findPlayer(ctx, killedID); err == nil {
				killedPlayer = p
			}
		}
		if killedPlayer != nil {
			switch relativeStep {
			case 1:
				return false, e.GiveDyingSpeech(ctx, game, killedPlayer)
			case 2:
				return false, e.ProcessEliminationFollowUp(ctx, game, killedPlayer)
			case 3:
				_, err := e.Elimination.GiveHunterShotDyingSpeech(ctx, game, e)
				return false, err
			}
		}
	}

	resolved, err := e.CheckWinCondition(ctx, game, nil)
	if err != nil || resolved {
		return resolved, err
	}

	return true, e.TransitionToPhase(ctx, game, models.PhaseDayDiscussion, true)
}

func (e *Engine) runDayDiscussionStep(ctx context.Context, game *models.Game) (bool, error) {
	alive, err := alivePlayers(ctx, game.ID)
	if err != nil {
		return false, err
	}
	playerCount := len(alive)
	if playerCount == 0 {
		return true, e.TransitionToPhase(ctx, game, models.PhaseDayVoting, true)
	}

	plan, err := e.Day.GetOrCreateDiscussionPlan(ctx, game, alive)
	if err != nil {
		return false, err
	}
	openingOrder := plan.OpeningOrder
	baseBudget := plan.TotalBudget
	if baseBudget == 0 {
		baseBudget = playerCount * 2
	}

	extensionEvents, err := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("type", "discussion_extension").
		Get(ctx)
	if err != nil {
		return false, err
	}
	requestedExtensionBudget := 0
	for _, extension := range extensionEvents {
		requestedExtensionBudget += intData(extension.Values(), "extra_budget")
	}
	maxExtensionCap := playerCount
	effectiveExtensionBudget := requestedExtensionBudget
	if effectiveExtensionBudget > maxExtensionCap {
		effectiveExtensionBudget = maxExtensionCap
	}
	hardBudget := baseBudget + effectiveExtensionBudget
	passStreakLimit := minInt(3, maxInt(2, ceilDiv(playerCount, 3)))
	const maxSpeechesPerPlayer = 3

	trialSparedSameDay, err := hasEvent(ctx, game.ID, game.Round, "day_voting", "no_elimination")
	if err != nil {
		return false, err
	}

	if game.PhaseStep < len(openingOrder) {
		player, err := findPlayer(ctx, openingOrder[game.PhaseStep])
		if err == nil && player.IsAlive {
			isFirstRound := game.Round <= 1
			isFirstOpeningSpeaker := game.PhaseStep == 0
			var prompt string
			if isFirstRound && isFirstOpeningSpeaker && trialSparedSameDay {
				prompt = `You are the first speaker as **discussion resumes** after a trial **spared** the accused. This is still the **same calendar day** — **no new night** has happened since the morning already shown in the log. Do NOT say "another peaceful night" or reset the conversation as if dawn just happened.
React to the **trial, defenses, and votes**, and how earlier discussion fits together. You may share what the village should do next.
Do NOT accuse anyone of being "quiet" or "not talking" about the trial — people need room to respond. Prefer addressed_player_id=0 unless you invite a specific follow-up on the trial.
Be direct and grounded in what actually appears in the game history.`
			} else if isFirstRound && isFirstOpeningSpeaker {
				prompt = `You are the first speaker this day. No one has spoken in discussion yet.
If this is the first discussion after Night 1, remember: **werewolves do not kill on Night 1** — there is no werewolf victim yet unless the log shows otherwise. React only to **public dawn/history lines** (peaceful morning, death, saves, claims). Do not say "another peaceful night" when only one night has completed.
You may share an early plan for how the village should approach the day.
Do NOT accuse anyone of being "quiet", "not talking", or "lurking" — that is impossible to observe fairly before others have spoken. Do not invent social reads from silence.
You may set addressed_player_id only to ask a neutral opening question (not an accusation). Prefer addressed_player_id=0 unless you are directly inviting someone to share their night read.
Be direct but grounded in observable facts from the game state so far.`
			} else if isFirstRound && trialSparedSameDay {
				prompt = `Discussion continues **the same day** after the trial spared the accused — **no new night** since dawn. React to the trial, earlier opening speakers, and the vote tally. Do not pivot to "last night" or "peaceful night" as if a fresh overnight happened. You may address a specific player via addressed_player_id.`
			} else if isFirstRound {
				prompt = `React to what happened last night and to what earlier opening speakers said. You may take a position, but do not accuse anyone of being "quiet" or "not participating" based on lack of discussion — only a few players have spoken so far. You may address a specific player by setting addressed_player_id to their player number.`
			} else {
				prompt = `Share your thoughts for this round. Reflect on what happened — who acted suspiciously, how people voted, and any patterns you noticed. Be direct. You may address a specific player by setting addressed_player_id to their player number.`
			}
			if err := e.Day.CreateDiscussionMessage(ctx, game, player, prompt, e); err != nil {
				return false, err
			}
		}
		return false, nil
	}

	discussionCount, err := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", string(game.Phase)).
		WhereEq("type", "discussion").
		Count(ctx)
	if err != nil {
		return false, err
	}

	recentPassEvents, err := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", string(game.Phase)).
		WhereIn("type", []string{"discussion", "discussion_pass"}).
		OrderByDesc("id").
		Limit(passStreakLimit).
		Get(ctx)
	if err != nil {
		return false, err
	}
	passStreak := 0
	for _, recent := range recentPassEvents {
		if recent.Type == "discussion_pass" {
			passStreak++
		} else {
			break
		}
	}
	if passStreak >= passStreakLimit {
		return true, e.TransitionToPhase(ctx, game, models.PhaseDayVoting, true)
	}

	if err := e.emitModeratorWarnings(ctx, game, discussionCount, hardBudget); err != nil {
		return false, err
	}

	if discussionCount >= baseBudget {
		last, err := model.Query[models.GameEvent]().
			WhereEq("game_id", game.ID).
			WhereEq("round", game.Round).
			WhereEq("phase", string(game.Phase)).
			WhereEq("type", "discussion").
			OrderByDesc("id").
			First(ctx)
		if err == nil {
			data := last.Values()
			addressed := stringData(data, "addressed_player_id")
			message := strings.ToLower(stringData(data, "message"))
			looksAccusatory := strings.Contains(message, "werewolf") || strings.Contains(message, "suspicious")
			if addressed == "" && !looksAccusatory {
				return true, e.TransitionToPhase(ctx, game, models.PhaseDayVoting, true)
			}
		}
	}

	if discussionCount >= hardBudget {
		return true, e.TransitionToPhase(ctx, game, models.PhaseDayVoting, true)
	}

	type actorCount struct {
		ActorPlayerID string `json:"actor_player_id"`
		Count         int    `json:"count"`
	}
	countsRows, err := dbTable("game_events").
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", string(game.Phase)).
		WhereEq("type", "discussion").
		GroupBy("actor_player_id").
		SelectRaw("actor_player_id as actor_player_id, count(*) as count").
		Get[actorCount](ctx)
	if err != nil {
		return false, err
	}
	speechCounts := map[string]int{}
	for _, row := range countsRows {
		speechCounts[row.ActorPlayerID] = row.Count
	}

	eligible := make([]models.Player, 0)
	for _, player := range alive {
		if speechCounts[player.ID] < maxSpeechesPerPlayer {
			eligible = append(eligible, player)
		}
	}
	if len(eligible) == 0 {
		return true, e.TransitionToPhase(ctx, game, models.PhaseDayVoting, true)
	}

	lastDiscussion, err := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", string(game.Phase)).
		WhereEq("type", "discussion").
		OrderByDesc("id").
		First(ctx)
	var lastSpeakerID *string
	addressedID := ""
	if err == nil {
		lastSpeakerID = lastDiscussion.ActorPlayerID
		addressedID = stringData(lastDiscussion.Values(), "addressed_player_id")
	}

	var addressedSpeaker *models.Player
	if addressedID != "" {
		for i := range eligible {
			p := eligible[i]
			if p.ID == addressedID && (lastSpeakerID == nil || p.ID != *lastSpeakerID) {
				addressedSpeaker = &p
				break
			}
		}
	}

	var speaker *models.Player
	if addressedSpeaker != nil {
		speaker = addressedSpeaker
	} else {
		sorted := append([]models.Player(nil), eligible...)
		sort.SliceStable(sorted, func(i, j int) bool {
			return speechCounts[sorted[i].ID] < speechCounts[sorted[j].ID]
		})
		for i := range sorted {
			if lastSpeakerID == nil || sorted[i].ID != *lastSpeakerID {
				speaker = &sorted[i]
				break
			}
		}
		if speaker == nil && len(eligible) > 0 {
			speaker = &eligible[0]
		}
	}
	if speaker == nil {
		return true, e.TransitionToPhase(ctx, game, models.PhaseDayVoting, true)
	}

	sameDaySuffix := ""
	if trialSparedSameDay {
		sameDaySuffix = " Same-day reminder: a trial already spared someone this round — there has been no new night since dawn; stay on trial and discussion evidence, not overnight fiction."
	}
	var prompt string
	if addressedSpeaker != nil {
		prompt = "You were directly addressed in the previous message. Respond naturally to that point first, then add anything else useful. You may address a specific player via addressed_player_id, or pass if you genuinely have nothing to add." + sameDaySuffix
	} else {
		prompt = "Continue the discussion. You may respond to what others have said, raise new points, ask someone a question (set addressed_player_id), or pass if you have nothing to add." + sameDaySuffix
	}
	if err := e.Day.CreateDiscussionMessage(ctx, game, speaker, prompt, e); err != nil {
		return false, err
	}

	return false, nil
}

func (e *Engine) emitModeratorWarnings(ctx context.Context, game *models.Game, discussionCount, hardBudget int) error {
	remaining := maxInt(0, hardBudget-discussionCount)
	if remaining <= 0 {
		return nil
	}

	closingThreshold := maxInt(4, ceilMul(hardBudget, 35, 100))
	minDiscussionsAfterClosing := maxInt(2, minInt(6, hardBudget/4))
	phaseValue := string(game.Phase)

	hasClosing, err := hasEvent(ctx, game.ID, game.Round, phaseValue, "discussion_warning_closing")
	if err != nil {
		return err
	}
	if !hasClosing && remaining <= closingThreshold && remaining > 1 {
		eventModel, err := createEvent(ctx, game, phaseValue, "discussion_warning_closing", nil, nil, map[string]any{
			"message":                    "Moderator: Discussion time is running out. Prepare nominations now.",
			"remaining_discussion_slots": remaining,
		}, true)
		if err != nil {
			return err
		}
		_ = event.Dispatch(ctx, events.PlayerActed{GameID: game.ID, Event: eventModel.ToData()})
		return nil
	}

	hasFinal, err := hasEvent(ctx, game.ID, game.Round, phaseValue, "discussion_warning_final_call")
	if err != nil {
		return err
	}
	if hasFinal || remaining > 1 {
		return nil
	}

	closingEvent, err := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", phaseValue).
		WhereEq("type", "discussion_warning_closing").
		OrderByDesc("id").
		First(ctx)
	discussionsAfterClosing := minDiscussionsAfterClosing
	if err == nil {
		count, countErr := model.Query[models.GameEvent]().
			WhereEq("game_id", game.ID).
			WhereEq("round", game.Round).
			WhereEq("phase", phaseValue).
			WhereEq("type", "discussion").
			WhereGt("id", closingEvent.ID).
			Count(ctx)
		if countErr != nil {
			return countErr
		}
		discussionsAfterClosing = count
	}

	forceFinal := discussionCount >= maxInt(0, hardBudget-1)
	if discussionsAfterClosing < minDiscussionsAfterClosing && !forceFinal {
		return nil
	}

	eventModel, err := createEvent(ctx, game, phaseValue, "discussion_warning_final_call", nil, nil, map[string]any{
		"message":                    "Moderator: Final call. Nomination window is about to close.",
		"remaining_discussion_slots": remaining,
	}, true)
	if err != nil {
		return err
	}
	_ = event.Dispatch(ctx, events.PlayerActed{GameID: game.ID, Event: eventModel.ToData()})

	return nil
}

func (e *Engine) runDayVotingStep(ctx context.Context, game *models.Game) (bool, error) {
	alive, err := alivePlayers(ctx, game.ID)
	if err != nil {
		return false, err
	}
	if len(alive) <= 1 {
		return true, e.TransitionToPhase(ctx, game, models.PhaseDusk, true)
	}

	nominationResult, err := latestPhaseEvent(ctx, game, "nomination_result")
	if err != nil {
		return false, err
	}
	stage, err := e.resolveVotingStage(ctx, game, alive, nominationResult)
	if err != nil {
		return false, err
	}

	switch stage {
	case DayVotingBuildingNominationResult:
		return e.buildNominationResult(ctx, game, alive, e)
	case DayVotingCollectingNominations:
		return e.collectNomination(ctx, game, alive, e)
	case DayVotingNominationsExhausted:
		return true, e.TransitionToPhase(ctx, game, models.PhaseDayDiscussion, true)
	case DayVotingAwaitingSecondWindow:
		return true, nil
	case DayVotingCollectingSeconds:
		return e.collectSecond(ctx, game, alive, nominationResult, e)
	case DayVotingSecondsExhausted:
		return true, e.TransitionToPhase(ctx, game, models.PhaseDayDiscussion, true)
	case DayVotingDefense:
		return e.runDefense(ctx, game, alive, nominationResult, e)
	case DayVotingTrialVote:
		return e.collectTrialVote(ctx, game, alive, nominationResult, e)
	case DayVotingTrialOutcome:
		return e.recordTrialOutcome(ctx, game, nominationResult, e)
	case DayVotingDyingSpeech:
		return e.runDyingSpeech(ctx, game, e)
	case DayVotingEliminationFollowUp:
		return e.runEliminationFollowUp(ctx, game, e)
	case DayVotingHunterShotDyingSpeech:
		_, err := e.Elimination.GiveHunterShotDyingSpeech(ctx, game, e)
		return false, err
	case DayVotingComplete:
		return e.finishVoting(ctx, game, alive, nominationResult, e)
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
