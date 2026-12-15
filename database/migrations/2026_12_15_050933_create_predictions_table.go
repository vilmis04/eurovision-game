package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createPredictionsTable(ctx context.Context) error {
	err := schema.Create(ctx, "predictions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("country_id").Constrained().CascadeOnDelete()
		table.Integer("year")
		table.Boolean("picked_for_final").Default(false)
		table.Integer("final_place").Nullable()
		table.Timestamps()

		table.Unique("user_id", "country_id")
	})
	if err != nil {
		return err
	}

	_, err = db.Exec(ctx, "CREATE UNIQUE INDEX IF NOT EXISTS predictions_user_year_place_unique "+
		"ON predictions (user_id, year, final_place) WHERE final_place IS NOT NULL")

	return err
}
