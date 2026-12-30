package migrations

import (
	"context"

	"go.laravel.com/schema"
	"go.laravel.com/session"
)

func createSessionsTable(ctx context.Context) error {
	exists, err := schema.HasTable(ctx, "sessions")
	if err != nil || exists {
		return err
	}

	return session.CreateTable(ctx)
}
