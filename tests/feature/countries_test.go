package feature_test

import (
	"os"
	"slices"
	"testing"

	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func named(name string) func(*models.Country) {
	return func(country *models.Country) { country.Name = name }
}

func TestCountriesForStageReturnsTheStagesEntriesInRunningOrder(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.Country, named("Semi one second"), withSemiOrder(2))
	client.Create(factories.Country, named("Semi one first"), withSemiOrder(1))
	client.Create(factories.Country.State(factories.SemiTwo), named("Semi two first"), withSemiOrder(1))
	client.Create(factories.Country.State(factories.Finalist), named("Qualifier"), withSemiOrder(3), withFinalOrder(2))
	client.Create(factories.Country.State(factories.AutomaticFinalist), named("Host"), withFinalOrder(1))
	client.Create(factories.Country.State(factories.AutomaticFinalist), named("Big Five B"))
	client.Create(factories.Country.State(factories.AutomaticFinalist), named("Big Five A"))
	client.Create(factories.Country, named("Last year"), func(country *models.Country) { country.Year = 2025 })

	cases := []struct {
		stage models.Stage
		want  []string
	}{
		{models.StageSemi1, []string{"Semi one first", "Semi one second", "Qualifier"}},
		{models.StageSemi2, []string{"Semi two first"}},
		{models.StageFinal, []string{"Host", "Qualifier", "Big Five A", "Big Five B"}},
	}

	for _, testCase := range cases {
		countries, err := models.CountriesForStage(client.Context(), 2026, testCase.stage)
		if err != nil {
			t.Fatal(err)
		}

		names := make([]string, 0, len(countries))
		for _, country := range countries {
			names = append(names, country.Name)
		}
		if !slices.Equal(names, testCase.want) {
			t.Errorf("%s: want %v, got %v", testCase.stage, testCase.want, names)
		}
	}
}

// Production gets its entries only from migrations (insert_countries_<year>), so a new season's migration fails here
// until each entry's flag is in public/flags. The development seeder's entries are checked too.
func TestEveryCountryTheAppShipsHasAFlag(t *testing.T) {
	client := tests.New(t)
	assertEveryCountryHasAFlag(t, client)

	client.Seed("development")
	assertEveryCountryHasAFlag(t, client)
}

func assertEveryCountryHasAFlag(t *testing.T, client *laraveltest.Client) {
	t.Helper()

	countries, err := model.Query[models.Country]().Get(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	app := config.From(client.Context()).App
	for _, country := range countries {
		if _, err := os.Stat(app.PublicPath("flags", country.Code+".svg")); err != nil {
			t.Errorf("%s (%d) has no flag at public/flags/%s.svg", country.Name, country.Year, country.Code)
		}
	}
}
