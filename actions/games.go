package actions

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

type GameQuota struct {
	Limit     int       `json:"limit"`
	Used      int       `json:"used"`
	Remaining int       `json:"remaining"`
	ResetsAt  time.Time `json:"resets_at"`
}

func GamesCreatedThisMonth(ctx context.Context, userID string) (int, error) {
	now := date.Now(ctx).UTC()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)

	return model.Query[models.Game]().
		WhereEq("user_id", userID).
		WhereGe("created_at", monthStart).
		Count(ctx)
}

func GameQuotaFor(ctx context.Context, userID string, limit int) (GameQuota, error) {
	now := date.Now(ctx).UTC()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	used, err := GamesCreatedThisMonth(ctx, userID)
	if err != nil {
		return GameQuota{}, err
	}

	remaining := 0
	if limit > 0 {
		remaining = max(0, limit-used)
	}

	return GameQuota{
		Limit:     limit,
		Used:      used,
		Remaining: remaining,
		ResetsAt:  monthStart.AddDate(0, 1, 0),
	}, nil
}
