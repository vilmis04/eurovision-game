package voting

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type CountryOrder string

const (
	OrderByPerformance  CountryOrder = "performance"
	OrderByVoting       CountryOrder = "voting"
	OrderByAlphabetical CountryOrder = "alphabetical"
)

type VotingQuery struct {
	OrderBy CountryOrder `json:"orderBy"`
}

func (f *VotingQuery) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.OrderBy, rule.In(OrderByPerformance, OrderByVoting, OrderByAlphabetical)),
	)
}

type game struct {
	Year         int          `json:"year"`
	Stage        models.Stage `json:"stage"`
	IsVotingOpen bool         `json:"isVotingOpen"`
	VotingEndsAt *time.Time   `json:"votingEndsAt"`
}

type country struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Code       string `json:"code"`
	Artist     string `json:"artist"`
	Song       string `json:"song"`
	SemiOrder  *int   `json:"semiOrder"`
	FinalOrder *int   `json:"finalOrder"`
}

type prediction struct {
	CountryID      int64 `json:"countryId"`
	PickedForFinal bool  `json:"pickedForFinal"`
	FinalPlace     *int  `json:"finalPlace"`
}

type limits struct {
	SemiPicks   int `json:"semiPicks"`
	FinalPlaces int `json:"finalPlaces"`
}

func Show(r *web.Request) *web.Response {
	query := VotingQuery{OrderBy: OrderByPerformance}
	if err := r.QueryInto(&query); err != nil {
		return web.Fail(err)
	}

	setting, err := models.CurrentGameSetting(r)
	if err != nil {
		return web.Fail(err)
	}

	stageCountries, err := models.CountriesForStage(r, setting.Year, setting.Stage)
	if err != nil {
		return web.Fail(err)
	}

	finalistCount, err := models.CountFinalists(r, setting.Year)
	if err != nil {
		return web.Fail(err)
	}

	userPredictions, err := model.Query[models.Prediction]().
		WhereEq("user_id", models.CurrentUser(r).ID).
		WhereIn("country_id", model.Keys(stageCountries)).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Voting/Show", inertia.Props{
		"game": game{
			Year:         setting.Year,
			Stage:        setting.Stage,
			IsVotingOpen: setting.IsVotingOpen(date.Now(r)),
			VotingEndsAt: setting.VotingEndsAt,
		},
		"countries":   toCountries(stageCountries),
		"predictions": toPredictions(userPredictions),
		"limits":      limits{SemiPicks: models.SemiPicksLimit, FinalPlaces: finalistCount},
		"orderBy":     query.OrderBy,
	})
}

func toCountries(stageCountries []models.Country) []country {
	countries := make([]country, 0, len(stageCountries))
	for _, stageCountry := range stageCountries {
		countries = append(countries, country{
			ID:         stageCountry.ID,
			Name:       stageCountry.Name,
			Code:       stageCountry.Code,
			Artist:     stageCountry.Artist,
			Song:       stageCountry.Song,
			SemiOrder:  stageCountry.SemiOrder,
			FinalOrder: stageCountry.FinalOrder,
		})
	}

	return countries
}

func toPredictions(userPredictions []models.Prediction) []prediction {
	predictions := make([]prediction, 0, len(userPredictions))
	for _, userPrediction := range userPredictions {
		predictions = append(predictions, prediction{
			CountryID:      userPrediction.CountryID,
			PickedForFinal: userPrediction.PickedForFinal,
			FinalPlace:     userPrediction.FinalPlace,
		})
	}

	return predictions
}
