package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createGamesTable(ctx context.Context) error {
	exists, err := schema.HasTable(ctx, "games")
	if err != nil || exists {
		return err
	}

	return schema.Create(ctx, "games", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("user_id").Constrained().CascadeOnDelete()
		table.String("status").Default("pending")
		table.String("phase").Default("lobby")
		table.Integer("round").Default(0)
		table.Integer("phase_step").Default(0)
		table.String("winner").Nullable()
		table.JSON("role_distribution").Nullable()
		table.Timestamps()
	})
}
