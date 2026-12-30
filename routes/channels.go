package routes

import (
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/models"
)

func Channels(channel *routing.Channels) {
	channel.Private("App.Models.User.{id}", func(r *web.Request, user *models.User) (bool, error) {
		return user.ID == r.PathValue("id"), nil
	})

	channel.Private("game.{gameId}", func(_ *web.Request, _ *models.User) (bool, error) {
		return true, nil
	})
}
