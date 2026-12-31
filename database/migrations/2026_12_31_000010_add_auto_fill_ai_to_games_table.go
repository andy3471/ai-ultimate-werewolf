package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addAutoFillAIToGamesTable(ctx context.Context) error {
	hasColumn, err := schema.HasColumn(ctx, "games", "auto_fill_ai")
	if err != nil || hasColumn {
		return err
	}
	return schema.Alter(ctx, "games", func(table *schema.Blueprint) {
		table.Boolean("auto_fill_ai").Default(false)
	})
}
