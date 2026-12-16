package factories

import (
	"context"

	"go.laravel.com/factory"
	"go.laravel.com/model"

	"app/models"
)

// Group makes a group whose owner, created with it unless a test passes one, is its first member, as in the app.
var Group = factory.New(func(fake *factory.Faker) models.Group {
	return models.Group{Name: fake.Unique().Alphanumeric(12)}
}).For("owner", User).AfterCreating(func(ctx context.Context, group *models.Group) error {
	return model.Attach(ctx, group, "members", group.OwnerID)
})
