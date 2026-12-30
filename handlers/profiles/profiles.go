package profiles

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type UpdateRequest struct {
	Name  string `json:"name"`
	Email string `json:"email" transform:"lowercase"`
}

func (f *UpdateRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
	)
}

func Edit(r *web.Request) *web.Response {
	return inertia.Render("settings/Profile", inertia.Props{
		"mustVerifyEmail": true,
		"status":          r.Session().Get("status"),
	})
}

func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	form, err := r.Validate[UpdateRequest]()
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

type DestroyRequest struct {
	Password string `json:"password"`
}

func (f *DestroyRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Password, rule.Required, auth.CurrentPassword),
	)
}

func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if _, err := r.Validate[DestroyRequest](); err != nil {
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
