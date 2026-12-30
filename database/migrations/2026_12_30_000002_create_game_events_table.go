package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createGameEventsTable(ctx context.Context) error {
	exists, err := schema.HasTable(ctx, "game_events")
	if err != nil || exists {
		return err
	}

	return schema.Create(ctx, "game_events", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("game_id").Constrained().CascadeOnDelete()
		table.Integer("round")
		table.String("phase")
		table.String("type")
		table.ForeignUUID("actor_player_id").Nullable().References("players").NullOnDelete()
		table.ForeignUUID("target_player_id").Nullable().References("players").NullOnDelete()
		table.JSON("data").Nullable()
		table.Boolean("is_public").Default(true)
		table.String("audio_url").Nullable()
		table.Timestamps()
	})
}
