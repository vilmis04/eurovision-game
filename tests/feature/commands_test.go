package feature_test

import (
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGameSettingsOpensTheFinalWithADeadline(t *testing.T) {
	client := tests.New(t)
	client.FreezeSecond()
	setGame(t, client, factories.VotingClosed)

	client.CommandArgs([]string{"game:settings", "--stage=final", "--voting=open", "--ends-in=30m"}).
		AssertSuccessful().
		AssertErrorOutputContains("Game settings updated.")

	setting, err := models.CurrentGameSetting(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if setting.Stage != models.StageFinal || !setting.IsVotingActive {
		t.Errorf("want final voting open, got stage %s with voting active %t", setting.Stage, setting.IsVotingActive)
	}
	wantDeadline := client.Now().Add(30 * time.Minute)
	if setting.VotingEndsAt == nil || !setting.VotingEndsAt.Equal(wantDeadline) {
		t.Errorf("want the deadline %s, got %v", wantDeadline, setting.VotingEndsAt)
	}
}

func TestGameSettingsSetsAndRemovesAnExactDeadline(t *testing.T) {
	client := tests.New(t)
	setGame(t, client)

	client.CommandArgs([]string{"game:settings", "--year=2027", "--ends-at=2027-05-12T19:00:00+02:00"}).AssertSuccessful()
	client.AssertDatabaseHas("game_settings", db.Values{"year": 2027, "voting_ends_at": time.Date(2027, 5, 12, 17, 0, 0, 0, time.UTC)})

	client.CommandArgs([]string{"game:settings", "--no-deadline"}).AssertSuccessful()
	client.AssertDatabaseHas("game_settings", db.Values{"year": 2027, "voting_ends_at": nil})
}

func TestGameSettingsRejectsInvalidOptionsAndChangesNothing(t *testing.T) {
	cases := []struct {
		rule    string
		args    []string
		message string
	}{
		{"an unknown stage", []string{"--stage=semi3"}, "--stage must be semi1, semi2 or final"},
		{"an unknown voting state", []string{"--voting=maybe"}, "--voting must be open or closed"},
		{"a time that isn't RFC 3339", []string{"--ends-at=tomorrow"}, "--ends-at must be an RFC 3339 time"},
		{"two deadlines", []string{"--ends-in=1h", "--no-deadline"}, "pass only one of"},
		{"a negative duration", []string{"--ends-in=-1h"}, "--ends-in must be a positive duration"},
		{"no options", []string{}, "pass at least one of"},
		{"a valid option next to an invalid one", []string{"--stage=final", "--voting=maybe"}, "--voting must be open or closed"},
	}

	for _, testCase := range cases {
		t.Run(testCase.rule, func(t *testing.T) {
			client := tests.New(t)
			setGame(t, client)

			client.CommandArgs(append([]string{"game:settings"}, testCase.args...)).
				AssertFailed().
				AssertErrorOutputContains(testCase.message)

			client.AssertDatabaseHas("game_settings", db.Values{"year": 2026, "stage": "semi1", "is_voting_active": true, "voting_ends_at": nil})
		})
	}
}

func TestGameShowPrintsTheSettingsAndTheStagesCountries(t *testing.T) {
	client := tests.New(t)
	setGame(t, client)
	country := client.Create(factories.Country)
	semiTwoCountry := client.Create(factories.Country.State(factories.SemiTwo))

	client.Command("game:show").
		AssertSuccessful().
		AssertOutputContains("semi1").
		AssertOutputContains(country.Name).
		AssertOutputMissing(semiTwoCountry.Name)
}

func TestCountriesUpdateQualifiesAnEntry(t *testing.T) {
	client := tests.New(t)
	setGame(t, client)
	sweden := client.Create(factories.Country, func(country *models.Country) { country.Name, country.Code = "Sweden", "se" })

	client.CommandArgs([]string{"countries:update", "se", "--in-final=true", "--final-order=3"}).
		AssertSuccessful().
		AssertErrorOutputContains("Sweden updated.").
		AssertOutputContains("Sweden")

	client.AssertDatabaseHas("countries", db.Values{"id": sweden.ID, "is_in_final": true, "final_order": 3, "final_points": nil})
}

func TestCountriesUpdateEntersFinalPointsForTheGivenYear(t *testing.T) {
	client := tests.New(t)
	setGame(t, client)
	lastYearsSweden := client.Create(factories.Country.State(factories.Finalist), func(country *models.Country) {
		country.Year, country.Code = 2025, "se"
	})

	client.CommandArgs([]string{"countries:update", "SE", "--year=2025", "--final-points=0"}).AssertSuccessful()

	updated, err := model.Find[models.Country](client.Context(), lastYearsSweden.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updated.FinalPoints == nil || *updated.FinalPoints != 0 {
		t.Errorf("want 0 final points, got %v", updated.FinalPoints)
	}
}

func TestCountriesUpdateRejectsAnUnknownCodeOrInvalidValues(t *testing.T) {
	cases := []struct {
		rule    string
		args    []string
		message string
	}{
		{"an unknown code", []string{"xx", "--in-final=true"}, `no country has the code "xx" in 2026`},
		{"another year's code", []string{"no", "--in-final=true"}, `no country has the code "no" in 2026`},
		{"a final order of 0", []string{"se", "--final-order=0"}, "--final-order must be a whole number from 1"},
		{"negative points", []string{"se", "--final-points=-1"}, "--final-points must be a whole number from 0"},
		{"a finalist flag that isn't a boolean", []string{"se", "--in-final=yes"}, "--in-final must be true or false"},
	}

	for _, testCase := range cases {
		t.Run(testCase.rule, func(t *testing.T) {
			client := tests.New(t)
			setGame(t, client)
			client.Create(factories.Country, func(country *models.Country) { country.Code = "se" })
			client.Create(factories.Country, func(country *models.Country) { country.Year, country.Code = 2025, "no" })

			client.CommandArgs(append([]string{"countries:update"}, testCase.args...)).
				AssertFailed().
				AssertErrorOutputContains(testCase.message)

			client.AssertDatabaseMissing("countries", db.Values{"is_in_final": true})
		})
	}
}

func TestCountriesListPrintsTheSeasonInRunningOrder(t *testing.T) {
	client := tests.New(t)
	setGame(t, client)
	host := client.Create(factories.Country.State(factories.AutomaticFinalist))
	semiTwoCountry := client.Create(factories.Country.State(factories.SemiTwo))
	semiOneCountry := client.Create(factories.Country)
	lastYearsCountry := client.Create(factories.Country, func(country *models.Country) { country.Year = 2025 })

	client.Command("countries:list").
		AssertSuccessful().
		AssertOutputContains(semiOneCountry.Name).
		AssertOutputMissing(lastYearsCountry.Name)

	output := client.Command("countries:list").Stdout
	semiOneAt, semiTwoAt, hostAt := strings.Index(output, semiOneCountry.Name), strings.Index(output, semiTwoCountry.Name), strings.Index(output, host.Name)
	if semiOneAt >= semiTwoAt || semiTwoAt >= hostAt {
		t.Errorf("want semi 1, semi 2, then the automatic finalists, got:\n%s", output)
	}
}
