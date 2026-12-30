package feature_test

import (
	"net/url"
	"testing"
	"time"

	"go.laravel.com/auth"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTwoFactorSettingsRequiresPasswordConfirmation(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/settings/two-factor").AssertRedirect("/user/confirm-password")

	client.ActingAs(&user).PasswordConfirmed().Get("/settings/two-factor").
		AssertOK().
		AssertInertia("settings/TwoFactor").
		AssertProp("twoFactorEnabled", false)
}

func TestTwoFactorSetupLoginAndDisable(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	setup := client.ActingAs(&user).PasswordConfirmed().WithoutRedirects().Post("/user/two-factor-authentication", nil)
	setup.AssertStatus(302)

	// QR code and setup key are available while setup is pending.
	client.ActingAs(&user).PasswordConfirmed().Get("/user/two-factor-secret-key").
		AssertOK().
		AssertJSONPathWhere("secretKey", func(s string) bool { return s != "" })
	client.ActingAs(&user).PasswordConfirmed().Get("/user/two-factor-qr-code").
		AssertOK().
		AssertJSONPathWhere("svg", func(s string) bool { return s != "" })

	code := setup.TwoFactorCode()
	client.From("/settings/two-factor").ActingAs(&user).PasswordConfirmed().
		Post("/user/confirmed-two-factor-authentication", url.Values{"code": {code}}).
		AssertRedirect("/settings/two-factor")

	refreshed := client.Find[models.User](user.ID)
	if !auth.HasTwoFactor(&refreshed) {
		t.Fatal("expected two-factor to be enabled")
	}

	client.ActingAs(&refreshed).PasswordConfirmed().Get("/user/two-factor-recovery-codes").
		AssertOK().
		AssertJSONCount("", 8)

	// A fresh browser must pass the two-factor challenge on login.
	browser := client.NewBrowser()
	browser.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/two-factor-challenge")
	browser.Get("/two-factor-challenge").AssertOK().AssertInertia("auth/TwoFactorChallenge")

	credentials := refreshed.TwoFactorCredentials()
	client.Travel(30 * time.Second)
	browser.Post("/two-factor-challenge", url.Values{"code": {credentials.CurrentCode(client.Context())}}).
		AssertRedirect("/games")

	// Disabling lets the user log in with only a password again.
	current := client.Find[models.User](user.ID)
	client.ActingAs(&current).PasswordConfirmed().WithoutRedirects().Delete("/user/two-factor-authentication").
		AssertStatus(302)
	client.Refresh(&current)
	if auth.HasTwoFactor(&current) {
		t.Fatal("expected two-factor to be disabled")
	}
}
