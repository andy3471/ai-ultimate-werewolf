package gamereadies

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type ReadyRequest struct {
	Ready bool `json:"ready"`
}

func Store(r *web.Request) *web.Response {
	gameModel, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}
	if gameModel.Status != models.StatusPending || gameModel.Phase != models.PhaseLobby {
		return web.Invalid("seat", "This game is no longer in the lobby.")
	}

	form, err := r.Bind[ReadyRequest]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)

	seat, err := model.Query[models.Player]().
		WhereEq("game_id", gameModel.ID).
		WhereEq("user_id", user.ID).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Invalid("seat", "Claim a human seat before readying up.")
		}
		return web.Fail(err)
	}

	now := date.Now(r).UTC()
	var readyAt any
	if form.Ready {
		readyAt = now
	}
	_, err = db.Table("players").
		WhereEq("id", seat.ID).
		Update(r, db.Values{
			"ready_at":   readyAt,
			"updated_at": now,
		})
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
