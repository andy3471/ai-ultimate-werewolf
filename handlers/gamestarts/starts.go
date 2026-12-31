package gamestarts

import (
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/actions"
	"app/game"
	"app/handlers/games"
	"app/jobs"
	"app/models"
	"app/settings"
)

func Store(r *web.Request) *web.Response {
	gameModel, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.StartGame(&gameModel)); err != nil {
		return web.Fail(err)
	}
	if gameModel.Status.IsTerminal() {
		return web.Back().With("error", "Game has already ended.")
	}
	if gameModel.AutoFillAI {
		if err := fillOpenSeats(r, &gameModel); err != nil {
			return web.Invalid("players", err.Error())
		}
	}
	loaded, err := game.Load(r, gameModel.ID)
	if err != nil {
		return web.Fail(err)
	}
	for _, player := range loaded.Players {
		if !player.IsHuman() {
			continue
		}
		if player.UserID == nil {
			return web.Invalid("players", "All human seats must be claimed before starting.")
		}
		if player.ReadyAt == nil {
			return web.Invalid("players", "All human players must be ready before starting.")
		}
	}

	if err := game.MarkGameViewer(r, gameModel.ID); err != nil {
		return web.Fail(err)
	}

	if gameModel.SettingID == settings.StarterWerewolvesID {
		if _, err := actions.StartHowlNightGame(r, &gameModel); err != nil {
			return web.Invalid("setup", err.Error())
		}
		return web.Back()
	}

	if _, err := queue.Dispatch(r, jobs.RunGame{GameID: gameModel.ID}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func fillOpenSeats(r *web.Request, gameModel *models.Game) error {
	players, err := model.Query[models.Player]().
		WhereEq("game_id", gameModel.ID).
		OrderBy("order").
		Get(r)
	if err != nil {
		return err
	}
	needsAI := false
	for _, player := range players {
		if player.IsHuman() && player.UserID == nil {
			needsAI = true
			break
		}
	}
	if needsAI {
		provider, modelID, personality, ok := games.DefaultAIProfile(r)
		if !ok {
			return fmt.Errorf("add an AI provider key to fill open seats with AI")
		}
		names := make([]string, 0, len(players))
		for _, player := range players {
			if player.UserID != nil {
				names = append(names, player.Name)
			}
		}
		for i := range players {
			player := &players[i]
			if !player.IsHuman() || player.UserID != nil {
				continue
			}
			player.Controller = models.PlayerControllerAI
			player.Name = models.NextPlayerName(names)
			names = append(names, player.Name)
			player.Provider = provider
			player.ModelName = modelID
			player.Personality = personality
			if err := model.Save(r, player); err != nil {
				return err
			}
		}
	}
	if gameModel.KeeperUserID == nil {
		gameModel.KeeperMode = string(models.KeeperModeAI)
	} else {
		gameModel.KeeperMode = string(models.KeeperModeHuman)
	}
	if err := model.Save(r, gameModel); err != nil {
		return err
	}
	return nil
}
