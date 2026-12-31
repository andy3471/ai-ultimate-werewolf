package tests

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":                      "testing",
			"AI_PROVIDER":                  "openai",
			"OPENAI_API_KEY":               "",
			"ANTHROPIC_API_KEY":            "",
			"GEMINI_API_KEY":               "",
			"ELEVENLABS_API_KEY":           "",
			"APP_DEBUG":                    "true",
			"DATABASE_URL":                 "sqlite::memory:",
			"BCRYPT_ROUNDS":                "4",
			"BROADCAST_CONNECTION":         "discard",
			"CACHE_STORE":                  "memory",
			"FEATURE_STORE":                "memory",
			"GAME_AUTO_PAUSE":              "false",
			"HUMAN_ACTION_TIMEOUT_SECONDS": "0",
			"INERTIA_SSR":                  "false",
			"MAIL_MAILER":                  "log",
			"OTEL_SDK_DISABLED":            "true",
			"QUEUE_CONNECTION":             "sync",
			"SEARCH_ENGINE":                "database",
			"SESSION_DRIVER":               "memory",
			"SMS_SENDER":                   "log",
			"WORKFLOW_STORE":               "memory",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}
