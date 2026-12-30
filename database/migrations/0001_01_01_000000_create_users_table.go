package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUsersTable(ctx context.Context) error {
	exists, err := schema.HasTable(ctx, "users")
	if err != nil || exists {
		return err
	}

	return schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("name")
		table.String("email").Unique()
		table.Timestamp("email_verified_at").Nullable()
		table.String("password")
		table.Text("two_factor").Nullable()
		table.RememberToken()
		table.Timestamps()
	})
}
