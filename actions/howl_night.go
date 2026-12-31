package actions

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math/rand"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/game"
	"app/models"
	"app/settings"
	"app/table"
)

func StartHowlNightGame(ctx context.Context, gameModel *models.Game) (*table.Game, error) {
	setting, ok := settings.Get(settings.StarterWerewolvesID)
	if !ok {
		return nil, fmt.Errorf("setting %s not found", settings.StarterWerewolvesID)
	}
	players, err := model.Query[models.Player]().
		WhereEq("game_id", gameModel.ID).
		OrderBy("order").
		Get(ctx)
	if err != nil {
		return nil, err
	}
	if len(players) < setting.MinPlayers || len(players) > setting.MaxPlayers {
		return nil, fmt.Errorf("%s supports %d-%d players, got %d", setting.Name, setting.MinPlayers, setting.MaxPlayers, len(players))
	}

	var roles []settings.RoleID
	if gameModel.SetupRoles == nil {
		if gameModel.KeeperMode != string(models.KeeperModeAI) && gameModel.KeeperUserID != nil {
			return nil, fmt.Errorf("keeper must choose the cast before the game starts")
		}
		var err error
		roles, err = setting.SetupFor(len(players))
		if err != nil {
			return nil, err
		}
	} else {
		roles = make([]settings.RoleID, 0, len(gameModel.SetupRoles.V))
		for _, raw := range gameModel.SetupRoles.V {
			roles = append(roles, settings.RoleID(raw))
		}
	}
	if len(roles) != len(players) {
		return nil, fmt.Errorf("setup has %d roles for %d players", len(roles), len(players))
	}
	if err := setting.ValidateSetup(roles); err != nil {
		return nil, err
	}
	rand.New(rand.NewSource(date.Now(ctx).UnixNano())).Shuffle(len(roles), func(i, j int) {
		roles[i], roles[j] = roles[j], roles[i]
	})
	if err := game.NewEngine().Voice.AssignVoices(ctx, gameModel); err != nil {
		slog.WarnContext(ctx, "howl voice assignment failed", "game_id", gameModel.ID, "error", err)
	}

	seats := make([]table.Seat, 0, len(players))
	for _, player := range players {
		controller := string(player.Controller)
		if controller == "" {
			controller = table.ControllerHuman
		}
		seats = append(seats, table.Seat{ID: player.ID, Name: player.Name, Controller: controller})
	}
	state, err := table.NewGame(ctx, gameModel.ID, setting, seats, roles, table.FirstChoiceKeeper{})
	if err != nil {
		return nil, err
	}
	if err := syncPlayersFromState(ctx, gameModel.ID, state); err != nil {
		return nil, err
	}
	if err := saveHowlNightState(ctx, gameModel, state); err != nil {
		return nil, err
	}
	return state, nil
}

func AdvanceAIKeeper(ctx context.Context, gameModel *models.Game) error {
	if gameModel.SettingID != settings.StarterWerewolvesID || gameModel.DayState == nil {
		return nil
	}
	if gameModel.Status != models.StatusRunning && gameModel.Status != models.StatusFinished {
		return nil
	}
	return advanceHowlGame(ctx, gameModel, true)
}

func hasHumanSeat(state *table.Game) bool {
	for _, player := range state.Players {
		if player.Controller == table.ControllerHuman {
			return true
		}
	}
	return false
}

func hasLivingHuman(state *table.Game) bool {
	for _, player := range state.Players {
		if player.Controller == table.ControllerHuman && player.Alive {
			return true
		}
	}
	return false
}

func advanceHowlGame(ctx context.Context, gameModel *models.Game, limited bool) error {
	state, err := LoadHowlNightGame(ctx, gameModel)
	if err != nil {
		return err
	}
	aiKeeper := gameModel.KeeperMode == string(models.KeeperModeAI)
	if state.Status == table.StatusFinished {
		if !hasPostGameEpilogue(state) {
			return nil
		}
		did, err := advanceHowlAISeats(ctx, state, aiKeeper)
		if err != nil {
			return err
		}
		if did {
			return saveHowlNightState(ctx, gameModel, state)
		}
		return nil
	}
	autoDay := aiKeeper || !hasHumanSeat(state)
	changed := false
	for step := 0; step < 500; step++ {
		if limited && changed {
			break
		}
		if state.Status == table.StatusFinished {
			break
		}
		did, err := advanceHowlAISeats(ctx, state, aiKeeper)
		if err != nil {
			return err
		}
		changed = changed || did
		if state.Status == table.StatusFinished {
			break
		}
		if did {
			if limited {
				break
			}
			continue
		}

		switch state.Phase {
		case table.PhaseNight:
			if state.NightReady() {
				if !aiKeeper {
					step = 500
					continue
				}
				if _, err := state.ResolveNight(ctx); err != nil {
					return err
				}
				changed = true
				continue
			}
			step = 500
		case table.PhaseDawn:
			if state.PendingHunterID != "" || !aiKeeper {
				step = 500
				continue
			}
			if err := state.StartDay(ctx); err != nil {
				return err
			}
			changed = true
		case table.PhaseDay:
			if state.PendingHunterID != "" {
				step = 500
				continue
			}
			if state.ActiveCharge != nil {
				if autoDay && allLivingVoted(state) {
					if _, err := state.ResolveCharge(ctx); err != nil {
						return err
					}
					changed = true
					continue
				}
				step = 500
				continue
			}
			if !autoDay || hasLivingHuman(state) {
				step = 500
				continue
			}
			if !state.BanishmentUsedToday {
				if openAIHowlCharge(ctx, state) {
					changed = true
					continue
				}
			}
			if err := state.EndDay(ctx); err != nil {
				return err
			}
			changed = true
		case table.PhaseDusk:
			if state.PendingHunterID != "" || !autoDay {
				step = 500
				continue
			}
			if err := state.EndDay(ctx); err != nil {
				return err
			}
			changed = true
		default:
			step = 500
		}
	}
	if changed {
		return saveHowlNightState(ctx, gameModel, state)
	}
	return nil
}

func advanceHowlAISeats(ctx context.Context, state *table.Game, aiKeeper bool) (bool, error) {
	if state.Status == table.StatusFinished {
		for _, player := range howlSortedPlayers(state) {
			if player.Controller != table.ControllerAI || hasPostGameEntry(state, player.ID) {
				continue
			}
			line, err := aiGeneratePostGame(ctx, state, player)
			if err != nil || strings.TrimSpace(line.Text) == "" {
				if err != nil {
					slog.WarnContext(ctx, "howl_ai_post_game_failed", "game_id", state.ID, "player_id", player.ID, "error", err)
				}
				if err := state.SkipPostGame(player.ID); err != nil {
					return false, err
				}
				return true, nil
			}
			if err := state.PostGameLine(player.ID, line.Text); err != nil {
				return false, err
			}
			return true, nil
		}
		return false, nil
	}
	if state.Phase == table.PhaseNight {
		if !aiKeeper {
			return false, nil
		}
		prompt := state.CurrentNightPrompt()
		if prompt == nil {
			return false, nil
		}
		actor := howlPlayerByID(state, prompt.PlayerID)
		if actor == nil || actor.Controller != table.ControllerAI {
			return false, nil
		}
		target, chooseErr := aiChooseNightTarget(ctx, state, prompt)
		if chooseErr != nil {
			slog.WarnContext(ctx, "howl_ai_night_choice_failed", "game_id", state.ID, "player_id", prompt.PlayerID, "error", chooseErr)
			target = aiNightTarget(state, prompt)
		}
		if target != "" {
			if err := state.SubmitNightAction(ctx, prompt.PlayerID, target); err != nil {
				return false, err
			}
			return true, nil
		}
		if prompt.CanSkip {
			if err := state.SkipNightAction(ctx, prompt.PlayerID); err != nil {
				return false, err
			}
			return true, nil
		}
		return false, nil
	}

	if state.PendingHunterID != "" && (state.Phase == table.PhaseDawn || state.Phase == table.PhaseDusk) {
		if !aiKeeper && hasLivingHuman(state) {
			return false, nil
		}
		hunter := howlPlayerByID(state, state.PendingHunterID)
		if hunter == nil || hunter.Controller != table.ControllerAI {
			return false, nil
		}
		targetID, targetErr := aiHunterTarget(ctx, state, hunter)
		if targetErr != nil {
			slog.WarnContext(ctx, "howl_ai_hunter_choice_failed", "game_id", state.ID, "player_id", hunter.ID, "error", targetErr)
			for _, player := range state.Players {
				if player.Alive && player.ID != hunter.ID {
					targetID = player.ID
					break
				}
			}
		}
		if targetID == "" {
			return false, nil
		}
		if err := state.ResolveHunterShot(ctx, targetID); err != nil {
			return false, err
		}
		return true, nil
	}

	if state.Phase == table.PhaseDay {
		if humanAwaitingReply(state) {
			return false, nil
		}
		if state.ActiveCharge != nil {
			if !state.ActiveCharge.Defended {
				accused := howlPlayerByID(state, state.ActiveCharge.AccusedID)
				if accused == nil || accused.Controller != table.ControllerAI {
					return false, nil
				}
				defense, defenseErr := aiGenerateDefense(ctx, state, accused)
				if defenseErr != nil {
					slog.WarnContext(ctx, "howl_ai_defense_failed", "game_id", state.ID, "player_id", accused.ID, "error", defenseErr)
					if err := state.PassDefense(accused.ID); err != nil {
						return false, err
					}
					return true, nil
				}
				if strings.TrimSpace(defense.Text) == "" {
					if err := state.PassDefense(accused.ID); err != nil {
						return false, err
					}
					return true, nil
				}
				if err := state.DefendChargeTo(ctx, accused.ID, defense.Text, howlLineAddressedPlayerID(state, defense)); err != nil {
					return false, err
				}
				return true, nil
			}
			for _, player := range state.Players {
				if player.Controller != table.ControllerAI || !player.Alive || hasSpokenOnCharge(state, player.ID) {
					continue
				}
				reaction, reactionErr := aiGenerateChargeReaction(ctx, state, player)
				if reactionErr != nil {
					slog.WarnContext(ctx, "howl_ai_charge_reaction_failed", "game_id", state.ID, "player_id", player.ID, "error", reactionErr)
					if err := state.SkipDiscussion(player.ID); err != nil {
						return false, err
					}
					return true, nil
				}
				if strings.TrimSpace(reaction.Text) == "" {
					if err := state.SkipDiscussion(player.ID); err != nil {
						return false, err
					}
					return true, nil
				}
				if err := state.SpeakTo(player.ID, reaction.Text, howlLineAddressedPlayerID(state, reaction)); err != nil {
					return false, err
				}
				return true, nil
			}
			for _, player := range state.Players {
				if player.Controller != table.ControllerAI {
					continue
				}
				if _, voted := state.ActiveCharge.Votes[player.ID]; voted {
					continue
				}
				if !player.Alive && player.FinalVoteUsed {
					continue
				}
				choice, voteErr := aiVoteChoice(ctx, state, player)
				if voteErr != nil {
					slog.WarnContext(ctx, "howl_ai_vote_choice_failed", "game_id", state.ID, "player_id", player.ID, "error", voteErr)
					choice = aiVoteChoiceFallback(state, player)
				}
				if err := state.CastVote(ctx, player.ID, choice); err != nil {
					return false, err
				}
				return true, nil
			}
		}
		if humanEvent := latestHumanDiscussion(state); humanEvent != nil && replyCountFor(state, humanEvent.Sequence) < 2 {
			humanName := "the table"
			if actor := howlPlayerByID(state, humanEvent.ActorID); actor != nil {
				humanName = actor.Name
			}
			targetedID, _ := humanEvent.Data["addressed_player_id"].(string)
			ordered := make([]*table.Player, 0, len(state.Players))
			for _, player := range state.Players {
				if player.Controller != table.ControllerAI || hasRepliedTo(state, player.ID, humanEvent.Sequence) {
					continue
				}
				if player.ID == targetedID {
					ordered = append([]*table.Player{player}, ordered...)
					continue
				}
				ordered = append(ordered, player)
			}
			for _, player := range ordered {
				line, replyErr := aiGenerateReply(ctx, state, player, humanEvent.Message, humanName)
				if replyErr != nil || strings.TrimSpace(line.Text) == "" {
					if replyErr != nil {
						slog.WarnContext(ctx, "howl_ai_reply_failed", "game_id", state.ID, "player_id", player.ID, "error", replyErr)
					}
					if err := state.SkipReply(player.ID, humanEvent.Sequence); err != nil {
						return false, err
					}
					return true, nil
				}
				addressed := howlLineAddressedPlayerID(state, line)
				if addressed == "" {
					addressed = humanEvent.ActorID
				}
				if err := state.ReplyTo(player.ID, line.Text, humanEvent.Sequence, addressed); err != nil {
					return false, err
				}
				return true, nil
			}
		}
		for _, player := range state.Players {
			if player.Controller != table.ControllerAI || hasSpokenToday(state, player.ID) {
				continue
			}
			line, speechErr := aiGenerateSpeech(ctx, state, player)
			if speechErr != nil {
				slog.WarnContext(ctx, "howl_ai_speech_failed", "game_id", state.ID, "player_id", player.ID, "error", speechErr)
				if err := state.SkipDiscussion(player.ID); err != nil {
					return false, err
				}
				return true, nil
			}
			if strings.TrimSpace(line.Text) == "" {
				if err := state.SkipDiscussion(player.ID); err != nil {
					return false, err
				}
				return true, nil
			}
			if err := state.SpeakTo(player.ID, line.Text, howlLineAddressedPlayerID(state, line)); err != nil {
				return false, err
			}
			return true, nil
		}
		if latest := latestDiscussionEvent(state); latest != nil && replyCountFor(state, latest.Sequence) == 0 && replyDepth(state, latest.Sequence) == 0 {
			actor := howlPlayerByID(state, latest.ActorID)
			rawAddressed, _ := latest.Data["addressed_player_id"].(string)
			target := howlPlayerByID(state, rawAddressed)
			if actor != nil && actor.Controller == table.ControllerAI && target != nil && target.Controller == table.ControllerAI && target.ID != actor.ID && !hasRepliedTo(state, target.ID, latest.Sequence) {
				line, replyErr := aiGenerateReply(ctx, state, target, latest.Message, actor.Name)
				if replyErr != nil || strings.TrimSpace(line.Text) == "" {
					if replyErr != nil {
						slog.WarnContext(ctx, "howl_ai_reply_failed", "game_id", state.ID, "player_id", target.ID, "error", replyErr)
					}
					if err := state.SkipReply(target.ID, latest.Sequence); err != nil {
						return false, err
					}
					return true, nil
				}
				addressed := howlLineAddressedPlayerID(state, line)
				if addressed == "" {
					addressed = actor.ID
				}
				if err := state.ReplyTo(target.ID, line.Text, latest.Sequence, addressed); err != nil {
					return false, err
				}
				return true, nil
			}
		}
		if state.ActiveCharge == nil && state.PendingHunterID == "" {
			for _, player := range state.Players {
				if player.Controller != table.ControllerAI || !player.Alive || player.Role != settings.RoleMarksman || player.MarksmanUsed {
					continue
				}
				targetID, targetErr := aiMarksmanTarget(ctx, state, player)
				if targetErr != nil {
					slog.WarnContext(ctx, "howl_ai_marksman_choice_failed", "game_id", state.ID, "player_id", player.ID, "error", targetErr)
					for _, target := range state.Players {
						if target.Alive && target.ID != player.ID {
							targetID = target.ID
							break
						}
					}
				}
				if targetID != "" {
					if err := state.MarksmanShot(ctx, player.ID, targetID); err != nil {
						return false, err
					}
					return true, nil
				}
			}
		}
		if !hasHumanSeat(state) && state.ActiveCharge == nil && state.PendingHunterID == "" && !state.BanishmentUsedToday {
			if openAIHowlCharge(ctx, state) {
				return true, nil
			}
		}
	}

	return false, nil
}

func aiNightTarget(state *table.Game, prompt *table.NightPrompt) string {
	if len(prompt.TargetIDs) == 0 {
		return ""
	}
	actorRole := prompt.Role
	if actorRole == settings.RoleWerewolf || actorRole == settings.RoleAlphaWolf {
		for _, targetID := range prompt.TargetIDs {
			target := howlPlayerByID(state, targetID)
			if target == nil {
				continue
			}
			role, ok := state.Setting.Role(target.Role)
			if ok && role.Team != settings.TeamPack {
				return targetID
			}
		}
	}
	return prompt.TargetIDs[0]
}

func openAIHowlCharge(ctx context.Context, state *table.Game) bool {
	if state.Status != table.StatusRunning || state.Phase != table.PhaseDay || state.ActiveCharge != nil || state.BanishmentUsedToday {
		return false
	}
	for _, accuser := range state.Players {
		if !accuser.Alive || accuser.Controller != table.ControllerAI || accuser.ChargesUsedToday > 0 {
			continue
		}
		var target *table.Player
		for _, candidate := range state.Players {
			if !candidate.Alive || candidate.ID == accuser.ID || candidate.ChargedToday {
				continue
			}
			if target == nil {
				target = candidate
			}
			accuserRole, _ := state.Setting.Role(accuser.Role)
			candidateRole, _ := state.Setting.Role(candidate.Role)
			if accuserRole.Team == settings.TeamPack && candidateRole.Team != settings.TeamPack {
				target = candidate
				break
			}
		}
		if target == nil {
			continue
		}
		if err := state.OpenCharge(ctx, accuser.ID, target.ID); err == nil {
			return true
		}
	}
	return false
}

func aiVoteChoiceFallback(state *table.Game, voter *table.Player) bool {
	if state.ActiveCharge == nil || voter.ID == state.ActiveCharge.AccusedID {
		return false
	}
	voterRole, _ := state.Setting.Role(voter.Role)
	accused := howlPlayerByID(state, state.ActiveCharge.AccusedID)
	if accused == nil {
		return true
	}
	accusedRole, _ := state.Setting.Role(accused.Role)
	if voterRole.Team == settings.TeamPack && accusedRole.Team == settings.TeamPack {
		return false
	}
	return true
}

func allLivingVoted(state *table.Game) bool {
	if state.ActiveCharge == nil {
		return false
	}
	for _, player := range state.Players {
		if !player.Alive {
			continue
		}
		if _, ok := state.ActiveCharge.Votes[player.ID]; !ok {
			return false
		}
	}
	return true
}

func hasSpokenOnCharge(state *table.Game, playerID string) bool {
	if state.ActiveCharge == nil {
		return false
	}
	sequence := state.ActiveCharge.Sequence
	for _, event := range state.Events {
		if event.ActorID != playerID {
			continue
		}
		if event.Type != "discussion" && event.Type != "discussion_pass" {
			continue
		}
		if raw, ok := event.Data["charge_sequence"]; ok {
			switch value := raw.(type) {
			case int:
				if value == sequence {
					return true
				}
			case float64:
				if int(value) == sequence {
					return true
				}
			}
		}
	}
	return false
}

func howlAddressedPlayerID(state *table.Game, number int) string {
	if number <= 0 {
		return ""
	}
	players := howlSortedPlayers(state)
	if number > len(players) {
		return ""
	}
	return players[number-1].ID
}

func howlLineAddressedPlayerID(state *table.Game, line howlAILine) string {
	if id := howlAddressedPlayerID(state, line.AddressedNumber); id != "" {
		return id
	}
	lowered := strings.ToLower(line.Text)
	for _, player := range state.Players {
		if player.Controller != table.ControllerHuman || strings.TrimSpace(player.Name) == "" {
			continue
		}
		if strings.Contains(lowered, strings.ToLower(player.Name)) {
			return player.ID
		}
	}
	return ""
}

func humanAwaitingReply(state *table.Game) bool {
	lastHumanSequence := 0
	for _, event := range state.Events {
		if event.Day != state.Day || event.ActorID == "" {
			continue
		}
		actor := howlPlayerByID(state, event.ActorID)
		if actor != nil && actor.Controller == table.ControllerHuman {
			lastHumanSequence = event.Sequence
		}
	}
	for i := len(state.Events) - 1; i >= 0; i-- {
		event := state.Events[i]
		if event.Day != state.Day || event.Sequence <= lastHumanSequence {
			break
		}
		if event.ActorID == "" {
			continue
		}
		actor := howlPlayerByID(state, event.ActorID)
		if actor == nil || actor.Controller != table.ControllerAI {
			continue
		}
		if event.Type != "discussion" && event.Type != "defense" {
			continue
		}
		addressed, _ := event.Data["addressed_player_id"].(string)
		if addressed == "" {
			return false
		}
		target := howlPlayerByID(state, addressed)
		return target != nil && target.Controller == table.ControllerHuman
	}
	return false
}

func hasPostGameEpilogue(state *table.Game) bool {
	for _, event := range state.Events {
		if event.Type != "game_end" {
			continue
		}
		if enabled, ok := event.Data["epilogue"].(bool); ok && enabled {
			return true
		}
	}
	return false
}

func hasPostGameEntry(state *table.Game, playerID string) bool {
	for _, event := range state.Events {
		if event.ActorID != playerID {
			continue
		}
		if event.Type == "post_game" || event.Type == "post_game_pass" {
			return true
		}
	}
	return false
}

func latestDiscussionEvent(state *table.Game) *table.Event {
	for i := len(state.Events) - 1; i >= 0; i-- {
		event := state.Events[i]
		if event.Type != "discussion" || event.Day != state.Day || event.ActorID == "" {
			continue
		}
		copy := event
		return &copy
	}
	return nil
}

func replyDepth(state *table.Game, sequence int) int {
	depth := 0
	current := sequence
	for depth < 10 && current > 0 {
		var event *table.Event
		for i := range state.Events {
			if state.Events[i].Sequence == current {
				event = &state.Events[i]
				break
			}
		}
		if event == nil {
			break
		}
		raw, ok := event.Data["reply_to_sequence"]
		if !ok {
			break
		}
		next, ok := sequenceValue(raw)
		if !ok || next <= 0 || next == current {
			break
		}
		depth++
		current = next
	}
	return depth
}

func latestHumanDiscussion(state *table.Game) *table.Event {
	for i := len(state.Events) - 1; i >= 0; i-- {
		event := state.Events[i]
		if event.Type != "discussion" || event.Day != state.Day || event.ActorID == "" {
			continue
		}
		actor := howlPlayerByID(state, event.ActorID)
		if actor != nil && actor.Controller == table.ControllerHuman {
			copy := event
			return &copy
		}
	}
	return nil
}

func sequenceValue(value any) (int, bool) {
	switch typed := value.(type) {
	case int:
		return typed, true
	case float64:
		return int(typed), true
	}
	return 0, false
}

func hasRepliedTo(state *table.Game, playerID string, sequence int) bool {
	for _, event := range state.Events {
		if event.ActorID != playerID || (event.Type != "discussion" && event.Type != "discussion_pass") {
			continue
		}
		if value, ok := sequenceValue(event.Data["reply_to_sequence"]); ok && value == sequence {
			return true
		}
	}
	return false
}

func replyCountFor(state *table.Game, sequence int) int {
	count := 0
	for _, event := range state.Events {
		if event.Type != "discussion" && event.Type != "discussion_pass" {
			continue
		}
		if value, ok := sequenceValue(event.Data["reply_to_sequence"]); ok && value == sequence {
			count++
		}
	}
	return count
}

func hasSpokenToday(state *table.Game, playerID string) bool {
	for _, event := range state.Events {
		if (event.Type == "discussion" || event.Type == "discussion_pass") && event.Day == state.Day && event.ActorID == playerID {
			return true
		}
	}
	return false
}

func howlPlayerByID(state *table.Game, id string) *table.Player {
	for _, player := range state.Players {
		if player.ID == id {
			return player
		}
	}
	return nil
}

func LoadHowlNightGame(ctx context.Context, gameModel *models.Game) (*table.Game, error) {
	if gameModel.DayState == nil {
		return nil, fmt.Errorf("game has no Howl Night state")
	}
	raw, err := json.Marshal(gameModel.DayState.V)
	if err != nil {
		return nil, err
	}
	var snapshot table.GameSnapshot
	if err := json.Unmarshal(raw, &snapshot); err != nil {
		return nil, err
	}
	settingID := snapshot.SettingID
	if settingID == "" {
		settingID = gameModel.SettingID
	}
	setting, ok := settings.Get(settingID)
	if !ok {
		return nil, fmt.Errorf("setting %q not found", settingID)
	}
	return table.RestoreSnapshot(snapshot, setting, table.FirstChoiceKeeper{})
}

func HowlNightViewerState(ctx context.Context, gameModel *models.Game, viewer *models.User) (*table.ViewerState, error) {
	if gameModel.SettingID != settings.StarterWerewolvesID || gameModel.DayState == nil {
		return nil, nil
	}
	viewerPlayerID := ""
	if viewer != nil {
		player, err := model.Query[models.Player]().
			WhereEq("game_id", gameModel.ID).
			WhereEq("user_id", viewer.ID).
			First(ctx)
		if err == nil {
			viewerPlayerID = player.ID
		} else if !db.IsNotFound(err) {
			return nil, err
		}
	}
	keeper := viewer != nil && gameModel.KeeperUserID != nil && *gameModel.KeeperUserID == viewer.ID
	state, err := LoadHowlNightGame(ctx, gameModel)
	if err != nil {
		return nil, err
	}
	readonlyKeeper := false
	if !keeper {
		if viewer != nil && gameModel.UserID == viewer.ID {
			readonlyKeeper = true
		}
		if state.Status == table.StatusFinished || gameModel.Status == models.StatusEnded || gameModel.Status == models.StatusFailed {
			readonlyKeeper = true
		}
		if gameModel.KeeperMode == string(models.KeeperModeAI) {
			humanSeats, err := model.Query[models.Player]().
				WhereEq("game_id", gameModel.ID).
				WhereEq("controller", string(models.PlayerControllerHuman)).
				Count(ctx)
			if err == nil && humanSeats == 0 {
				readonlyKeeper = true
			}
		}
	}
	snapshot := state.ViewerSnapshotWithKeeperReadonly(viewerPlayerID, keeper, readonlyKeeper)
	if gameModel.Status == models.StatusEnded || gameModel.Status == models.StatusFailed {
		snapshot.Status = table.StatusFinished
		snapshot.Phase = table.PhaseGameOver
	}
	return &snapshot, nil
}

func SubmitHowlNightPlayerAction(ctx context.Context, gameModel *models.Game, playerID, actionType, message, targetID, vote string, skip bool) error {
	switch actionType {
	case "discussion", "speak":
		return HowlNightSpeak(ctx, gameModel, playerID, message)
	case "night_action":
		return SubmitHowlNightAction(ctx, gameModel, playerID, targetID, skip)
	case "open_charge":
		return OpenHowlNightCharge(ctx, gameModel, playerID, targetID)
	case "defend":
		return DefendHowlNightCharge(ctx, gameModel, playerID, message)
	case "skip_defense":
		return SkipHowlNightDefense(ctx, gameModel, playerID)
	case "vote", "cast_vote":
		if vote != "yes" && vote != "no" {
			return fmt.Errorf("vote must be yes or no")
		}
		return CastHowlNightVote(ctx, gameModel, playerID, vote == "yes")
	case "marksman_shot":
		return HowlNightMarksmanShot(ctx, gameModel, playerID, targetID)
	case "end_day":
		if gameModel.KeeperMode != string(models.KeeperModeAI) {
			return fmt.Errorf("only an AI Keeper can be asked to end the day")
		}
		return EndHowlNightDay(ctx, gameModel)
	case "hunter_shot":
		state, err := LoadHowlNightGame(ctx, gameModel)
		if err != nil {
			return err
		}
		if state.PendingHunterID != playerID {
			return fmt.Errorf("you do not have a pending dying shot")
		}
		return ResolveHowlNightHunterShot(ctx, gameModel, targetID)
	default:
		return fmt.Errorf("unknown action")
	}
}

func ResolveAIHowlNightPrompt(ctx context.Context, gameModel *models.Game) error {
	state, err := LoadHowlNightGame(ctx, gameModel)
	if err != nil {
		return err
	}
	prompt := state.CurrentNightPrompt()
	if prompt == nil {
		return fmt.Errorf("there is no night wake waiting")
	}
	actor := howlPlayerByID(state, prompt.PlayerID)
	if actor == nil || actor.Controller != table.ControllerAI {
		return fmt.Errorf("%s is a human seat and must choose for themselves", prompt.PlayerName)
	}
	target, chooseErr := aiChooseNightTarget(ctx, state, prompt)
	if chooseErr != nil {
		slog.WarnContext(ctx, "howl_ai_night_choice_failed", "game_id", state.ID, "player_id", prompt.PlayerID, "error", chooseErr)
		target = aiNightTarget(state, prompt)
	}
	if target != "" {
		if err := state.SubmitNightAction(ctx, prompt.PlayerID, target); err != nil {
			return err
		}
	} else if prompt.CanSkip {
		if err := state.SkipNightAction(ctx, prompt.PlayerID); err != nil {
			return err
		}
	} else {
		return fmt.Errorf("no legal AI night action is available")
	}
	return saveHowlNightState(ctx, gameModel, state)
}

func ResolveAIHowlNightHunter(ctx context.Context, gameModel *models.Game) error {
	state, err := LoadHowlNightGame(ctx, gameModel)
	if err != nil {
		return err
	}
	if state.PendingHunterID == "" {
		return fmt.Errorf("there is no pending dying shot")
	}
	hunter := howlPlayerByID(state, state.PendingHunterID)
	if hunter == nil || hunter.Controller != table.ControllerAI {
		return fmt.Errorf("the dying shot belongs to a human seat")
	}
	targetID, chooseErr := aiHunterTarget(ctx, state, hunter)
	if chooseErr != nil {
		slog.WarnContext(ctx, "howl_ai_hunter_choice_failed", "game_id", state.ID, "player_id", hunter.ID, "error", chooseErr)
		for _, target := range state.Players {
			if target.Alive && target.ID != hunter.ID {
				targetID = target.ID
				break
			}
		}
	}
	if targetID == "" {
		return fmt.Errorf("there is no legal target for the dying shot")
	}
	if err := state.ResolveHunterShot(ctx, targetID); err != nil {
		return err
	}
	return saveHowlNightState(ctx, gameModel, state)
}

func HowlNightMarksmanShot(ctx context.Context, gameModel *models.Game, playerID, targetID string) error {
	state, err := LoadHowlNightGame(ctx, gameModel)
	if err != nil {
		return err
	}
	if err := state.MarksmanShot(ctx, playerID, targetID); err != nil {
		return err
	}
	return saveHowlNightState(ctx, gameModel, state)
}

func SubmitHowlNightAction(ctx context.Context, gameModel *models.Game, playerID, targetID string, skip bool) error {
	state, err := LoadHowlNightGame(ctx, gameModel)
	if err != nil {
		return err
	}
	if skip {
		err = state.SkipNightAction(ctx, playerID)
	} else {
		err = state.SubmitNightAction(ctx, playerID, targetID)
	}
	if err != nil {
		return err
	}
	return saveHowlNightState(ctx, gameModel, state)
}

func ResolveHowlNightNight(ctx context.Context, gameModel *models.Game) (table.NightResult, error) {
	state, err := LoadHowlNightGame(ctx, gameModel)
	if err != nil {
		return table.NightResult{}, err
	}
	result, err := state.ResolveNight(ctx)
	if err != nil {
		return table.NightResult{}, err
	}
	if err := saveHowlNightState(ctx, gameModel, state); err != nil {
		return table.NightResult{}, err
	}
	return result, nil
}

func StartHowlNightDay(ctx context.Context, gameModel *models.Game) error {
	state, err := LoadHowlNightGame(ctx, gameModel)
	if err != nil {
		return err
	}
	if err := state.StartDay(ctx); err != nil {
		return err
	}
	return saveHowlNightState(ctx, gameModel, state)
}

func EndHowlNightDay(ctx context.Context, gameModel *models.Game) error {
	state, err := LoadHowlNightGame(ctx, gameModel)
	if err != nil {
		return err
	}
	if err := state.EndDay(ctx); err != nil {
		return err
	}
	return saveHowlNightState(ctx, gameModel, state)
}

func HowlNightSpeak(ctx context.Context, gameModel *models.Game, playerID, text string) error {
	state, err := LoadHowlNightGame(ctx, gameModel)
	if err != nil {
		return err
	}
	addressed := mentionedPlayerID(state, playerID, text)
	if addressed != "" {
		err = state.SpeakTo(playerID, text, addressed)
	} else {
		err = state.Speak(playerID, text)
	}
	if err != nil {
		return err
	}
	return saveHowlNightState(ctx, gameModel, state)
}

func mentionedPlayerID(state *table.Game, speakerID, text string) string {
	lowered := strings.ToLower(text)
	bestID := ""
	bestIndex := -1
	for _, player := range state.Players {
		if player.ID == speakerID || strings.TrimSpace(player.Name) == "" {
			continue
		}
		name := strings.ToLower(strings.TrimSpace(player.Name))
		index := strings.Index(lowered, name)
		if index < 0 {
			continue
		}
		if bestIndex < 0 || index < bestIndex {
			bestID = player.ID
			bestIndex = index
		}
	}
	return bestID
}

func OpenHowlNightCharge(ctx context.Context, gameModel *models.Game, accuserID, accusedID string) error {
	state, err := LoadHowlNightGame(ctx, gameModel)
	if err != nil {
		return err
	}
	if err := state.OpenCharge(ctx, accuserID, accusedID); err != nil {
		return err
	}
	return saveHowlNightState(ctx, gameModel, state)
}

func DefendHowlNightCharge(ctx context.Context, gameModel *models.Game, playerID, text string) error {
	state, err := LoadHowlNightGame(ctx, gameModel)
	if err != nil {
		return err
	}
	if err := state.DefendCharge(ctx, playerID, text); err != nil {
		return err
	}
	return saveHowlNightState(ctx, gameModel, state)
}

func SkipHowlNightDefense(ctx context.Context, gameModel *models.Game, playerID string) error {
	state, err := LoadHowlNightGame(ctx, gameModel)
	if err != nil {
		return err
	}
	if err := state.PassDefense(playerID); err != nil {
		return err
	}
	return saveHowlNightState(ctx, gameModel, state)
}

func CastHowlNightVote(ctx context.Context, gameModel *models.Game, voterID string, yes bool) error {
	state, err := LoadHowlNightGame(ctx, gameModel)
	if err != nil {
		return err
	}
	if err := state.CastVote(ctx, voterID, yes); err != nil {
		return err
	}
	return saveHowlNightState(ctx, gameModel, state)
}

func ResolveHowlNightCharge(ctx context.Context, gameModel *models.Game) (table.ChargeResult, error) {
	state, err := LoadHowlNightGame(ctx, gameModel)
	if err != nil {
		return table.ChargeResult{}, err
	}
	result, err := state.ResolveCharge(ctx)
	if err != nil {
		return table.ChargeResult{}, err
	}
	if err := saveHowlNightState(ctx, gameModel, state); err != nil {
		return table.ChargeResult{}, err
	}
	return result, nil
}

func ResolveHowlNightHunterShot(ctx context.Context, gameModel *models.Game, targetID string) error {
	state, err := LoadHowlNightGame(ctx, gameModel)
	if err != nil {
		return err
	}
	if err := state.ResolveHunterShot(ctx, targetID); err != nil {
		return err
	}
	return saveHowlNightState(ctx, gameModel, state)
}

func saveHowlNightState(ctx context.Context, gameModel *models.Game, state *table.Game) error {
	oldPhase := gameModel.Phase
	oldStatus := gameModel.Status
	raw, err := json.Marshal(state.Snapshot())
	if err != nil {
		return err
	}
	var values map[string]any
	if err := json.Unmarshal(raw, &values); err != nil {
		return err
	}
	jsonState := db.NewJSON(values)
	gameModel.DayState = &jsonState
	gameModel.Status = models.StatusRunning
	if state.Status == table.StatusFinished {
		gameModel.Status = models.StatusFinished
	}
	gameModel.Phase = mapTablePhase(state.Phase)
	gameModel.Round = state.Night
	gameModel.DayNumber = state.Day
	gameModel.BanishmentUsedToday = state.BanishmentUsedToday
	gameModel.Winner = mapTableWinner(state.Winner)
	if err := syncPlayersFromState(ctx, gameModel.ID, state); err != nil {
		return err
	}
	if err := model.Save(ctx, gameModel); err != nil {
		return err
	}
	syncHowlGameEvents(ctx, gameModel, state)
	if oldPhase != gameModel.Phase || oldStatus != gameModel.Status {
		if err := event.Dispatch(ctx, events.GamePhaseChanged{
			GameID:      gameModel.ID,
			Phase:       string(gameModel.Phase),
			Round:       gameModel.Round,
			Description: gameModel.Phase.Description(),
		}); err != nil {
			slog.WarnContext(ctx, "howl phase broadcast failed", "game_id", gameModel.ID, "error", err)
		}
	}
	if state.Status == table.StatusFinished && oldStatus != models.StatusFinished {
		message := "The village wins."
		if state.Winner == settings.TeamPack {
			message = "The Pack wins."
		}
		if err := event.Dispatch(ctx, events.GameEnded{
			GameID:  gameModel.ID,
			Winner:  string(state.Winner),
			Message: message,
		}); err != nil {
			slog.WarnContext(ctx, "howl game end broadcast failed", "game_id", gameModel.ID, "error", err)
		}
	}
	return nil
}

func syncHowlGameEvents(ctx context.Context, gameModel *models.Game, state *table.Game) {
	existing, err := model.Query[models.GameEvent]().
		WhereEq("game_id", gameModel.ID).
		OrderBy("id").
		Get(ctx)
	if err != nil {
		slog.WarnContext(ctx, "howl event sync load failed", "game_id", gameModel.ID, "error", err)
		return
	}
	if len(existing) >= len(state.Events) {
		return
	}
	for _, ev := range state.Events[len(existing):] {
		data := map[string]any{}
		if ev.Message != "" {
			data["message"] = ev.Message
		}
		for key, value := range ev.Data {
			data[key] = value
		}
		data["howl_sequence"] = ev.Sequence
		jsonData := db.NewJSON(data)
		modelEvent := models.GameEvent{
			GameID:   gameModel.ID,
			Round:    ev.Night,
			Phase:    string(ev.Phase),
			Type:     ev.Type,
			Data:     &jsonData,
			IsPublic: true,
		}
		if ev.ActorID != "" {
			actorID := ev.ActorID
			modelEvent.ActorPlayerID = &actorID
		}
		if ev.TargetID != "" {
			targetID := ev.TargetID
			modelEvent.TargetPlayerID = &targetID
		}
		if err := model.Create(ctx, &modelEvent); err != nil {
			slog.WarnContext(ctx, "howl event persist failed", "game_id", gameModel.ID, "error", err)
			return
		}
		attachHowlEventAudio(ctx, gameModel, &modelEvent, ev)
		if err := event.Dispatch(ctx, events.PlayerActed{GameID: gameModel.ID, Event: modelEvent.ToData()}); err != nil {
			slog.WarnContext(ctx, "howl event broadcast failed", "game_id", gameModel.ID, "error", err)
		}
	}
}

func attachHowlEventAudio(ctx context.Context, gameModel *models.Game, eventModel *models.GameEvent, ev table.Event) {
	message := strings.TrimSpace(ev.Message)
	if message == "" || config.From(ctx).App.Env == config.Testing {
		return
	}
	voice := ensureHowlVoices(ctx, gameModel)
	if voice == nil || !voice.IsAvailable(ctx) {
		return
	}
	audioCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	var audioURL *string
	switch {
	case ev.ActorID != "" && (ev.Type == "discussion" || ev.Type == "defense" || ev.Type == "post_game"):
		player, err := model.Find[models.Player](audioCtx, ev.ActorID)
		if err != nil {
			slog.WarnContext(audioCtx, "howl event actor missing for audio", "game_id", gameModel.ID, "actor_id", ev.ActorID, "error", err)
			return
		}
		result, err := voice.GenerateSpeech(audioCtx, &player, message, eventModel.ID)
		if err != nil {
			slog.WarnContext(audioCtx, "howl speech tts failed", "game_id", gameModel.ID, "event_id", eventModel.ID, "error", err)
			return
		}
		if result != nil {
			audioURL = &result.URL
		}
	case isHowlNarratedEvent(ev.Type):
		if gameModel.KeeperMode != string(models.KeeperModeAI) {
			return
		}
		result, err := voice.GenerateNarrationSpeech(audioCtx, gameModel, message, fmt.Sprintf("narrator-howl-%d.mp3", ev.Sequence))
		if err != nil {
			slog.WarnContext(audioCtx, "howl narration tts failed", "game_id", gameModel.ID, "event_id", eventModel.ID, "error", err)
			return
		}
		if result != nil {
			audioURL = &result.URL
		}
	}
	if audioURL == nil {
		return
	}
	eventModel.AudioURL = audioURL
	if err := model.Save(audioCtx, eventModel); err != nil {
		slog.WarnContext(audioCtx, "howl event audio save failed", "game_id", gameModel.ID, "event_id", eventModel.ID, "error", err)
	}
}

func ensureHowlVoices(ctx context.Context, gameModel *models.Game) *game.VoiceService {
	voice := game.NewEngine().Voice
	if !voice.IsAvailable(ctx) {
		return nil
	}
	players, err := model.Query[models.Player]().WhereEq("game_id", gameModel.ID).Get(ctx)
	if err != nil {
		return voice
	}
	for _, player := range players {
		if player.Controller == models.PlayerControllerAI && (player.Voice == nil || *player.Voice == "") {
			if err := voice.AssignVoices(ctx, gameModel); err != nil {
				slog.WarnContext(ctx, "howl voice assignment failed", "game_id", gameModel.ID, "error", err)
			}
			break
		}
	}
	return voice
}

func isHowlNarratedEvent(eventType string) bool {
	switch eventType {
	case "night_started", "day_started", "no_death", "death", "banishment", "dying_shot", "saint_banished", "game_end":
		return true
	default:
		return false
	}
}

func syncPlayersFromState(ctx context.Context, gameID string, state *table.Game) error {
	players, err := model.Query[models.Player]().WhereEq("game_id", gameID).Get(ctx)
	if err != nil {
		return err
	}
	byID := make(map[string]*models.Player, len(players))
	for i := range players {
		byID[players[i].ID] = &players[i]
	}
	for _, tablePlayer := range state.Players {
		player := byID[tablePlayer.ID]
		if player == nil {
			continue
		}
		role := models.GameRole(string(tablePlayer.Role))
		player.Role = &role
		if tablePlayer.PerceivedRole != "" {
			perceived := string(tablePlayer.PerceivedRole)
			player.PerceivedRole = &perceived
		} else {
			player.PerceivedRole = nil
		}
		player.IsAlive = tablePlayer.Alive
		player.FinalVoteUsed = tablePlayer.FinalVoteUsed
		player.ChargesUsedToday = tablePlayer.ChargesUsedToday
		if err := model.Save(ctx, player); err != nil {
			return err
		}
	}
	return nil
}

func mapTablePhase(phase table.Phase) models.GamePhase {
	switch phase {
	case table.PhaseNight:
		return models.PhaseNight
	case table.PhaseDawn:
		return models.PhaseDawn
	case table.PhaseDay:
		return models.PhaseDayDiscussion
	case table.PhaseDusk:
		return models.PhaseDusk
	default:
		return models.PhaseGameOver
	}
}

func mapTableWinner(winner settings.Team) *models.GameTeam {
	switch winner {
	case settings.TeamVillage:
		team := models.TeamVillage
		return &team
	case settings.TeamPack:
		team := models.TeamWerewolves
		return &team
	default:
		return nil
	}
}

func HowlNightKeeperSpeak(ctx context.Context, gameModel *models.Game, text string) error {
	state, err := LoadHowlNightGame(ctx, gameModel)
	if err != nil {
		return err
	}
	if err := state.KeeperSpeak(text); err != nil {
		return err
	}
	return saveHowlNightState(ctx, gameModel, state)
}
