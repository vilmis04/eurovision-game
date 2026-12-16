package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createUsersTable(ctx context.Context) error {
	err := schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("username").Length(32)
		table.String("password")
		table.RememberToken()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	_, err = db.Exec(ctx, "CREATE UNIQUE INDEX IF NOT EXISTS users_username_lower_unique ON users (lower(username))")

	return err
}
