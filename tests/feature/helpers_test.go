package feature_test

import (
	"context"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
)

// setGame saves the GameSetting factory, with its states, over the settings row the migrations insert.
func setGame(t *testing.T, client *laraveltest.Client, states ...func(*factory.Faker, *models.GameSetting)) models.GameSetting {
	t.Helper()

	setting := client.Make(factories.GameSetting.State(states...))
	if err := model.Save(client.Context(), &setting); err != nil {
		t.Fatal(err)
	}

	return setting
}

// attemptInSavepoint runs a write that should fail in a savepoint, so the test's transaction stays usable.
func attemptInSavepoint(client *laraveltest.Client, write func(ctx context.Context) error) error {
	return db.Transaction(client.Context(), write)
}

func joinGroup(t *testing.T, client *laraveltest.Client, group models.Group, users ...models.User) {
	t.Helper()

	for _, user := range users {
		if err := model.Attach(client.Context(), &group, "members", user.ID); err != nil {
			t.Fatal(err)
		}
	}
}
