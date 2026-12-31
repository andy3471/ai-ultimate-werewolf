package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createGameKeeperDecisionsTable(ctx context.Context) error {
	exists, err := schema.HasTable(ctx, "game_keeper_decisions")
	if err != nil || exists {
		return err
	}

	return schema.Create(ctx, "game_keeper_decisions", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("game_id").Constrained().CascadeOnDelete()
		table.ForeignUUID("player_id").Nullable().References("players").NullOnDelete()
		table.String("kind")
		table.Text("prompt")
		table.JSON("options")
		table.String("chosen_option")
		table.Text("rationale").Nullable()
		table.JSON("metadata").Nullable()
		table.Timestamps()

		table.Index("game_id", "kind")
	})
}
