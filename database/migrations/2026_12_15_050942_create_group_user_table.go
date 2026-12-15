package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createGroupUserTable(ctx context.Context) error {
	return schema.Create(ctx, "group_user", func(table *schema.Blueprint) {
		table.ForeignID("group_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Timestamp("created_at").UseCurrent()

		table.Unique("group_id", "user_id")
	})
}
