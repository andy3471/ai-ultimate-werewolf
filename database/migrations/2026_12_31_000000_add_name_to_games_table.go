package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addNameToGamesTable(ctx context.Context) error {
	hasName, err := schema.HasColumn(ctx, "games", "name")
	if err != nil || hasName {
		return err
	}

	return schema.Alter(ctx, "games", func(table *schema.Blueprint) {
		table.String("name").Default("")
	})
}
