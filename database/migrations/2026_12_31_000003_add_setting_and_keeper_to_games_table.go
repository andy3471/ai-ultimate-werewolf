package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addSettingAndKeeperToGamesTable(ctx context.Context) error {
	steps := []struct {
		column string
		add    func(*schema.Blueprint)
	}{
		{"setting_id", func(table *schema.Blueprint) {
			table.String("setting_id").Default("classic")
		}},
		{"setting_version", func(table *schema.Blueprint) {
			table.String("setting_version").Default("1")
		}},
		{"ruleset_version", func(table *schema.Blueprint) {
			table.String("ruleset_version").Default("classic-v1")
		}},
		{"keeper_mode", func(table *schema.Blueprint) {
			table.String("keeper_mode").Default("human")
		}},
		{"keeper_user_id", func(table *schema.Blueprint) {
			table.ForeignUUID("keeper_user_id").Nullable().References("users").NullOnDelete()
		}},
		{"day_number", func(table *schema.Blueprint) {
			table.Integer("day_number").Default(0)
		}},
		{"banishment_used_today", func(table *schema.Blueprint) {
			table.Boolean("banishment_used_today").Default(false)
		}},
		{"visibility", func(table *schema.Blueprint) {
			table.String("visibility").Default("public")
		}},
		{"observation_mode", func(table *schema.Blueprint) {
			table.String("observation_mode").Default("participants")
		}},
		{"share_link_version", func(table *schema.Blueprint) {
			table.Integer("share_link_version").Default(1)
		}},
	}

	for _, step := range steps {
		hasColumn, err := schema.HasColumn(ctx, "games", step.column)
		if err != nil {
			return err
		}
		if hasColumn {
			continue
		}
		if err := schema.Alter(ctx, "games", step.add); err != nil {
			return err
		}
	}

	return nil
}
