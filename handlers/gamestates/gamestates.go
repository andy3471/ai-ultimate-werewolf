package gamestates

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/game"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	gameModel, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}

	loaded, err := game.Load(r, gameModel.ID)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(loaded.ToDataFor(models.CurrentUser(r)))
}
