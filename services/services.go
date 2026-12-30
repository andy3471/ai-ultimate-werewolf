package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	MonthlyGameLimit       int
	RegistrationDailyLimit int
	ExpensiveModelLimit    int
	AutoPauseGames         bool
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		MonthlyGameLimit:       env.Int("GAME_MONTHLY_LIMIT", 5),
		RegistrationDailyLimit: env.Int("REGISTRATION_DAILY_LIMIT", 3),
		ExpensiveModelLimit:    env.Int("GAME_EXPENSIVE_MODEL_LIMIT", 1),
		AutoPauseGames:         env.Bool("GAME_AUTO_PAUSE", true),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
