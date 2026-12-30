package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPlayersTable(ctx context.Context) error {
	exists, err := schema.HasTable(ctx, "players")
	if err != nil || exists {
		return err
	}

	return schema.Create(ctx, "players", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("game_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.String("provider")
		table.String("model")
		table.Text("personality")
		table.String("role").Nullable()
		table.Integer("order").Default(0)
		table.Boolean("is_alive").Default(true)
		table.String("voice").Nullable()
		table.Timestamps()
	})
}
