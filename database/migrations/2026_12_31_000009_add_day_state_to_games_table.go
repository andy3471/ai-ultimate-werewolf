package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addDayStateToGamesTable(ctx context.Context) error {
	hasColumn, err := schema.HasColumn(ctx, "games", "day_state")
	if err != nil || hasColumn {
		return err
	}
	return schema.Alter(ctx, "games", func(table *schema.Blueprint) {
		table.JSON("day_state").Nullable()
	})
}
