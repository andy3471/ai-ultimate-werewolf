package registrations

import (
	"fmt"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/event"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type RegisterRequest struct {
	Name                 string `json:"name"`
	Email                string `json:"email" transform:"lowercase"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

func (f *RegisterRequest) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Password, hash.Password, rule.Confirmed),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("auth/Register")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[RegisterRequest]()
	if err != nil {
		return web.Fail(err)
	}

	registered, err := emailAlreadyRegistered(r, form.Email)
	if err != nil {
		return web.Fail(err)
	}
	if registered {
		return web.Invalid("email", "An account with this email address already exists.")
	}

	limit := services.From(r).RegistrationDailyLimit
	if limit > 0 {
		if _, err := rate.Attempt(r, fmt.Sprintf("register:%s", r.IP()), rate.PerDay(limit)); err != nil {
			return web.Invalid("email", "Too many accounts have been created from this network today. Please try again tomorrow.")
		}
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Email: form.Email, Password: hashed}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	if err := event.Dispatch(r, auth.Registered[models.User]{User: user}); err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("games.index")
}

func emailAlreadyRegistered(r *web.Request, email string) (bool, error) {
	emails, err := model.Query[models.User]().Pluck[string](r, "email")
	if err != nil {
		return false, err
	}

	canonical := canonicalEmail(email)
	for _, existing := range emails {
		if canonicalEmail(existing) == canonical {
			return true, nil
		}
	}

	return false, nil
}

func canonicalEmail(email string) string {
	local, domain, ok := strings.Cut(strings.ToLower(strings.TrimSpace(email)), "@")
	if !ok {
		return strings.ToLower(strings.TrimSpace(email))
	}
	if i := strings.Index(local, "+"); i > 0 {
		local = local[:i]
	}
	if domain == "googlemail.com" {
		domain = "gmail.com"
	}
	if domain == "gmail.com" {
		local = strings.ReplaceAll(local, ".", "")
	}

	return local + "@" + domain
}
