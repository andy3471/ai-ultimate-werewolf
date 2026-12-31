package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addIsAdminToUsersTable(ctx context.Context) error {
	hasColumn, err := schema.HasColumn(ctx, "users", "is_admin")
	if err != nil || hasColumn {
		return err
	}

	return schema.Alter(ctx, "users", func(table *schema.Blueprint) {
		table.Boolean("is_admin").Default(false)
	})
}
