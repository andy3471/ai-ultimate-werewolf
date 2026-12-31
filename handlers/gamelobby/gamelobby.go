package gamelobby

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

const (
	minSeats = 5
	maxSeats = 12
)

func AddSeat(r *web.Request) *web.Response {
	gameModel, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ManageGame(&gameModel)); err != nil {
		return web.Fail(err)
	}
	if gameModel.Status != models.StatusPending || gameModel.Phase != models.PhaseLobby {
		return web.Invalid("seats", "Seats can only be changed in the lobby.")
	}
	players, err := model.Query[models.Player]().WhereEq("game_id", gameModel.ID).OrderBy("order").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(players) >= maxSeats {
		return web.Invalid("seats", "A game can have at most 12 seats.")
	}
	player := models.Player{GameID: gameModel.ID, Name: "Open seat", Controller: models.PlayerControllerHuman, Order: len(players), IsAlive: true}
	if err := model.Create(r, &player); err != nil {
		return web.Fail(err)
	}
	return web.Back()
}

func RemoveSeat(r *web.Request) *web.Response {
	gameModel, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ManageGame(&gameModel)); err != nil {
		return web.Fail(err)
	}
	if gameModel.Status != models.StatusPending || gameModel.Phase != models.PhaseLobby {
		return web.Invalid("seats", "Seats can only be changed in the lobby.")
	}
	players, err := model.Query[models.Player]().WhereEq("game_id", gameModel.ID).OrderBy("order").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(players) <= minSeats {
		return web.Invalid("seats", "A game needs at least 5 seats.")
	}
	var target *models.Player
	for i := range players {
		if players[i].ID == r.PathValue("player") {
			target = &players[i]
			break
		}
	}
	if target == nil {
		return web.Abort(404)
	}
	if target.Controller != models.PlayerControllerHuman || target.UserID != nil {
		return web.Invalid("seats", "Only unclaimed human seats can be removed.")
	}
	if err := model.Delete(r, target); err != nil {
		return web.Fail(err)
	}
	return web.Back()
}

func ClaimKeeper(r *web.Request) *web.Response {
	gameModel, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}
	if gameModel.Status != models.StatusPending || gameModel.Phase != models.PhaseLobby {
		return web.Invalid("keeper", "Keeper can only be claimed in the lobby.")
	}
	user := models.CurrentUser(r)
	seated, err := model.Query[models.Player]().WhereEq("game_id", gameModel.ID).WhereEq("user_id", user.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if seated {
		return web.Invalid("keeper", "Leave your player seat before claiming Keeper.")
	}
	if gameModel.KeeperUserID != nil && *gameModel.KeeperUserID != user.ID {
		return web.Invalid("keeper", "The Keeper seat is already claimed.")
	}
	gameModel.KeeperUserID = &user.ID
	gameModel.KeeperMode = string(models.KeeperModeHuman)
	if err := model.Save(r, &gameModel); err != nil {
		return web.Fail(err)
	}
	return web.Back()
}

func LeaveKeeper(r *web.Request) *web.Response {
	gameModel, err := model.FromRoute[models.Game](r)
	if err != nil {
		return web.Fail(err)
	}
	if gameModel.Status != models.StatusPending || gameModel.Phase != models.PhaseLobby {
		return web.Invalid("keeper", "Keeper can only be changed in the lobby.")
	}
	user := models.CurrentUser(r)
	if gameModel.KeeperUserID == nil || *gameModel.KeeperUserID != user.ID {
		return web.Invalid("keeper", "You do not hold the Keeper seat.")
	}
	gameModel.KeeperUserID = nil
	gameModel.KeeperMode = string(models.KeeperModeOpen)
	if err := model.Save(r, &gameModel); err != nil {
		return web.Fail(err)
	}
	return web.Back()
}
