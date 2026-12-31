package feature_test

import (
	"path/filepath"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	"app/bootstrap"
	"app/models"
)

func TestMigrationsUpgradeLegacyPHPDatabase(t *testing.T) {
	path := filepath.Join(t.TempDir(), "legacy.sqlite")
	client := laraveltest.New(t, bootstrap.Options(), laraveltest.Env(map[string]string{
		"APP_ENV":              "testing",
		"APP_DEBUG":            "true",
		"DATABASE_URL":         "sqlite://" + path,
		"BCRYPT_ROUNDS":        "4",
		"BROADCAST_CONNECTION": "discard",
		"CACHE_STORE":          "memory",
		"FEATURE_STORE":        "memory",
		"INERTIA_SSR":          "false",
		"MAIL_MAILER":          "log",
		"OTEL_SDK_DISABLED":    "true",
		"QUEUE_CONNECTION":     "sync",
		"SESSION_DRIVER":       "memory",
		"WORKFLOW_STORE":       "memory",
	}))
	ctx := client.Context()

	legacy := []string{
		`create table users (id varchar(36) primary key, name varchar(255), email varchar(255) unique, email_verified_at timestamp null, password varchar(255), remember_token varchar(100) null, created_at timestamp null, updated_at timestamp null, two_factor_secret text null, two_factor_recovery_codes text null, two_factor_confirmed_at timestamp null)`,
		`create table password_reset_tokens (email varchar(255) primary key, token varchar(255), created_at timestamp null)`,
		`create table sessions (id varchar(255) primary key, user_id varchar(36) null, ip_address varchar(45) null, user_agent text null, payload text, last_activity integer)`,
		`create table cache ("key" varchar(255) primary key, value text, expiration integer)`,
		`create table cache_locks ("key" varchar(255) primary key, owner varchar(255), expiration integer)`,
		`create table jobs (id integer primary key autoincrement, queue varchar(255), payload text, attempts integer, reserved_at integer null, available_at integer, created_at integer)`,
		`create table job_batches (id varchar(255) primary key, name varchar(255), total_jobs integer, pending_jobs integer, failed_jobs integer, failed_job_ids text, options text null, cancelled_at integer null, created_at integer, finished_at integer null)`,
		`create table failed_jobs (id integer primary key autoincrement, uuid varchar(255) unique, connection text, queue text, payload text, exception text, failed_at timestamp default current_timestamp)`,
		`create table games (id varchar(36) primary key, user_id varchar(36), status varchar(255) default 'pending', phase varchar(255) default 'lobby', round integer default 0, phase_step integer default 0, winner varchar(255) null, role_distribution json null, created_at timestamp null, updated_at timestamp null)`,
		`create table players (id varchar(36) primary key, game_id varchar(36), name varchar(255), provider varchar(255), model varchar(255), role varchar(255) null, is_alive boolean default 1, personality text, "order" integer default 0, voice varchar(255) null, created_at timestamp null, updated_at timestamp null)`,
		`create table game_events (id varchar(36) primary key, game_id varchar(36), round integer, phase varchar(255), type varchar(255), actor_player_id varchar(36) null, target_player_id varchar(36) null, data json null, is_public boolean default 1, audio_url varchar(255) null, created_at timestamp null, updated_at timestamp null)`,
		`insert into users (id, name, email, email_verified_at, password, created_at, updated_at) values ('01a2c767-39a1-7a18-8b8c-6cb1b98b4b7c', 'Legacy User', 'legacy@example.com', '2026-01-01 00:00:00', 'hash', '2026-01-01 00:00:00', '2026-01-01 00:00:00')`,
		`insert into games (id, user_id, status, phase, round, phase_step, created_at, updated_at) values ('game-1', '01a2c767-39a1-7a18-8b8c-6cb1b98b4b7c', 'running', 'day_discussion', 2, 3, '2026-01-01 00:00:00', '2026-01-01 00:00:00')`,
		`insert into players (id, game_id, name, provider, model, role, is_alive, personality, "order", created_at, updated_at) values ('player-1', 'game-1', 'Legacy Player', 'openai', 'gpt-4o', 'villager', 1, 'calm', 0, '2026-01-01 00:00:00', '2026-01-01 00:00:00')`,
		`insert into jobs (queue, payload, attempts, available_at, created_at) values ('default', '{}', 0, 1, 1)`,
		`insert into sessions (id, payload, last_activity) values ('old-session', '{}', 1)`,
		`insert into cache ("key", value, expiration) values ('old-cache', 'x', 1)`,
		`insert into failed_jobs (uuid, connection, queue, payload, exception) values ('old-failed', 'database', 'default', '{}', 'boom')`,
	}
	for _, statement := range legacy {
		if _, err := db.Exec(ctx, statement); err != nil {
			t.Fatalf("%v\n%s", err, statement)
		}
	}

	client.Command("migrate --force").AssertSuccessful()

	hasTwoFactor, err := schema.HasColumn(ctx, "users", "two_factor")
	if err != nil || !hasTwoFactor {
		t.Fatalf("users.two_factor missing: %v %v", hasTwoFactor, err)
	}
	user, err := model.Find[models.User](ctx, "01a2c767-39a1-7a18-8b8c-6cb1b98b4b7c")
	if err != nil || user.Email != "legacy@example.com" {
		t.Fatalf("legacy user lost: %+v %v", user, err)
	}
	game, err := model.Find[models.Game](ctx, "game-1")
	if err != nil {
		t.Fatalf("legacy game lost: %v", err)
	}
	if game.Status != models.StatusFailed {
		t.Fatalf("running legacy game status = %s, want failed", game.Status)
	}
	players, err := model.Query[models.Player]().WhereEq("game_id", "game-1").Get(ctx)
	if err != nil || len(players) != 1 {
		t.Fatalf("legacy players lost: %v %v", len(players), err)
	}
	if players[0].Controller != models.PlayerControllerAI {
		t.Fatalf("legacy player controller = %q, want ai", players[0].Controller)
	}
	for _, column := range []string{"controller", "user_id", "ready_at"} {
		hasColumn, err := schema.HasColumn(ctx, "players", column)
		if err != nil || !hasColumn {
			t.Fatalf("players.%s missing: %v %v", column, hasColumn, err)
		}
	}

	for _, table := range []string{"jobs", "failed_jobs", "sessions", "cache", "cache_locks"} {
		count, err := db.Table(table).Count(ctx)
		if err != nil {
			t.Fatalf("%s count: %v", table, err)
		}
		if count != 0 {
			t.Fatalf("%s should be cleared, got %d rows", table, count)
		}
	}
	hasJobID, err := schema.HasColumn(ctx, "failed_jobs", "job_id")
	if err != nil || !hasJobID {
		t.Fatalf("failed_jobs not rebuilt for Go queue: %v %v", hasJobID, err)
	}
}
