package actions

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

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
	if gameModel.KeeperMode == string(models.KeeperModeAI) {
		if err := autoAdvanceAIKeeper(ctx, gameModel); err != nil {
			return nil, err
		}
		state, err = LoadHowlNightGame(ctx, gameModel)
		if err != nil {
			return nil, err
		}
	}
	return state, nil
}

func AdvanceAIKeeper(ctx context.Context, gameModel *models.Game) error {
	if gameModel.SettingID != settings.StarterWerewolvesID ||
		gameModel.KeeperMode != string(models.KeeperModeAI) ||
		gameModel.DayState == nil ||
		gameModel.Status != models.StatusRunning {
		return nil
	}
	return autoAdvanceAIKeeper(ctx, gameModel)
}

func autoAdvanceAIKeeper(ctx context.Context, gameModel *models.Game) error {
	state, err := LoadHowlNightGame(ctx, gameModel)
	if err != nil {
		return err
	}
	if state.Status == table.StatusFinished || state.Phase != table.PhaseNight {
		return nil
	}
	for {
		prompt := state.CurrentNightPrompt()
		if prompt == nil {
			break
		}
		var actor *table.Player
		for _, player := range state.Players {
			if player.ID == prompt.PlayerID {
				actor = player
				break
			}
		}
		if actor != nil && actor.Controller == table.ControllerHuman {
			return saveHowlNightState(ctx, gameModel, state)
		}
		if len(prompt.TargetIDs) > 0 {
			if err := state.SubmitNightAction(prompt.PlayerID, prompt.TargetIDs[0]); err != nil {
				return err
			}
		} else if prompt.CanSkip {
			if err := state.SkipNightAction(prompt.PlayerID); err != nil {
				return err
			}
		} else {
			break
		}
	}
	if !state.NightReady() {
		return saveHowlNightState(ctx, gameModel, state)
	}
	if _, err := state.ResolveNight(ctx); err != nil {
		return err
	}
	if state.Phase == table.PhaseDawn && state.PendingHunterID == "" && state.Status != table.StatusFinished {
		if err := state.StartDay(ctx); err != nil {
			return err
		}
	}
	return saveHowlNightState(ctx, gameModel, state)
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

func SubmitHowlNightAction(ctx context.Context, gameModel *models.Game, playerID, targetID string, skip bool) error {
	state, err := LoadHowlNightGame(ctx, gameModel)
	if err != nil {
		return err
	}
	if skip {
		err = state.SkipNightAction(playerID)
	} else {
		err = state.SubmitNightAction(playerID, targetID)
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
	if err := state.Speak(playerID, text); err != nil {
		return err
	}
	return saveHowlNightState(ctx, gameModel, state)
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
	return model.Save(ctx, gameModel)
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
