package game

import (
	"context"
	"sort"

	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

const (
	defaultDiscussionBudget = 2
	maxSpeechesPerPlayer    = 3
)

type discussionBudget struct {
	base       int
	hard       int
	passStreak int
}

type actorSpeechCount struct {
	ActorPlayerID string `json:"actor_player_id"`
	Count         int    `json:"count"`
}

func (e *Engine) runDayDiscussionStep(ctx context.Context, game *models.Game) (bool, error) {
	alive, err := alivePlayers(ctx, game.ID)
	if err != nil {
		return false, err
	}
	if len(alive) == 0 {
		return true, e.TransitionToPhase(ctx, game, models.PhaseDayVoting, true)
	}

	plan, err := e.Discussion.GetOrCreateDiscussionPlan(ctx, game, alive)
	if err != nil {
		return false, err
	}
	budget, err := e.discussionBudget(ctx, game, len(alive), plan.TotalBudget)
	if err != nil {
		return false, err
	}
	trialSpared, err := hasEvent(ctx, game.ID, game.Round, string(models.PhaseDayVoting), "no_elimination")
	if err != nil {
		return false, err
	}

	if !trialSpared && game.PhaseStep < len(plan.OpeningOrder) {
		return false, e.runOpeningDiscussion(ctx, game, plan.OpeningOrder[game.PhaseStep], trialSpared)
	}

	discussionCount, err := e.discussionCount(ctx, game)
	if err != nil {
		return false, err
	}
	passStreak, err := e.trailingPassStreak(ctx, game, budget.passStreak)
	if err != nil {
		return false, err
	}
	if passStreak >= budget.passStreak {
		return true, e.TransitionToPhase(ctx, game, models.PhaseDayVoting, true)
	}

	if err := e.emitModeratorWarnings(ctx, game, discussionCount, budget.hard); err != nil {
		return false, err
	}
	if discussionCount >= budget.base && e.discussionCanClose(ctx, game) {
		return true, e.TransitionToPhase(ctx, game, models.PhaseDayVoting, true)
	}
	if discussionCount >= budget.hard {
		return true, e.TransitionToPhase(ctx, game, models.PhaseDayVoting, true)
	}

	speechCounts, err := e.speechCounts(ctx, game)
	if err != nil {
		return false, err
	}
	lastSpeakerID, addressedID := e.lastDiscussionSpeaker(ctx, game)
	speaker, wasAddressed := selectDiscussionSpeaker(alive, speechCounts, lastSpeakerID, addressedID)
	if speaker == nil {
		return true, e.TransitionToPhase(ctx, game, models.PhaseDayVoting, true)
	}

	prompt := discussionFollowUpPrompt(wasAddressed, trialSpared)
	if err := e.Discussion.CreateDiscussionMessage(ctx, game, speaker, prompt, e); err != nil {
		return false, err
	}

	return false, nil
}

func (e *Engine) runOpeningDiscussion(ctx context.Context, game *models.Game, playerID string, trialSpared bool) error {
	player, err := findPlayer(ctx, playerID)
	if err != nil || !player.IsAlive {
		return nil
	}

	prompt := openingSpeakerPrompt(game.Round, game.PhaseStep, trialSpared)

	return e.Discussion.CreateDiscussionMessage(ctx, game, player, prompt, e)
}

func (e *Engine) discussionBudget(ctx context.Context, game *models.Game, aliveCount, planBudget int) (discussionBudget, error) {
	base := planBudget
	if base == 0 {
		base = aliveCount * defaultDiscussionBudget
	}

	extensionEvents, err := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("type", "discussion_extension").
		Get(ctx)
	if err != nil {
		return discussionBudget{}, err
	}
	requestedExtension := 0
	for _, extension := range extensionEvents {
		requestedExtension += intData(extension.Values(), "extra_budget")
	}

	total := base + min(requestedExtension, aliveCount)

	return discussionBudget{
		base:       total,
		hard:       total,
		passStreak: min(3, max(2, ceilDiv(aliveCount, 3))),
	}, nil
}

func (e *Engine) discussionCount(ctx context.Context, game *models.Game) (int, error) {
	return model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", string(game.Phase)).
		WhereEq("type", "discussion").
		Count(ctx)
}

func (e *Engine) trailingPassStreak(ctx context.Context, game *models.Game, limit int) (int, error) {
	recentEvents, err := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", string(game.Phase)).
		WhereIn("type", []string{"discussion", "discussion_pass"}).
		OrderByDesc("id").
		Limit(limit).
		Get(ctx)
	if err != nil {
		return 0, err
	}

	streak := 0
	for _, recent := range recentEvents {
		if recent.Type != "discussion_pass" {
			break
		}
		streak++
	}

	return streak, nil
}

func (e *Engine) discussionCanClose(ctx context.Context, game *models.Game) bool {
	lastEvent, err := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", string(game.Phase)).
		WhereIn("type", []string{"discussion", "discussion_pass"}).
		OrderByDesc("id").
		First(ctx)
	if err != nil {
		return false
	}
	if lastEvent.Type == "discussion_pass" {
		return true
	}

	return stringData(lastEvent.Values(), "addressed_player_id") == ""
}

func (e *Engine) speechCounts(ctx context.Context, game *models.Game) (map[string]int, error) {
	rows, err := dbTable("game_events").
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", string(game.Phase)).
		WhereEq("type", "discussion").
		GroupBy("actor_player_id").
		SelectRaw("actor_player_id as actor_player_id, count(*) as count").
		Get[actorSpeechCount](ctx)
	if err != nil {
		return nil, err
	}

	counts := make(map[string]int, len(rows))
	for _, row := range rows {
		counts[row.ActorPlayerID] = row.Count
	}

	return counts, nil
}

func (e *Engine) lastDiscussionSpeaker(ctx context.Context, game *models.Game) (*string, string) {
	lastEvent, err := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", string(game.Phase)).
		WhereIn("type", []string{"discussion", "discussion_pass"}).
		OrderByDesc("id").
		First(ctx)
	if err != nil {
		return nil, ""
	}
	if lastEvent.Type == "discussion_pass" {
		return lastEvent.ActorPlayerID, ""
	}

	return lastEvent.ActorPlayerID, stringData(lastEvent.Values(), "addressed_player_id")
}

func selectDiscussionSpeaker(alive []models.Player, speechCounts map[string]int, lastSpeakerID *string, addressedID string) (*models.Player, bool) {
	eligible := make([]models.Player, 0, len(alive))
	for _, player := range alive {
		if speechCounts[player.ID] < maxSpeechesPerPlayer {
			eligible = append(eligible, player)
		}
	}
	if len(eligible) == 0 {
		return nil, false
	}

	if addressedID != "" {
		for i := range eligible {
			player := eligible[i]
			if player.ID == addressedID && (lastSpeakerID == nil || player.ID != *lastSpeakerID) {
				return &player, true
			}
		}
	}

	sorted := append([]models.Player(nil), eligible...)
	sort.SliceStable(sorted, func(i, j int) bool {
		return speechCounts[sorted[i].ID] < speechCounts[sorted[j].ID]
	})
	for i := range sorted {
		if lastSpeakerID == nil || sorted[i].ID != *lastSpeakerID {
			player := sorted[i]
			return &player, false
		}
	}

	player := eligible[0]
	return &player, false
}

func openingSpeakerPrompt(round, step int, trialSpared bool) string {
	firstRound := round <= 1
	firstSpeaker := step == 0

	switch {
	case firstRound && firstSpeaker && trialSpared:
		return `You are the first speaker as **discussion resumes** after a trial **spared** the accused. This is still the **same calendar day** — **no new night** has happened since the morning already shown in the log. Do NOT say "another peaceful night" or reset the conversation as if dawn just happened.
React to the **trial, defenses, and votes**, and how earlier discussion fits together. You may share what the village should do next.
Do NOT accuse anyone of being "quiet" or "not talking" about the trial — people need room to respond. Prefer addressed_player_id=0 unless you invite a specific follow-up on the trial.
Be direct and grounded in what actually appears in the game history.`
	case firstRound && firstSpeaker:
		return `You are the first speaker this day. No one has spoken in discussion yet.
If this is the first discussion after Night 1, remember: **werewolves do not kill on Night 1** — there is no werewolf victim yet unless the log shows otherwise. React only to **public dawn/history lines** (peaceful morning, death, saves, claims). Do not say "another peaceful night" when only one night has completed.
You may share an early plan for how the village should approach the day.
Do NOT accuse anyone of being "quiet", "not talking", or "lurking" — that is impossible to observe fairly before others have spoken. Do not invent social reads from silence.
You may set addressed_player_id only to ask a neutral opening question (not an accusation). Prefer addressed_player_id=0 unless you are directly inviting someone to share their night read.
Be direct but grounded in observable facts from the game state so far.`
	case firstRound && trialSpared:
		return `Discussion continues **the same day** after the trial spared the accused — **no new night** since dawn. React to the trial, earlier opening speakers, and the vote tally. Do not pivot to "last night" or "peaceful night" as if a fresh overnight happened. You may address a specific player via addressed_player_id.`
	case firstRound:
		return `React to what happened last night and to what earlier opening speakers said. You may take a position, but do not accuse anyone of being "quiet" or "not participating" based on lack of discussion — only a few players have spoken so far. You may address a specific player by setting addressed_player_id to their player number.`
	default:
		return `Share your thoughts for this round. Reflect on what happened — who acted suspiciously, how people voted, and any patterns you noticed. Be direct. You may address a specific player by setting addressed_player_id to their player number.`
	}
}

func discussionFollowUpPrompt(wasAddressed, trialSpared bool) string {
	var prompt string
	if wasAddressed {
		prompt = "You were directly addressed in the previous message. Respond naturally to that point first, then add anything else useful. You may address a specific player via addressed_player_id, or pass if you genuinely have nothing to add."
	} else {
		prompt = "Continue the discussion. You may respond to what others have said, raise new points, ask someone a question (set addressed_player_id), or pass if you have nothing to add."
	}
	if trialSpared {
		prompt += " Same-day reminder: a trial already spared someone this round — there has been no new night since dawn; stay on trial and discussion evidence, not overnight fiction."
	}

	return prompt
}

func (e *Engine) emitModeratorWarnings(ctx context.Context, game *models.Game, discussionCount, hardBudget int) error {
	remaining := max(0, hardBudget-discussionCount)
	if remaining <= 0 {
		return nil
	}

	phaseValue := string(game.Phase)
	closingThreshold := max(4, ceilMul(hardBudget, 35, 100))

	hasClosing, err := hasEvent(ctx, game.ID, game.Round, phaseValue, "discussion_warning_closing")
	if err != nil {
		return err
	}
	if !hasClosing && remaining <= closingThreshold && remaining > 1 {
		return e.recordModeratorWarning(ctx, game, "discussion_warning_closing", "Moderator: Discussion time is running out. Prepare nominations now.", remaining)
	}

	hasFinal, err := hasEvent(ctx, game.ID, game.Round, phaseValue, "discussion_warning_final_call")
	if err != nil {
		return err
	}
	if hasFinal || remaining > 1 {
		return nil
	}

	minDiscussionsAfterClosing := max(2, min(6, hardBudget/4))
	discussionsAfterClosing := minDiscussionsAfterClosing
	closingEvent, err := model.Query[models.GameEvent]().
		WhereEq("game_id", game.ID).
		WhereEq("round", game.Round).
		WhereEq("phase", phaseValue).
		WhereEq("type", "discussion_warning_closing").
		OrderByDesc("id").
		First(ctx)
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

	forceFinal := discussionCount >= max(0, hardBudget-1)
	if discussionsAfterClosing < minDiscussionsAfterClosing && !forceFinal {
		return nil
	}

	return e.recordModeratorWarning(ctx, game, "discussion_warning_final_call", "Moderator: Final call. Nomination window is about to close.", remaining)
}

func (e *Engine) recordModeratorWarning(ctx context.Context, game *models.Game, eventType, message string, remaining int) error {
	eventModel, err := createEvent(ctx, game, string(game.Phase), eventType, nil, nil, map[string]any{
		"message":                    message,
		"remaining_discussion_slots": remaining,
	}, true)
	if err != nil {
		return err
	}
	_ = event.Dispatch(ctx, events.PlayerActed{GameID: game.ID, Event: eventModel.ToData()})

	return nil
}
