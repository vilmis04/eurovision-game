package migrations

import (
	"context"
	"time"

	"go.laravel.com/db"
)

// insertGameSettingsRow writes the single settings row the game reads. InsertOrIgnore keeps a live row untouched.
func insertGameSettingsRow(ctx context.Context) error {
	// Migrations rebuilding a test database run without the application's clock, so date.Now isn't available...
	now := time.Now().UTC()

	_, err := db.Table("game_settings").InsertOrIgnore(ctx, db.Values{
		"id":               1,
		"year":             2027,
		"stage":            "semi1",
		"is_voting_active": false,
		"voting_ends_at":   nil,
		"created_at":       now,
		"updated_at":       now,
	})

	return err
}
