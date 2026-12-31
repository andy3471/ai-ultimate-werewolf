package gamestarts

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/actions"
	"app/game"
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
