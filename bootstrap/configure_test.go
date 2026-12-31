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

func TestConfigureFilesystemsSelectsS3AudioDisk(t *testing.T) {
	env := config.NewEnv(map[string]string{
		"AWS_BUCKET":            "audio-bucket",
		"AWS_URL":               "https://media.example.com",
		"AWS_ACCESS_KEY_ID":     "key",
		"AWS_SECRET_ACCESS_KEY": "secret",
	})
	cfg := config.FromEnv(env)
	configureFilesystems(cfg, env)

	disk, ok := cfg.Filesystems.Disks["audio"].(config.S3Disk)
	if !ok {
		t.Fatalf("audio disk = %T, want config.S3Disk", cfg.Filesystems.Disks["audio"])
	}
	if disk.Bucket != "audio-bucket" || disk.URL != "https://media.example.com" {
		t.Fatalf("audio disk = %+v", disk)
	}
}

func TestConfigureFilesystemsFallsBackToPublicAudioDisk(t *testing.T) {
	env := config.NewEnv(map[string]string{})
	cfg := config.FromEnv(env)
	configureFilesystems(cfg, env)

	if _, ok := cfg.Filesystems.Disks["audio"]; ok {
		t.Fatal("expected audio disk to fall back to public without aliasing")
	}
}
