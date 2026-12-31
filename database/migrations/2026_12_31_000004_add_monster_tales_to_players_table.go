package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addMonsterTalesToPlayersTable(ctx context.Context) error {
	steps := []struct {
		column string
		add    func(*schema.Blueprint)
	}{
		{"perceived_role", func(table *schema.Blueprint) {
			table.String("perceived_role").Nullable()
		}},
		{"final_vote_used", func(table *schema.Blueprint) {
			table.Boolean("final_vote_used").Default(false)
		}},
		{"charges_used_today", func(table *schema.Blueprint) {
			table.Integer("charges_used_today").Default(0)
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
