package rules

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

func Show(*web.Request) *web.Response {
	return inertia.Render("Rules")
}
