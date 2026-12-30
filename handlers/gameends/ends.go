package gameends

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	gameModel, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.EndGame(&gameModel)); err != nil {
		return web.Fail(err)
	}
	if gameModel.Status.IsTerminal() {
		return web.Back().With("error", "Game has already ended.")
	}
	if err := actions.EndGame(r, &gameModel); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
