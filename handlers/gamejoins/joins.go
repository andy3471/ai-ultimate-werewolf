package gamejoins

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/support/gameaccess"
)

var (
	errNoOpenSeat = errors.New("no open human seat")
	errSeatTaken  = errors.New("human seat was claimed")
)

type SeatRequest struct {
	SeatID string `json:"seat_id"`
}

func Store(r *web.Request) *web.Response {
	gameModel, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}
	if gameModel.Status != models.StatusPending || gameModel.Phase != models.PhaseLobby {
		return web.Invalid("seat", "This game is no longer accepting players.")
	}
	user := models.CurrentUser(r)
	canJoin, err := gameaccess.CanJoin(r, &gameModel, user)
	if err != nil {
		return web.Fail(err)
	}
	if !canJoin {
		return web.Abort(http.StatusNotFound)
	}
	form, bindErr := r.Bind[SeatRequest]()
	if bindErr != nil {
		form = SeatRequest{}
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		seated, err := model.Query[models.Player]().
			WhereEq("game_id", gameModel.ID).
			WhereEq("user_id", user.ID).
			Exists(ctx)
		if err != nil {
			return err
		}
		if seated {
			return nil
		}

		query := model.Query[models.Player]().
			WhereEq("game_id", gameModel.ID).
			WhereEq("controller", string(models.PlayerControllerHuman)).
			WhereNull("user_id")
		if form.SeatID != "" {
			query = query.WhereEq("id", form.SeatID)
		}
		seat, err := query.OrderBy("order").First(ctx)
		if err != nil {
			if db.IsNotFound(err) {
				return errNoOpenSeat
			}
			return err
		}

		now := date.Now(ctx).UTC()
		rows, err := db.Table("players").
			WhereEq("id", seat.ID).
			WhereNull("user_id").
			Update(ctx, db.Values{
				"user_id":    user.ID,
				"name":       displayName(user.Name),
				"ready_at":   nil,
				"updated_at": now,
			})
		if err != nil {
			return err
		}
		if rows != 1 {
			return errSeatTaken
		}

		return nil
	})
	if errors.Is(err, errNoOpenSeat) || errors.Is(err, errSeatTaken) {
		return web.Invalid("seat", "All human seats have just been claimed. Try another seat or wait for one to open.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	gameModel, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}
	if gameModel.Status != models.StatusPending || gameModel.Phase != models.PhaseLobby {
		return web.Invalid("seat", "You cannot leave a seat after the game has started.")
	}
	user := models.CurrentUser(r)

	seat, err := model.Query[models.Player]().
		WhereEq("game_id", gameModel.ID).
		WhereEq("user_id", user.ID).
		First(r)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Invalid("seat", "You do not have a seat in this lobby.")
		}
		return web.Fail(err)
	}

	now := date.Now(r).UTC()
	_, err = db.Table("players").
		WhereEq("id", seat.ID).
		Update(r, db.Values{
			"user_id":    nil,
			"name":       "Open seat",
			"ready_at":   nil,
			"updated_at": now,
		})
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func displayName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "Player"
	}
	runes := []rune(name)
	if len(runes) > 30 {
		name = string(runes[:30])
	}

	return name
}
