package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCountriesTable(ctx context.Context) error {
	return schema.Create(ctx, "countries", func(table *schema.Blueprint) {
		table.ID()
		table.Integer("year")
		table.String("name").Length(64)
		table.String("code").Length(8)
		table.Enum("stage", "semi1", "semi2", "final")
		table.String("artist")
		table.String("song")
		table.Integer("semi_order").Nullable()
		table.Integer("final_order").Nullable()
		table.Boolean("is_in_final").Default(false)
		table.Integer("final_points").Nullable()
		table.Timestamps()

		table.Unique("year", "name")
		table.Unique("year", "code")
		table.Index("year", "stage")
	})
}
