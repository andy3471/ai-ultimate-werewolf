package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createGameShareLinksTable(ctx context.Context) error {
	exists, err := schema.HasTable(ctx, "game_share_links")
	if err != nil || exists {
		return err
	}

	return schema.Create(ctx, "game_share_links", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("game_id").Constrained().CascadeOnDelete()
		table.ForeignUUID("created_by_user_id").Nullable().References("users").NullOnDelete()
		table.String("token_hash").Unique()
		table.String("scope")
		table.Timestamp("expires_at").Nullable()
		table.Timestamp("revoked_at").Nullable()
		table.Timestamps()

		table.Index("game_id", "scope")
	})
}
