package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createGameSettingsTable(ctx context.Context) error {
	return schema.Create(ctx, "game_settings", func(table *schema.Blueprint) {
		table.ID()
		table.Integer("year")
		table.Enum("stage", "semi1", "semi2", "final")
		table.Boolean("is_voting_active").Default(false)
		table.Timestamp("voting_ends_at").Nullable()
		table.Timestamps()

		table.Check("game_settings_single_row", "id = 1")
	})
}
