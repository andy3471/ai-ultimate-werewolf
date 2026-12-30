package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	MonthlyGameLimit       int
	RegistrationDailyLimit int
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		MonthlyGameLimit:       env.Int("GAME_MONTHLY_LIMIT", 5),
		RegistrationDailyLimit: env.Int("REGISTRATION_DAILY_LIMIT", 3),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
