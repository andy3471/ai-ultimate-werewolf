package gamestates

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/game"
	"app/models"
	"app/support/gameaccess"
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
	user := models.CurrentUser(r)
	canView, err := gameaccess.CanView(r, loaded, user)
	if err != nil {
		return web.Fail(err)
	}
	if !canView {
		return web.Abort(http.StatusNotFound)
	}

	return web.JSON(loaded.ToDataFor(user))
}
