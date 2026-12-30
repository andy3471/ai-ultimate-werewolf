package appearances

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Edit(r *web.Request) *web.Response {
	return inertia.Render("settings/Appearance")
}
