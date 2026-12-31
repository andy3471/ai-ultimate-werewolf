package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addHumanSeatsToPlayersTable(ctx context.Context) error {
	steps := []struct {
		column string
		add    func(*schema.Blueprint)
	}{
		{"controller", func(table *schema.Blueprint) {
			table.String("controller").Default("ai")
		}},
		{"user_id", func(table *schema.Blueprint) {
			table.UUID("user_id").Nullable()
		}},
		{"ready_at", func(table *schema.Blueprint) {
			table.Timestamp("ready_at").Nullable()
		}},
	}

	for _, step := range steps {
		hasColumn, err := schema.HasColumn(ctx, "players", step.column)
		if err != nil {
			return err
		}
		if hasColumn {
			continue
		}
		if err := schema.Alter(ctx, "players", step.add); err != nil {
			return err
		}
	}

	return nil
}
