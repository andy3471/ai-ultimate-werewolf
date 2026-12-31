package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createGameVotesTable(ctx context.Context) error {
	exists, err := schema.HasTable(ctx, "game_votes")
	if err != nil || exists {
		return err
	}

	return schema.Create(ctx, "game_votes", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("game_id").Constrained().CascadeOnDelete()
		table.Integer("day_number").Default(0)
		table.Integer("charge_sequence").Default(0)
		table.ForeignUUID("voter_player_id").Constrained().References("players").CascadeOnDelete()
		table.ForeignUUID("accused_player_id").Nullable().References("players").NullOnDelete()
		table.String("vote")
		table.String("vote_kind").Default("living")
		table.Boolean("token_spent").Default(false)
		table.Timestamps()

		table.Index("game_id", "day_number")
		table.Unique("game_id", "charge_sequence", "voter_player_id")
	})
}
