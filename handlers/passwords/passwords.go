package passwords

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type ForgotPasswordRequest struct {
	Email string `json:"email" transform:"lowercase"`
}

func (f *ForgotPasswordRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
	)
}

type ResetPasswordRequest struct {
	Token                string `json:"token"`
	Email                string `json:"email" transform:"lowercase"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

func (f *ResetPasswordRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Token, rule.Required),
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required, rule.Password, hash.Password, rule.Confirmed),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("auth/ForgotPassword", inertia.Props{
		"status": r.Session().Get("status"),
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ForgotPasswordRequest]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.SendResetLink[models.User](r, form.Email); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", "If an account matching your email exists, then an email with a reset link was sent to you.")
}

func ResetForm(r *web.Request) *web.Response {
	return inertia.Render("auth/ResetPassword", inertia.Props{
		"email": r.URL.Query().Get("email"),
		"token": r.PathValue("token"),
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[ResetPasswordRequest]()
	if err != nil {
		return web.Fail(err)
	}

	if _, err := auth.ResetPassword[models.User](r, form.Email, form.Token, form.Password); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("login").With("status", "Your password has been reset.")
}
