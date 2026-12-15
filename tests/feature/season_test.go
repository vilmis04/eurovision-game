package feature_test

import (
	"strconv"
	"testing"
	"time"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

// TestASeasonRunsOnConsoleCommandsAlone follows the season runbook in docs/06-phase-4-launch.md from the production
// starting point (the settings row the migrations insert: 2027, voting closed, no countries) to final scores.
func TestASeasonRunsOnConsoleCommandsAlone(t *testing.T) {
	client := tests.New(t)
	anna := userNamed(client, "anna")
	client.Create(factories.Group.For("owner", anna))
	// Stands in for the season's insert_countries_2027 migration.
	semiOneQualifier, semiOneEliminated := entry2027(client, "aa", models.StageSemi1, 1), entry2027(client, "bb", models.StageSemi1, 2)
	semiTwoQualifier := entry2027(client, "cc", models.StageSemi2, 1)
	host := client.Create(factories.Country.State(factories.AutomaticFinalist), func(country *models.Country) {
		country.Year, country.Code = 2027, "hh"
	})

	runCommand(client, "game:settings", "--year=2027", "--stage=semi1", "--voting=closed", "--no-deadline")
	runCommand(client, "game:settings", "--voting=open", "--ends-in=2h")
	pick(client, &anna, semiOneQualifier, true)
	pick(client, &anna, semiOneEliminated, true)
	runCommand(client, "game:settings", "--voting=closed")
	pick(client, &anna, semiOneEliminated, false).AssertInvalid("pickedForFinal")
	runCommand(client, "countries:update", "aa", "--in-final=true")

	runCommand(client, "game:settings", "--stage=semi2", "--voting=open", "--ends-in=2h")
	pick(client, &anna, semiTwoQualifier, true)
	runCommand(client, "game:settings", "--voting=closed")
	runCommand(client, "countries:update", "cc", "--in-final=true")
	assertLeaderboardPoints(client, anna, 10)

	for index, code := range []string{"cc", "hh", "aa"} {
		runCommand(client, "countries:update", code, "--final-order="+strconv.Itoa(index+1))
	}
	finalDeadline := client.Now().Add(2 * time.Hour).UTC().Format(time.RFC3339)
	runCommand(client, "game:settings", "--stage=final", "--voting=open", "--ends-at="+finalDeadline)
	place(client, &anna, semiOneQualifier, 1)
	place(client, &anna, semiTwoQualifier, 2)
	place(client, &anna, host, 3)
	runCommand(client, "game:settings", "--voting=closed")
	runCommand(client, "countries:update", "aa", "--final-points=300")
	runCommand(client, "countries:update", "cc", "--final-points=200")
	assertLeaderboardPoints(client, anna, 10)

	runCommand(client, "countries:update", "hh", "--final-points=100")
	// 10 for the two qualifiers, 25 for the exact winner and 12 for each of the two other exact places.
	assertLeaderboardPoints(client, anna, 59)
	runCommand(client, "game:show")
	runCommand(client, "countries:list")
}

func entry2027(client *laraveltest.Client, code string, stage models.Stage, semiOrder int) models.Country {
	return client.Create(factories.Country, func(country *models.Country) {
		country.Year, country.Code, country.Stage, country.SemiOrder = 2027, code, stage, &semiOrder
	})
}

func runCommand(client *laraveltest.Client, args ...string) {
	client.CommandArgs(args).AssertSuccessful()
}

func assertLeaderboardPoints(client *laraveltest.Client, user models.User, points int) {
	client.ActingAs(&user).Get("/leaderboard").
		AssertProp("players", []map[string]any{{"username": user.Username, "points": points, "position": 1}})
}
