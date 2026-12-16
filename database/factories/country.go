package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// Country makes a 2026 semi 1 entry.
var Country = factory.New(func(fake *factory.Faker) models.Country {
	return models.Country{
		Year:      2026,
		Name:      fake.Country() + " " + fake.Unique().Alphanumeric(5),
		Code:      fake.Unique().Alphanumeric(6),
		Stage:     models.StageSemi1,
		Artist:    fake.Name(),
		Song:      fake.Sentence(),
		SemiOrder: new(fake.Number(1, 20)),
	}
})

func SemiTwo(_ *factory.Faker, country *models.Country) {
	country.Stage = models.StageSemi2
}

// Finalist qualifies the country for the final.
func Finalist(_ *factory.Faker, country *models.Country) {
	country.IsInFinal = true
}

// AutomaticFinalist makes a host or Big Five entry, which performs only in the final.
func AutomaticFinalist(_ *factory.Faker, country *models.Country) {
	country.Stage = models.StageFinal
	country.SemiOrder = nil
	country.IsInFinal = true
}
