package actions

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

func GamesCreatedThisMonth(ctx context.Context, userID string) (int, error) {
	now := date.Now(ctx).UTC()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)

	return model.Query[models.Game]().
		WhereEq("user_id", userID).
		WhereGe("created_at", monthStart).
		Count(ctx)
}
