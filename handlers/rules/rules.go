package rules

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/settings"
)

func Show(*web.Request) *web.Response {
	return inertia.Render("Rules", inertia.Props{"settings": settings.AllPublic()})
}
