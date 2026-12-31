package feature_test

import (
	"crypto/sha1"
	"encoding/hex"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPublicPagesRender(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Welcome")
	client.Get("/rules").AssertOK().AssertInertia("Rules")
}

func TestLoginAndLogout(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Get("/login").AssertOK().AssertInertia("auth/Login")
	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/games").
		AssertAuthenticatedAs(&user)

	client.Post("/logout", nil).AssertRedirect("/").AssertGuest()
}

func TestLoginRejectsInvalidPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/login").
		Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}}).
		AssertRedirect("/login").
		AssertInvalid("email")

	client.Get("/games/create").AssertRedirect("/login")
}

func TestTwoFactorChallengeRedirectsWithoutPendingLogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/two-factor-challenge").AssertRedirect("/login")
}

func TestRegistrationPageAndCreate(t *testing.T) {
	client := tests.New(t)

	client.Get("/register").AssertOK().AssertInertia("auth/Register")
	client.Post("/register", url.Values{
		"name":                  {"Test User"},
		"email":                 {"test@example.com"},
		"password":              {"password"},
		"password_confirmation": {"password"},
	}).AssertRedirect("/games").AssertAuthenticated()

	client.AssertDatabaseHas("users", map[string]any{"email": "test@example.com"})
}

func TestPasswordResetFlow(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	mail := mailtest.New(client)

	client.Get("/forgot-password").AssertOK().AssertInertia("auth/ForgotPassword")
	client.From("/forgot-password").
		Post("/forgot-password", url.Values{"email": {user.Email}}).
		AssertRedirect("/forgot-password")

	mail.AssertQueued[auth.ResetPasswordEmail]()
}

func TestEmailVerification(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Get("/email/verify").AssertOK().AssertInertia("auth/VerifyEmail")

	sum := sha1.Sum([]byte(user.Email))
	link := client.TemporarySignedRoute("verification.verify", time.Hour, "id", user.ID, "hash", hex.EncodeToString(sum[:]))
	client.ActingAs(&user).Get(link).AssertRedirect("/games?verified=1")

	refreshed := client.Find[models.User](user.ID)
	if refreshed.EmailVerifiedAt == nil {
		t.Fatal("expected email to be verified")
	}
}

func TestPasswordConfirmationPage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Get("/user/confirm-password").AssertRedirect("/login")
	client.ActingAs(&user).Get("/user/confirm-password").AssertOK().AssertInertia("auth/ConfirmPassword")
}

func TestProfileSettings(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/settings/profile").AssertOK().AssertInertia("settings/Profile")
	client.ActingAs(&user).Patch("/settings/profile", url.Values{"name": {"Updated"}, "email": {"updated@example.com"}}).
		AssertRedirect("/settings/profile")

	updated := client.Find[models.User](user.ID)
	if updated.Name != "Updated" || updated.Email != "updated@example.com" {
		t.Fatalf("profile not updated: %+v", updated)
	}
	if updated.EmailVerifiedAt != nil {
		t.Fatal("expected email verification to be cleared")
	}
}

func TestProfileKeepsVerificationWhenEmailUnchanged(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Patch("/settings/profile", url.Values{"name": {"Updated"}, "email": {user.Email}}).
		AssertRedirect("/settings/profile")

	updated := client.Find[models.User](user.ID)
	if updated.EmailVerifiedAt == nil {
		t.Fatal("expected email verification to remain")
	}
}

func TestUserCanDeleteTheirAccount(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).DeleteJSON("/settings/profile", map[string]string{"password": "password"}).
		AssertRedirect("/")
	client.Get("/games/create").AssertRedirect("/login")
	client.AssertDatabaseMissing("users", map[string]any{"id": user.ID})
}

func TestPasswordUpdate(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/settings/password").AssertOK().AssertInertia("settings/Password")
	client.From("/settings/password").ActingAs(&user).Put("/settings/password", url.Values{
		"current_password":      {"password"},
		"password":              {"new-password"},
		"password_confirmation": {"new-password"},
	}).AssertRedirect("/settings/password")

	updated := client.Find[models.User](user.ID)
	if !hash.Check("new-password", updated.Password) {
		t.Fatal("expected password to be updated")
	}
}

func TestPasswordUpdateRequiresCorrectCurrentPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/settings/password").ActingAs(&user).Put("/settings/password", url.Values{
		"current_password":      {"wrong-password"},
		"password":              {"new-password"},
		"password_confirmation": {"new-password"},
	}).AssertRedirect("/settings/password").AssertInvalid("current_password")
}

func TestPasswordResetCompletesAndLogsIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	mail := mailtest.New(client)

	client.From("/forgot-password").Post("/forgot-password", url.Values{"email": {user.Email}})
	queued := mail.Queued[auth.ResetPasswordEmail]()
	if len(queued) != 1 {
		t.Fatalf("queued reset emails = %d", len(queued))
	}
	resetURL, err := url.Parse(queued[0].Mailable.URL)
	if err != nil {
		t.Fatal(err)
	}
	email := resetURL.Query().Get("email")
	token := strings.TrimPrefix(resetURL.Path, "/reset-password/")

	client.Get(resetURL.RequestURI()).AssertOK().AssertInertia("auth/ResetPassword").
		AssertProp("email", email).AssertProp("token", token)

	client.Post("/reset-password", url.Values{
		"token":                 {token},
		"email":                 {email},
		"password":              {"new-password"},
		"password_confirmation": {"new-password"},
	}).AssertRedirect("/login")

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"new-password"}}).
		AssertRedirect("/games").AssertAuthenticated()
}

func TestPasswordResetRejectsInvalidToken(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/reset-password/invalid").Post("/reset-password", url.Values{
		"token":                 {"invalid"},
		"email":                 {user.Email},
		"password":              {"new-password"},
		"password_confirmation": {"new-password"},
	}).AssertRedirect("/reset-password/invalid").AssertInvalid("email")
}

func TestVerificationNotification(t *testing.T) {
	client := tests.New(t)
	unverified := client.Create(factories.User.State(factories.Unverified))
	mail := mailtest.New(client)

	client.ActingAs(&unverified).Post("/email/verification-notification", nil).AssertRedirect("/")
	mail.AssertQueued[auth.VerificationEmail]()
}

func TestRegistrationBlocksEmailAliasDuplicates(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":                  {"First User"},
		"email":                 {"me.test+one@gmail.com"},
		"password":              {"password"},
		"password_confirmation": {"password"},
	}).AssertRedirect("/games")
	client.Post("/logout", nil).AssertRedirect("/")

	client.From("/register").Post("/register", url.Values{
		"name":                  {"Second User"},
		"email":                 {"metest@gmail.com"},
		"password":              {"password"},
		"password_confirmation": {"password"},
	}).AssertRedirect("/register").AssertInvalid("email")
}

func TestRegistrationRateLimitsPerNetwork(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"REGISTRATION_DAILY_LIMIT": "1",
	}))

	client.Post("/register", url.Values{
		"name":                  {"First User"},
		"email":                 {"first@example.com"},
		"password":              {"password"},
		"password_confirmation": {"password"},
	}).AssertRedirect("/games")
	client.Post("/logout", nil).AssertRedirect("/")

	client.From("/register").Post("/register", url.Values{
		"name":                  {"Second User"},
		"email":                 {"second@example.com"},
		"password":              {"password"},
		"password_confirmation": {"password"},
	}).AssertRedirect("/register").AssertInvalid("email")
}
