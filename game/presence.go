package game

import (
	"context"
	"time"

	"go.laravel.com/cache"
)

const (
	viewerPresenceTTL = 30 * time.Second
	pausedStateTTL    = 7 * 24 * time.Hour
)

func viewerKey(gameID string) string {
	return "game:viewer:" + gameID
}

func pausedKey(gameID string) string {
	return "game:paused:" + gameID
}

func MarkGameViewer(ctx context.Context, gameID string) error {
	return cache.Put(ctx, viewerKey(gameID), true, viewerPresenceTTL)
}

func ClearGameViewer(ctx context.Context, gameID string) error {
	return cache.Forget(ctx, viewerKey(gameID))
}

func GameHasViewer(ctx context.Context, gameID string) (bool, error) {
	return cache.Has(ctx, viewerKey(gameID))
}

func MarkGamePaused(ctx context.Context, gameID string) error {
	return cache.Put(ctx, pausedKey(gameID), true, pausedStateTTL)
}

func ClearGamePaused(ctx context.Context, gameID string) error {
	return cache.Forget(ctx, pausedKey(gameID))
}

func GameIsPaused(ctx context.Context, gameID string) (bool, error) {
	return cache.Has(ctx, pausedKey(gameID))
}
