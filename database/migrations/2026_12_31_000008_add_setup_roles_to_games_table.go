package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSetupRolesToGamesTable(ctx context.Context) error {
	steps := []struct {
		column string
		add    func(*schema.Blueprint)
	}{
		{"setup_roles", func(table *schema.Blueprint) {
			table.JSON("setup_roles").Nullable()
		}},
	}
	for _, step := range steps {
		hasColumn, err := schema.HasColumn(ctx, "games", step.column)
		if err != nil {
			return err
		}
		if hasColumn {
			continue
		}
		if err := schema.Alter(ctx, "games", step.add); err != nil {
			return err
		}
	}
	return nil
}
