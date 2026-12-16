package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// Prediction makes an empty prediction, with a user and a country of its own.
var Prediction = factory.New(func(_ *factory.Faker) models.Prediction {
	return models.Prediction{Year: 2026}
}).For("user", User).For("country", Country)

func PickedForFinal(_ *factory.Faker, prediction *models.Prediction) {
	prediction.PickedForFinal = true
}

func PlacedAt(place int) func(*factory.Faker, *models.Prediction) {
	return func(_ *factory.Faker, prediction *models.Prediction) {
		prediction.FinalPlace = &place
	}
}
