package settings

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type UpdateProfileRequest struct {
	Name  string `json:"name"`
	Email string `json:"email" transform:"lowercase"`
}

func (f *UpdateProfileRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
	)
}

func ProfileEdit(r *web.Request) *web.Response {
	return inertia.Render("settings/Profile", inertia.Props{
		"mustVerifyEmail": true,
		"status":          r.Session().Get("status"),
	})
}

func ProfileUpdate(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Validate[UpdateProfileRequest]()
	if err != nil {
		return web.Fail(err)
	}

	emailChanged := user.Email != form.Email
	if emailChanged {
		taken, err := model.Query[models.User]().WhereEq("email", form.Email).WhereNe("id", user.ID).Exists(r)
		if err != nil {
			return web.Fail(err)
		}
		if taken {
			return web.Invalid("email", "The email has already been taken.")
		}
	}
	values := db.Values{"name": form.Name, "email": form.Email}
	if emailChanged {
		values["email_verified_at"] = nil
	}
	if err := model.Update(r, user, values); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("profile.edit")
}

type DestroyProfileRequest struct {
	Password string `json:"password"`
}

func (f *DestroyProfileRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Password, rule.Required, auth.CurrentPassword),
	)
}

func ProfileDestroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if _, err := r.Validate[DestroyProfileRequest](); err != nil {
		return web.Fail(err)
	}

	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, user); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("home")
}

func PasswordEdit(r *web.Request) *web.Response {
	return inertia.Render("settings/Password")
}

type UpdatePasswordRequest struct {
	CurrentPassword      string `json:"current_password"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

func (f *UpdatePasswordRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required, auth.CurrentPassword),
		rule.Field(&f.Password, rule.Required, rule.Password, hash.Password, rule.Confirmed),
	)
}

func PasswordUpdate(r *web.Request) *web.Response {
	form, err := r.Validate[UpdatePasswordRequest]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func AppearanceEdit(r *web.Request) *web.Response {
	return inertia.Render("settings/Appearance")
}
