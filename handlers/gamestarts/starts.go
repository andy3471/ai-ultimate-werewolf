package gamestarts

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/web"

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
	if gameModel.Status == models.StatusFinished {
		return web.Back().With("error", "Game has already finished.")
	}

	if _, err := queue.Dispatch(r, jobs.RunGame{GameID: gameModel.ID}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
