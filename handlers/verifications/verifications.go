package verifications

import (
	"net/url"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

func Notice(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user != nil && user.HasVerifiedEmail() {
		return web.RedirectRoute("games.index")
	}

	return inertia.Render("auth/VerifyEmail", inertia.Props{
		"status": r.Session().Get("status"),
	})
}

func Verify(r *web.Request) *web.Response {
	if _, err := auth.VerifyEmail[models.User](r); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("games.index").WithQuery(url.Values{"verified": {"1"}})
}

func Send(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user != nil && user.HasVerifiedEmail() {
		return web.RedirectRoute("games.index")
	}

	if err := auth.SendVerificationLink[models.User](r, user); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", "verification-link-sent")
}
