package passwordconfirmations

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type ConfirmPasswordRequest struct {
	Password string `json:"password"`
}

func (f *ConfirmPasswordRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Password, rule.Required),
	)
}

func Create(*web.Request) *web.Response {
	return inertia.Render("auth/ConfirmPassword")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ConfirmPasswordRequest]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.ConfirmPassword(r, form.Password); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("games.index")
}

func Status(r *web.Request) *web.Response {
	return web.JSON(map[string]bool{"confirmed": true})
}
