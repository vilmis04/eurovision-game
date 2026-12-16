package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func predictionPath(country models.Country) string {
	return fmt.Sprintf("/countries/%d/prediction", country.ID)
}

func pick(client *laraveltest.Client, user *models.User, country models.Country, isPicked bool) *webtest.Response {
	return client.ActingAs(user).From("/voting").PutJSON(predictionPath(country), map[string]any{"pickedForFinal": isPicked})
}

func place(client *laraveltest.Client, user *models.User, country models.Country, finalPlace any) *webtest.Response {
	return client.ActingAs(user).From("/voting").PutJSON(predictionPath(country), map[string]any{"finalPlace": finalPlace})
}

func withSemiOrder(order int) func(*models.Country) {
	return func(country *models.Country) { country.SemiOrder = &order }
}

func withFinalOrder(order int) func(*models.Country) {
	return func(country *models.Country) { country.FinalOrder = &order }
}

func TestTheVotingPageShowsTheCurrentSemiWithTheUsersOwnPredictions(t *testing.T) {
	client := tests.New(t)
	setGame(t, client)
	user := client.Create(factories.User)
	otherUser := client.Create(factories.User)
	second := client.Create(factories.Country, withSemiOrder(2))
	first := client.Create(factories.Country, withSemiOrder(1))
	client.Create(factories.Country.State(factories.SemiTwo))
	client.Create(factories.Country.State(factories.AutomaticFinalist))
	client.Create(factories.Prediction.State(factories.PickedForFinal).For("user", user).For("country", second))
	client.Create(factories.Prediction.State(factories.PickedForFinal).For("user", otherUser).For("country", first))

	client.ActingAs(&user).Get("/voting").
		AssertOK().
		AssertInertia("Voting/Show").
		AssertProp("game", map[string]any{"year": 2026, "stage": "semi1", "isVotingOpen": true, "votingEndsAt": nil}).
		AssertProp("countries", []map[string]any{
			{"id": first.ID, "name": first.Name, "code": first.Code, "artist": first.Artist, "song": first.Song, "semiOrder": 1, "finalOrder": nil},
			{"id": second.ID, "name": second.Name, "code": second.Code, "artist": second.Artist, "song": second.Song, "semiOrder": 2, "finalOrder": nil},
		}).
		AssertProp("predictions", []map[string]any{{"countryId": second.ID, "pickedForFinal": true, "finalPlace": nil}}).
		AssertProp("limits", map[string]any{"semiPicks": 10, "finalPlaces": 1}).
		AssertProp("orderBy", "performance")
}

func TestTheVotingPageKeepsAValidOrderAndIgnoresAnInvalidOne(t *testing.T) {
	client := tests.New(t)
	setGame(t, client)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/voting?orderBy=alphabetical").AssertProp("orderBy", "alphabetical")
	client.ActingAs(&user).Get("/voting?orderBy=random").AssertProp("orderBy", "performance")
}

func TestTheVotingPageShowsTheFinalistsDuringTheFinal(t *testing.T) {
	client := tests.New(t)
	setGame(t, client, factories.FinalStage)
	user := client.Create(factories.User)
	finalist := client.Create(factories.Country.State(factories.Finalist), withFinalOrder(2))
	host := client.Create(factories.Country.State(factories.AutomaticFinalist), withFinalOrder(1))
	client.Create(factories.Country)
	client.Create(factories.Prediction.State(factories.PlacedAt(1)).For("user", user).For("country", host))

	response := client.ActingAs(&user).Get("/voting").
		AssertProp("limits.finalPlaces", 2).
		AssertProp("predictions", []map[string]any{{"countryId": host.ID, "pickedForFinal": false, "finalPlace": 1}})

	countryIDs := []int64{}
	for _, country := range response.Prop[[]map[string]any]("countries") {
		countryIDs = append(countryIDs, int64(country["id"].(float64)))
	}
	if fmt.Sprint(countryIDs) != fmt.Sprint([]int64{host.ID, finalist.ID}) {
		t.Errorf("want the finalists in running order %v, got %v", []int64{host.ID, finalist.ID}, countryIDs)
	}
}

func TestPlayersCanPickAndUnpickASemiFinalist(t *testing.T) {
	client := tests.New(t)
	setGame(t, client)
	user := client.Create(factories.User)
	country := client.Create(factories.Country)

	pick(client, &user, country, true).AssertRedirect("/voting")
	client.AssertDatabaseHas("predictions", db.Values{"user_id": user.ID, "country_id": country.ID, "year": 2026, "picked_for_final": true})

	pick(client, &user, country, false).AssertRedirect("/voting")
	client.AssertDatabaseHas("predictions", db.Values{"user_id": user.ID, "country_id": country.ID, "picked_for_final": false})
	client.AssertDatabaseCount("predictions", 1)
}

func TestAPickNeedsAValue(t *testing.T) {
	client := tests.New(t)
	setGame(t, client)
	user := client.Create(factories.User)
	country := client.Create(factories.Country)

	client.ActingAs(&user).PutJSON(predictionPath(country), map[string]any{}).
		AssertUnprocessable().
		AssertInvalid("pickedForFinal")
}

func TestTheEleventhPickInASemiIsRejected(t *testing.T) {
	client := tests.New(t)
	setGame(t, client)
	user := client.Create(factories.User)
	picked := client.CreateMany(10, factories.Country)
	for _, country := range picked {
		pick(client, &user, country, true).AssertRedirect("/voting")
	}
	eleventh := client.Create(factories.Country)

	pick(client, &user, eleventh, true).
		AssertUnprocessable().
		AssertInvalidMessage("pickedForFinal", "You've already picked 10 countries in this semi-final.")

	client.AssertDatabaseMissing("predictions", db.Values{"country_id": eleventh.ID})
	pick(client, &user, eleventh, false).AssertRedirect("/voting")
	pick(client, &user, picked[0], true).AssertRedirect("/voting")
}

func TestSemiOnePicksDoNotCountAgainstSemiTwo(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	for _, country := range client.CreateMany(10, factories.Country) {
		client.Create(factories.Prediction.State(factories.PickedForFinal).For("user", user).For("country", country))
	}
	setGame(t, client, factories.SemiTwoStage)
	semiTwoCountry := client.Create(factories.Country.State(factories.SemiTwo))

	pick(client, &user, semiTwoCountry, true).AssertRedirect("/voting")
}

func TestAPickForAnotherSemiIsRejected(t *testing.T) {
	client := tests.New(t)
	setGame(t, client, factories.SemiTwoStage)
	user := client.Create(factories.User)
	semiOneCountry := client.Create(factories.Country)

	pick(client, &user, semiOneCountry, true).
		AssertUnprocessable().
		AssertInvalidMessage("pickedForFinal", "Voting for this semi-final is closed.")
}

func TestAPredictionForAnotherYearIsNotFound(t *testing.T) {
	client := tests.New(t)
	setGame(t, client)
	user := client.Create(factories.User)
	lastYearsCountry := client.Create(factories.Country, func(country *models.Country) { country.Year = 2025 })

	pick(client, &user, lastYearsCountry, true).AssertNotFound()
	client.AssertDatabaseEmpty("predictions")
}

func TestUpdatesAreRejectedWhileVotingIsClosed(t *testing.T) {
	cases := []struct {
		window string
		states []func(*factory.Faker, *models.GameSetting)
		travel time.Duration
		field  string
	}{
		{"voting inactive", []func(*factory.Faker, *models.GameSetting){factories.VotingClosed}, 0, "pickedForFinal"},
		{"deadline passed while voting is active", []func(*factory.Faker, *models.GameSetting){endingIn(time.Hour)}, time.Hour + time.Second, "pickedForFinal"},
		{"final voting inactive", []func(*factory.Faker, *models.GameSetting){factories.FinalStage, factories.VotingClosed}, 0, "finalPlace"},
	}

	for _, testCase := range cases {
		t.Run(testCase.window, func(t *testing.T) {
			client := tests.New(t)
			client.FreezeSecond()
			setGame(t, client, testCase.states...)
			user := client.Create(factories.User)
			country := client.Create(factories.Country.State(factories.Finalist))
			client.Travel(testCase.travel)

			pick(client, &user, country, true).AssertInvalidMessage(testCase.field, "Voting is closed.")
			place(client, &user, country, 1).AssertInvalidMessage(testCase.field, "Voting is closed.")
			client.AssertDatabaseEmpty("predictions")
		})
	}
}

func TestUpdatesAreAllowedBeforeTheDeadline(t *testing.T) {
	client := tests.New(t)
	client.FreezeSecond()
	setGame(t, client, endingIn(time.Hour))
	user := client.Create(factories.User)
	country := client.Create(factories.Country)
	client.Travel(time.Hour - time.Second)

	pick(client, &user, country, true).AssertRedirect("/voting")
}

func TestPlayersCanPlaceAndClearAFinalist(t *testing.T) {
	client := tests.New(t)
	setGame(t, client, factories.FinalStage)
	user := client.Create(factories.User)
	finalists := client.CreateMany(3, factories.Country.State(factories.Finalist))

	place(client, &user, finalists[0], 3).AssertRedirect("/voting")
	client.AssertDatabaseHas("predictions", db.Values{"user_id": user.ID, "country_id": finalists[0].ID, "final_place": 3})

	place(client, &user, finalists[0], nil).AssertRedirect("/voting")
	client.AssertDatabaseHas("predictions", db.Values{"user_id": user.ID, "country_id": finalists[0].ID, "final_place": nil})
}

func TestAPlaceNeedsTheKey(t *testing.T) {
	client := tests.New(t)
	setGame(t, client, factories.FinalStage)
	user := client.Create(factories.User)
	finalist := client.Create(factories.Country.State(factories.Finalist))

	client.ActingAs(&user).PutJSON(predictionPath(finalist), map[string]any{}).
		AssertUnprocessable().
		AssertInvalid("finalPlace")
}

func TestPlacingKeepsTheSemiPick(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	finalist := client.Create(factories.Country.State(factories.Finalist))
	client.Create(factories.Prediction.State(factories.PickedForFinal).For("user", user).For("country", finalist))
	setGame(t, client, factories.FinalStage)

	place(client, &user, finalist, 1).AssertRedirect("/voting")

	client.AssertDatabaseHas("predictions", db.Values{"country_id": finalist.ID, "picked_for_final": true, "final_place": 1})
}

func TestAPlaceOnANonFinalistIsRejected(t *testing.T) {
	client := tests.New(t)
	setGame(t, client, factories.FinalStage)
	user := client.Create(factories.User)
	client.Create(factories.Country.State(factories.Finalist))
	eliminated := client.Create(factories.Country)

	place(client, &user, eliminated, 1).
		AssertUnprocessable().
		AssertInvalidMessage("finalPlace", "Only finalists can be placed.")
}

func TestAPlaceOutsideTheFinalistsRangeIsRejected(t *testing.T) {
	client := tests.New(t)
	setGame(t, client, factories.FinalStage)
	user := client.Create(factories.User)
	finalists := client.CreateMany(3, factories.Country.State(factories.Finalist))

	place(client, &user, finalists[0], 0).AssertUnprocessable().AssertInvalid("finalPlace")
	place(client, &user, finalists[0], 4).AssertUnprocessable().AssertInvalid("finalPlace")
	place(client, &user, finalists[0], 3).AssertRedirect("/voting")
}

func TestAPlaceTakenByAnotherOfTheUsersCountriesIsRejected(t *testing.T) {
	client := tests.New(t)
	setGame(t, client, factories.FinalStage)
	user := client.Create(factories.User)
	otherUser := client.Create(factories.User)
	finalists := client.CreateMany(2, factories.Country.State(factories.Finalist))

	place(client, &user, finalists[0], 1).AssertRedirect("/voting")
	place(client, &user, finalists[1], 1).
		AssertUnprocessable().
		AssertInvalidMessage("finalPlace", "You've already given this place to another country.")
	place(client, &otherUser, finalists[1], 1).AssertRedirect("/voting")
	place(client, &user, finalists[0], 1).AssertRedirect("/voting")
}

func TestSavingTwiceUpdatesOneRow(t *testing.T) {
	client := tests.New(t)
	setGame(t, client, factories.FinalStage)
	user := client.Create(factories.User)
	finalists := client.CreateMany(2, factories.Country.State(factories.Finalist))

	place(client, &user, finalists[0], 1).AssertRedirect("/voting")
	place(client, &user, finalists[0], 2).AssertRedirect("/voting")

	client.AssertDatabaseCount("predictions", 1)
	client.AssertDatabaseHas("predictions", db.Values{"country_id": finalists[0].ID, "final_place": 2})
}

func TestInertiaUpdatesRedirectBackWithErrors(t *testing.T) {
	client := tests.New(t)
	setGame(t, client, factories.FinalStage)
	user := client.Create(factories.User)
	eliminated := client.Create(factories.Country)

	client.ActingAs(&user).From("/voting").WithHeader("X-Inertia", "true").
		PutBody(predictionPath(eliminated), "application/json", []byte(`{"finalPlace": 1}`)).
		AssertRedirectBackWithErrors("finalPlace")
}

// endingIn sets a voting deadline d after the clock's current time.
func endingIn(d time.Duration) func(*factory.Faker, *models.GameSetting) {
	return func(fake *factory.Faker, setting *models.GameSetting) {
		deadline := fake.Now().Add(d)
		setting.VotingEndsAt = &deadline
	}
}
