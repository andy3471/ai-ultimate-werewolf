package migrations

import (
	"context"

	"go.laravel.com/queue"
	"go.laravel.com/schema"
)

func createJobsTable(ctx context.Context) error {
	exists, err := schema.HasTable(ctx, "jobs")
	if err != nil || exists {
		return err
	}

	return queue.CreateTables(ctx)
}
