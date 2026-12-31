package home

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/settings"
)

func Show(r *web.Request) *web.Response {
	stats, err := actions.LoadHomeStats(r)
	if err != nil {
		return web.Fail(err)
	}
	viewer := models.CurrentUser(r)
	liveGames, err := actions.GamesByStatus(r, viewer, string(models.StatusRunning), 4)
	if err != nil {
		return web.Fail(err)
	}
	recentGames, err := actions.GamesByStatus(r, viewer, string(models.StatusFinished), 6)
	if err != nil {
		return web.Fail(err)
	}
	joinableGames, err := actions.JoinableGames(r, viewer, 6)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Welcome", inertia.Props{
		"canRegister":   true,
		"stats":         stats,
		"liveGames":     liveGames,
		"recentGames":   recentGames,
		"joinableGames": joinableGames,
		"settings":      settings.AllPublic(),
	})
}
