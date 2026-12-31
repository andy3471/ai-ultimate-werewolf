package gamestarts

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/game"
	"app/jobs"
	"app/models"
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
	if loaded.HasHumanPlayers() {
		return web.Invalid("players", "Human-seat games are not playable yet.")
	}

	if err := game.MarkGameViewer(r, gameModel.ID); err != nil {
		return web.Fail(err)
	}

	if _, err := queue.Dispatch(r, jobs.RunGame{GameID: gameModel.ID}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
