package migrations

import (
	"context"

	"go.laravel.com/cache"
	"go.laravel.com/schema"
)

func createCacheTable(ctx context.Context) error {
	exists, err := schema.HasTable(ctx, "cache")
	if err != nil || exists {
		return err
	}

	return cache.CreateTables(ctx)
}
