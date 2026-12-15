package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createGroupsTable(ctx context.Context) error {
	return schema.Create(ctx, "groups", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("owner_id").References("users").CascadeOnDelete()
		table.String("name").Length(20)
		table.Timestamps()

		table.Unique("owner_id", "name")
	})
}
