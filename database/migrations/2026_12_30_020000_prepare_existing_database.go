package migrations

import (
	"context"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/queue"
	"go.laravel.com/schema"
	"go.laravel.com/session"
)

func prepareExistingDatabase(ctx context.Context) error {
	hasTwoFactor, err := schema.HasColumn(ctx, "users", "two_factor")
	if err != nil {
		return err
	}
	if !hasTwoFactor {
		if err := schema.Alter(ctx, "users", func(table *schema.Blueprint) {
			table.Text("two_factor").Nullable()
		}); err != nil {
			return err
		}
	}

	for _, table := range []string{"sessions", "cache", "cache_locks", "jobs", "failed_jobs", "job_batches", "job_batch_jobs"} {
		if err := schema.DropIfExists(ctx, table); err != nil {
			return err
		}
	}

	if err := session.CreateTable(ctx); err != nil {
		return err
	}
	if err := cache.CreateTables(ctx); err != nil {
		return err
	}
	if err := queue.CreateTables(ctx); err != nil {
		return err
	}

	_, err = db.Table("games").WhereEq("status", "running").Update(ctx, db.Values{"status": "failed"})

	return err
}
