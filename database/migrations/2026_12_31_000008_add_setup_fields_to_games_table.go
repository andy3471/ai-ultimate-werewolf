package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSetupFieldsToGamesTable(ctx context.Context) error {
	steps := []struct {
		column string
		add    func(*schema.Blueprint)
	}{
		{"setup_mode", func(table *schema.Blueprint) {
			table.String("setup_mode").Default("recommended")
		}},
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
