package bootstrap

import (
	"testing"

	"go.laravel.com/config"
)

func TestLegacyPostgresEnvironmentBuildsDatabaseURL(t *testing.T) {
	env := config.NewEnv(map[string]string{
		"DB_CONNECTION": "pgsql",
		"DB_HOST":       "db.internal",
		"DB_PORT":       "5432",
		"DB_DATABASE":   "werewolf",
		"DB_USERNAME":   "app",
		"DB_PASSWORD":   "p@ss/word",
		"DB_SSLMODE":    "require",
	})

	got := legacyDatabaseURL(env)
	want := "postgres://app:p%40ss%2Fword@db.internal:5432/werewolf?sslmode=require"
	if got != want {
		t.Fatalf("legacyDatabaseURL() = %q, want %q", got, want)
	}
}

func TestLegacySQLiteEnvironmentUsesDatabasePath(t *testing.T) {
	env := config.NewEnv(map[string]string{
		"DB_CONNECTION": "sqlite",
		"DB_DATABASE":   "/var/data/werewolf.sqlite",
	})

	got := legacyDatabaseURL(env)
	want := "sqlite:///var/data/werewolf.sqlite"
	if got != want {
		t.Fatalf("legacyDatabaseURL() = %q, want %q", got, want)
	}
}

func TestLegacyDatabaseURLPrefersDBURL(t *testing.T) {
	env := config.NewEnv(map[string]string{
		"DB_CONNECTION": "pgsql",
		"DB_HOST":       "ignored",
		"DB_URL":        "postgres://app:secret@primary.internal/db",
	})

	if got, want := legacyDatabaseURL(env), "postgres://app:secret@primary.internal/db"; got != want {
		t.Fatalf("legacyDatabaseURL() = %q, want %q", got, want)
	}
}

func TestNormalizeLogChannelsHandlesLegacyLaravelChannels(t *testing.T) {
	cases := map[string]string{
		"stack":       "stderr",
		"single":      "stderr",
		"daily":       "daily",
		"stderr":      "stderr",
		"stack,daily": "stderr,daily",
		"emergency":   "stderr",
		"unknown":     "stderr",
	}
	for input, want := range cases {
		if got := normalizeLogChannels(input); got != want {
			t.Errorf("normalizeLogChannels(%q) = %q, want %q", input, got, want)
		}
	}
}
