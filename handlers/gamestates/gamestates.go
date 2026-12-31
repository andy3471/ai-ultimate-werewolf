package gamestates

import (
	"net/http"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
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
	if err := actions.AdvanceAIKeeper(r, loaded); err != nil {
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

	data := loaded.ToDataFor(user)
	howlState, err := actions.HowlNightViewerState(r, loaded, user)
	if err != nil {
		return web.Fail(err)
	}
	if howlState != nil {
		data.HowlState = howlState
	}
	return web.JSON(data)
}
