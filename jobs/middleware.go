package jobs

import (
	"context"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/queue"
)

func withoutOverlapping(name string) queue.Middleware {
	return func(ctx context.Context, next func(context.Context) error) error {
		lock := cache.Lock(name, 5*time.Minute)
		acquired, err := lock.Acquire(ctx)
		if err != nil {
			return err
		}
		if !acquired {
			return queue.Delete()
		}
		defer func() {
			_, _ = lock.Release(ctx)
		}()

		return next(ctx)
	}
}
