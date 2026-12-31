package feature_test

import (
	"path/filepath"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/schema"

	"app/bootstrap"
)

func TestLegacyDatabaseVariablesCreateUsableSQLiteDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy-env.sqlite")
	client := laraveltest.New(t, bootstrap.Options(), laraveltest.Env(map[string]string{
		"APP_ENV":              "testing",
		"APP_DEBUG":            "true",
		"BCRYPT_ROUNDS":        "4",
		"BROADCAST_CONNECTION": "discard",
		"CACHE_STORE":          "memory",
		"DATABASE_URL":         "",
		"DB_CONNECTION":        "sqlite",
		"DB_DATABASE":          path,
		"FEATURE_STORE":        "memory",
		"INERTIA_SSR":          "false",
		"MAIL_MAILER":          "log",
		"OTEL_SDK_DISABLED":    "true",
		"QUEUE_CONNECTION":     "sync",
		"SESSION_DRIVER":       "memory",
		"WORKFLOW_STORE":       "memory",
	}))
	ctx := client.Context()

	client.Command("migrate --force").AssertSuccessful()

	hasUsers, err := schema.HasTable(ctx, "users")
	if err != nil || !hasUsers {
		t.Fatalf("users table missing in legacy-configured database: %v %v", hasUsers, err)
	}
}

func TestPusherEnvironmentIsExposedToBrowserAsReverbConfig(t *testing.T) {
	client := laraveltest.New(t, bootstrap.Options(), laraveltest.Env(map[string]string{
		"APP_ENV":              "testing",
		"APP_DEBUG":            "true",
		"BCRYPT_ROUNDS":        "4",
		"BROADCAST_CONNECTION": "pusher",
		"CACHE_STORE":          "memory",
		"DATABASE_URL":         "sqlite::memory:",
		"FEATURE_STORE":        "memory",
		"INERTIA_SSR":          "false",
		"MAIL_MAILER":          "log",
		"OTEL_SDK_DISABLED":    "true",
		"PUSHER_APP_ID":        "legacy-app",
		"PUSHER_APP_KEY":       "legacy-key",
		"PUSHER_APP_SECRET":    "legacy-secret",
		"PUSHER_HOST":          "ws.example.com",
		"PUSHER_PORT":          "443",
		"PUSHER_SCHEME":        "https",
		"QUEUE_CONNECTION":     "sync",
		"SESSION_DRIVER":       "memory",
		"WORKFLOW_STORE":       "memory",
	}))

	client.Command("migrate --force").AssertSuccessful()

	client.Get("/").
		AssertOK().
		AssertSee(`<meta name="reverb-key" content="legacy-key">`).
		AssertSee(`<meta name="reverb-host" content="ws.example.com">`).
		AssertSee(`<meta name="reverb-port" content="443">`).
		AssertSee(`<meta name="reverb-scheme" content="https">`)
}
