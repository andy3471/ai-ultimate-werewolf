package services

import (
	"context"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/models"
)

type VoiceConfig struct {
	Enabled          bool
	LiveKitURL       string
	LiveKitAPIKey    string
	LiveKitAPISecret string
}

func (v VoiceConfig) LiveKitReady() bool {
	return v.LiveKitURL != "" && v.LiveKitAPIKey != "" && v.LiveKitAPISecret != ""
}

type Services struct {
	MonthlyGameLimit       int
	RegistrationDailyLimit int
	ExpensiveModelLimit    int
	AutoPauseGames         bool
	AdminEmails            []string
	GameRetentionDays      int
	HumanActionTimeoutSecs int
	Voice                  VoiceConfig
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		MonthlyGameLimit:       env.Int("GAME_MONTHLY_LIMIT", 3),
		RegistrationDailyLimit: env.Int("REGISTRATION_DAILY_LIMIT", 3),
		ExpensiveModelLimit:    env.Int("GAME_EXPENSIVE_MODEL_LIMIT", 1),
		AutoPauseGames:         env.Bool("GAME_AUTO_PAUSE", true),
		AdminEmails:            parseEmails(env.String("ADMIN_EMAILS", "")),
		GameRetentionDays:      env.Int("GAME_RETENTION_DAYS", 30),
		HumanActionTimeoutSecs: env.Int("HUMAN_ACTION_TIMEOUT_SECONDS", 120),
		Voice: VoiceConfig{
			Enabled:          env.Bool("VOICE_ENABLED", false),
			LiveKitURL:       env.String("LIVEKIT_URL", ""),
			LiveKitAPIKey:    env.String("LIVEKIT_API_KEY", ""),
			LiveKitAPISecret: env.String("LIVEKIT_API_SECRET", ""),
		},
	}
}

func (s *Services) IsAdmin(user *models.User) bool {
	if user == nil {
		return false
	}
	if user.IsAdmin {
		return true
	}
	email := strings.ToLower(strings.TrimSpace(user.Email))
	for _, adminEmail := range s.AdminEmails {
		if email == adminEmail {
			return true
		}
	}

	return false
}

func parseEmails(raw string) []string {
	emails := make([]string, 0)
	for _, part := range strings.Split(raw, ",") {
		if email := strings.ToLower(strings.TrimSpace(part)); email != "" {
			emails = append(emails, email)
		}
	}

	return emails
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
