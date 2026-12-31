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

func TestConfigureFilesystemsConfiguresPublicAndPrivateBuckets(t *testing.T) {
	env := config.NewEnv(map[string]string{
		"AWS_ACCESS_KEY_ID":                   "public-key",
		"AWS_SECRET_ACCESS_KEY":               "public-secret",
		"AWS_BUCKET":                          "public-bucket",
		"AWS_URL":                             "https://media.example.com",
		"AWS_ENDPOINT":                        "https://s3.example.com",
		"AWS_USE_PATH_STYLE_ENDPOINT":         "true",
		"AWS_PRIVATE_BUCKET":                  "private-bucket",
		"AWS_PRIVATE_ACCESS_KEY_ID":           "private-key",
		"AWS_PRIVATE_SECRET_ACCESS_KEY":       "private-secret",
		"AWS_PRIVATE_DEFAULT_REGION":          "eu-west-1",
		"AWS_PRIVATE_USE_PATH_STYLE_ENDPOINT": "true",
	})
	cfg := config.FromEnv(env)
	configureFilesystems(cfg, env)

	publicDisk, ok := cfg.Filesystems.Disks["public"].(config.S3Disk)
	if !ok {
		t.Fatalf("public disk = %T, want config.S3Disk", cfg.Filesystems.Disks["public"])
	}
	if publicDisk.Bucket != "public-bucket" || publicDisk.URL != "https://media.example.com" || !publicDisk.PathStyle {
		t.Fatalf("public disk = %+v", publicDisk)
	}
	if publicDisk.Credentials.AccessKeyID != "public-key" {
		t.Fatalf("public credentials = %+v", publicDisk.Credentials)
	}

	privateDisk, ok := cfg.Filesystems.Disks["private"].(config.S3Disk)
	if !ok {
		t.Fatalf("private disk = %T, want config.S3Disk", cfg.Filesystems.Disks["private"])
	}
	if privateDisk.Bucket != "private-bucket" || privateDisk.Region != "eu-west-1" || !privateDisk.PathStyle {
		t.Fatalf("private disk = %+v", privateDisk)
	}
	if privateDisk.Credentials.AccessKeyID != "private-key" {
		t.Fatalf("private credentials = %+v", privateDisk.Credentials)
	}
}

func TestConfigureFilesystemsUsesPrivateCredentialsFallback(t *testing.T) {
	env := config.NewEnv(map[string]string{
		"AWS_ACCESS_KEY_ID":     "shared-key",
		"AWS_SECRET_ACCESS_KEY": "shared-secret",
		"AWS_DEFAULT_REGION":    "us-east-1",
		"AWS_ENDPOINT":          "https://s3.example.com",
		"AWS_BUCKET":            "public-bucket",
		"AWS_URL":               "https://media.example.com",
		"AWS_PRIVATE_BUCKET":    "private-bucket",
	})
	cfg := config.FromEnv(env)
	configureFilesystems(cfg, env)

	privateDisk, ok := cfg.Filesystems.Disks["private"].(config.S3Disk)
	if !ok {
		t.Fatalf("private disk = %T, want config.S3Disk", cfg.Filesystems.Disks["private"])
	}
	if privateDisk.Credentials.AccessKeyID != "shared-key" || privateDisk.Region != "us-east-1" || privateDisk.Endpoint != "https://s3.example.com" {
		t.Fatalf("private disk did not inherit public AWS settings: %+v", privateDisk)
	}
}

func TestConfigureFilesystemsFallsBackToLocalDisks(t *testing.T) {
	env := config.NewEnv(map[string]string{})
	cfg := config.FromEnv(env)
	configureFilesystems(cfg, env)

	publicDisk, ok := cfg.Filesystems.Disks["public"].(config.LocalDisk)
	if !ok || !publicDisk.Public || publicDisk.Mount != "/storage" {
		t.Fatalf("public disk = %#v", cfg.Filesystems.Disks["public"])
	}
	privateDisk, ok := cfg.Filesystems.Disks["private"].(config.LocalDisk)
	if !ok || privateDisk.Root != "storage/app/private" {
		t.Fatalf("private disk = %#v", cfg.Filesystems.Disks["private"])
	}
}
