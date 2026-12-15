package feature_test

import (
	"context"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUsernamesAreUniqueIgnoringCase(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(user *models.User) { user.Username = "Anna" })

	err := attemptInSavepoint(client, func(ctx context.Context) error {
		_, err := factories.User.Create(ctx, func(user *models.User) { user.Username = "anna" })

		return err
	})

	if !db.IsUniqueViolation(err) {
		t.Fatalf("inserting anna next to Anna: got %v, want a unique violation", err)
	}
}

func TestAPlayerCantGiveOnePlaceToTwoCountries(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Create(factories.Prediction.For("user", user).State(factories.PlacedAt(1)))

	err := attemptInSavepoint(client, func(ctx context.Context) error {
		_, err := factories.Prediction.For("user", user).State(factories.PlacedAt(1)).Create(ctx)

		return err
	})

	if !db.IsUniqueViolation(err) {
		t.Fatalf("placing a second country first: got %v, want a unique violation", err)
	}
}

func TestAPlayerMayLeaveAnyNumberOfCountriesUnplaced(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.CreateMany(3, factories.Prediction.For("user", user))

	client.AssertDatabaseCount("predictions", 3)
}

func TestTheGameHasOneSettingsRow(t *testing.T) {
	client := tests.New(t)

	err := attemptInSavepoint(client, func(ctx context.Context) error {
		return db.Table("game_settings").Insert(ctx, db.Values{"id": 2, "year": 2027, "stage": models.StageSemi1})
	})

	if err == nil {
		t.Fatal("a second settings row was inserted")
	}

	count, err := model.Query[models.GameSetting]().Count(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Errorf("found %d settings rows, want 1", count)
	}
}

func TestTheMigrationsStartTheGameIn2027WithVotingClosed(t *testing.T) {
	client := tests.New(t)

	client.AssertDatabaseHas("game_settings", db.Values{
		"id": 1, "year": 2027, "stage": "semi1", "is_voting_active": false, "voting_ends_at": nil,
	})
	client.AssertDatabaseEmpty("countries")
}
