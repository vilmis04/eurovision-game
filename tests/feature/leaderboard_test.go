package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func userNamed(client *laraveltest.Client, username string) models.User {
	return client.Create(factories.User, func(user *models.User) { user.Username = username })
}

// pickQualifiers gives user a semi pick on each country.
func pickQualifiers(client *laraveltest.Client, user models.User, countries ...models.Country) {
	for _, country := range countries {
		client.Create(factories.Prediction.State(factories.PickedForFinal).For("user", user).For("country", country))
	}
}

func withFinalPoints(points int) func(*models.Country) {
	return func(country *models.Country) { country.FinalPoints = &points }
}

func TestTheLeaderboardRanksTheDistinctMembersOfTheUsersGroups(t *testing.T) {
	client := tests.New(t)
	setGame(t, client)
	anna, ben, carla, dovydas := userNamed(client, "anna"), userNamed(client, "ben"), userNamed(client, "carla"), userNamed(client, "dovydas")
	stranger := userNamed(client, "stranger")
	fans := client.Create(factories.Group.For("owner", anna), func(group *models.Group) { group.Name = "Fans" })
	office := client.Create(factories.Group.For("owner", ben), func(group *models.Group) { group.Name = "Office" })
	client.Create(factories.Group.For("owner", stranger))
	joinGroup(t, client, fans, ben, carla)
	joinGroup(t, client, office, anna, dovydas)
	qualifiers := client.CreateMany(6, factories.Country.State(factories.Finalist))
	pickQualifiers(client, anna, qualifiers[:6]...)
	pickQualifiers(client, ben, qualifiers[:6]...)
	pickQualifiers(client, carla, qualifiers[:4]...)
	pickQualifiers(client, stranger, qualifiers...)

	client.ActingAs(&anna).Get("/leaderboard").
		AssertOK().
		AssertInertia("Leaderboard/Show").
		AssertProp("groups", []map[string]any{{"id": fans.ID, "name": "Fans"}, {"id": office.ID, "name": "Office"}}).
		AssertProp("selectedGroupId", nil).
		AssertProp("players", []map[string]any{
			{"username": "anna", "points": 30, "position": 1},
			{"username": "ben", "points": 30, "position": 1},
			{"username": "carla", "points": 20, "position": 2},
			{"username": "dovydas", "points": 0, "position": 3},
		}).
		AssertProp("hasResults", true)
}

func TestTheLeaderboardCanShowOneOfTheUsersGroups(t *testing.T) {
	client := tests.New(t)
	setGame(t, client)
	anna, ben, carla := userNamed(client, "anna"), userNamed(client, "ben"), userNamed(client, "carla")
	fans := client.Create(factories.Group.For("owner", anna))
	office := client.Create(factories.Group.For("owner", ben))
	strangers := client.Create(factories.Group.For("owner", carla))
	joinGroup(t, client, office, anna)

	client.ActingAs(&anna).Get(fmt.Sprintf("/leaderboard?group=%d", fans.ID)).
		AssertProp("selectedGroupId", fans.ID).
		AssertProp("players", []map[string]any{{"username": "anna", "points": 0, "position": 1}}).
		AssertProp("hasResults", false)

	client.ActingAs(&anna).Get(fmt.Sprintf("/leaderboard?group=%d", office.ID)).
		AssertProp("players", []map[string]any{
			{"username": "anna", "points": 0, "position": 1},
			{"username": "ben", "points": 0, "position": 1},
		})

	client.ActingAs(&anna).Get(fmt.Sprintf("/leaderboard?group=%d", strangers.ID)).AssertNotFound()
	client.ActingAs(&anna).Get("/leaderboard?group=999999").AssertNotFound()
}

func TestOnlySemiPointsCountUntilTheFinalIsScored(t *testing.T) {
	client := tests.New(t)
	anna, ben := userNamed(client, "anna"), userNamed(client, "ben")
	group := client.Create(factories.Group.For("owner", anna))
	joinGroup(t, client, group, ben)
	winner := client.Create(factories.Country.State(factories.Finalist), withFinalOrder(2), withFinalPoints(300))
	runnerUp := client.Create(factories.Country.State(factories.AutomaticFinalist), withFinalOrder(1), withFinalPoints(200))
	eliminated := client.Create(factories.Country)
	pickQualifiers(client, anna, winner, eliminated)
	client.Create(factories.Prediction.State(factories.PlacedAt(1)).For("user", ben).For("country", winner))
	client.Create(factories.Prediction.State(factories.PlacedAt(2)).For("user", ben).For("country", runnerUp))

	setGame(t, client, factories.SemiTwoStage)
	client.ActingAs(&anna).Get("/leaderboard").AssertProp("players", []map[string]any{
		{"username": "anna", "points": 5, "position": 1},
		{"username": "ben", "points": 0, "position": 2},
	})

	setGame(t, client, factories.FinalStage)
	client.ActingAs(&anna).Get("/leaderboard").AssertProp("players.1.points", 0)

	setGame(t, client, factories.FinalStage, factories.VotingClosed)
	client.ActingAs(&anna).Get("/leaderboard").AssertProp("players", []map[string]any{
		{"username": "ben", "points": 37, "position": 1},
		{"username": "anna", "points": 5, "position": 2},
	})
}

func TestTheFinalIsNotScoredWhileAFinalistLacksPoints(t *testing.T) {
	client := tests.New(t)
	setGame(t, client, factories.FinalStage, factories.VotingClosed)
	anna := userNamed(client, "anna")
	client.Create(factories.Group.For("owner", anna))
	winner := client.Create(factories.Country.State(factories.Finalist), withFinalOrder(1), withFinalPoints(300))
	client.Create(factories.Country.State(factories.Finalist), withFinalOrder(2))
	client.Create(factories.Prediction.State(factories.PlacedAt(1)).For("user", anna).For("country", winner))

	client.ActingAs(&anna).Get("/leaderboard").
		AssertProp("players", []map[string]any{{"username": "anna", "points": 0, "position": 1}}).
		AssertProp("hasResults", false)
}

func TestAUserInNoGroupsSeesAnEmptyLeaderboard(t *testing.T) {
	client := tests.New(t)
	setGame(t, client)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/leaderboard").
		AssertProp("groups", []any{}).
		AssertProp("players", []any{}).
		AssertProp("hasResults", false)
}
