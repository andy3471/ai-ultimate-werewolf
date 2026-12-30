package twofactor

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type ChallengeRequest struct {
	Code         string `json:"code"`
	RecoveryCode string `json:"recovery_code"`
}

func (f *ChallengeRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.When(f.RecoveryCode == "", rule.Required)),
		rule.Field(&f.RecoveryCode, rule.When(f.Code == "", rule.Required)),
	)
}

type ConfirmRequest struct {
	Code string `json:"code"`
}

func (f *ConfirmRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required),
	)
}

func ShowChallenge(r *web.Request) *web.Response {
	user, err := auth.ChallengedUser[models.User](r)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return web.RedirectRoute("login")
	}

	return inertia.Render("auth/TwoFactorChallenge")
}

func Challenge(r *web.Request) *web.Response {
	form, err := r.Validate[ChallengeRequest]()
	if err != nil {
		return web.Fail(err)
	}

	code := form.Code
	if code == "" {
		code = form.RecoveryCode
	}
	if err := auth.CompleteTwoFactorChallenge(r, code); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("games.index")
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	return inertia.Render("settings/TwoFactor", inertia.Props{
		"twoFactorEnabled":     auth.HasTwoFactor(user),
		"requiresConfirmation": true,
	})
}

func Enable(r *web.Request) *web.Response {
	if err := auth.EnableTwoFactor(r); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Confirm(r *web.Request) *web.Response {
	form, err := r.Validate[ConfirmRequest]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.ConfirmTwoFactor(r, form.Code); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Disable(r *web.Request) *web.Response {
	if err := auth.DisableTwoFactor(r); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func QrCode(r *web.Request) *web.Response {
	pending, err := auth.PendingTwoFactorSetup(r)
	if err != nil {
		return web.Fail(err)
	}
	if pending == nil {
		return web.Abort(http.StatusNotFound)
	}

	svg, err := pending.QRCodeSVG()
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]string{
		"svg": svg,
		"url": pending.OTPAuthURL(),
	})
}

func SecretKey(r *web.Request) *web.Response {
	pending, err := auth.PendingTwoFactorSetup(r)
	if err != nil {
		return web.Fail(err)
	}
	if pending == nil {
		return web.Abort(http.StatusNotFound)
	}

	return web.JSON(map[string]string{"secretKey": pending.Secret()})
}

func RecoveryCodes(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	credentials := user.TwoFactorCredentials()
	if credentials == nil {
		return web.JSON([]string{})
	}

	return web.JSON(credentials.RecoveryCodes())
}

func RegenerateRecoveryCodes(r *web.Request) *web.Response {
	if err := auth.RegenerateRecoveryCodes(r); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
