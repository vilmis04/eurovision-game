package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/tests"
)

func TestTheDevelopmentSeederBuildsAPlayableGame(t *testing.T) {
	client := tests.New(t)

	client.Seed("development")

	client.AssertDatabaseHas("game_settings", db.Values{"id": 1, "year": 2026, "stage": "semi1", "is_voting_active": true})
	client.AssertDatabaseCount("countries", 34)
	client.AssertDatabaseCount("users", 4)
	client.AssertDatabaseCount("groups", 2)
	client.AssertDatabaseCount("predictions", 30)
}
