package predictions

import (
	"context"
	"net/http"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

const (
	placeTakenMessage   = "You've already given this place to another country."
	votingClosedMessage = "Voting is closed."
)

// UpdatePrediction holds a semi-final pick or a final place, whichever the current stage votes on.
type UpdatePrediction struct {
	PickedForFinal *bool `json:"pickedForFinal"`
	FinalPlace     *int  `json:"finalPlace"`

	country models.Country
	stage   models.Stage
}

func (f *UpdatePrediction) Rules(r *web.Request) (validation.Rules, error) {
	country, err := model.FromRoute[models.Country](r, "country")
	if err != nil {
		return validation.Rules{}, err
	}

	setting, err := models.CurrentGameSetting(r)
	if err != nil {
		return validation.Rules{}, err
	}

	if !setting.IsVotingOpen(date.Now(r)) {
		return validation.Rules{}, votingClosedError(setting.Stage)
	}
	if country.Year != setting.Year {
		return validation.Rules{}, &web.Error{Status: http.StatusNotFound}
	}

	f.country, f.stage = country, setting.Stage
	user := models.CurrentUser(r)

	if setting.Stage.IsSemi() {
		return validation.For(f,
			rule.Field(&f.PickedForFinal,
				rule.Required,
				rule.Func(f.requireCurrentSemi),
				rule.Func(func(ctx context.Context, field validation.Field) error {
					return f.requireFreePick(ctx, field, user)
				}),
			),
		), nil
	}

	finalistCount, err := models.CountFinalists(r, setting.Year)
	if err != nil {
		return validation.Rules{}, err
	}

	return validation.For(f,
		rule.Field(&f.FinalPlace,
			rule.Present,
			rule.Func(f.requireFinalist),
			rule.Min(1),
			rule.Max(finalistCount),
			rule.Func(func(ctx context.Context, field validation.Field) error {
				return f.requireFreePlace(ctx, field, user)
			}),
		),
	), nil
}

// Update saves the player's pick or place for one country, so the voting page can save each click on its own.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdatePrediction]()
	if err != nil {
		return web.Fail(err)
	}

	prediction := models.Prediction{
		UserID:    models.CurrentUser(r).ID,
		CountryID: form.country.ID,
		Year:      form.country.Year,
	}
	updatedColumn := "final_place"
	if form.stage.IsSemi() {
		prediction.PickedForFinal = *form.PickedForFinal
		updatedColumn = "picked_for_final"
	} else {
		prediction.FinalPlace = form.FinalPlace
	}

	_, err = model.Upsert(r, []models.Prediction{prediction}, []string{"user_id", "country_id"}, updatedColumn)
	if db.IsUniqueViolation(err) {
		return web.Invalid("finalPlace", placeTakenMessage)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

// votingClosedError is a validation error on the stage's field rather than a 403, so the voting page stays open,
// shows the message and rolls the vote back, instead of swapping to the error page.
func votingClosedError(stage models.Stage) error {
	field := "finalPlace"
	if stage.IsSemi() {
		field = "pickedForFinal"
	}

	return &web.InputError{Fields: validation.Errors{{Field: field, Messages: []string{votingClosedMessage}}}}
}

func (f *UpdatePrediction) requireCurrentSemi(_ context.Context, field validation.Field) error {
	if f.country.Stage != f.stage {
		return field.Fail("Voting for this semi-final is closed.")
	}

	return nil
}

func (f *UpdatePrediction) requireFreePick(ctx context.Context, field validation.Field, user *models.User) error {
	if !*f.PickedForFinal {
		return nil
	}

	pickCount, err := model.Query[models.Prediction]().
		Join("countries", "countries.id", "=", "country_id").
		WhereEq("user_id", user.ID).
		WhereEq("predictions.year", f.country.Year).
		WhereEq("countries.stage", f.stage).
		WhereEq("picked_for_final", true).
		WhereNe("country_id", f.country.ID).
		Count(ctx)
	if err != nil {
		return err
	}

	if pickCount >= models.SemiPicksLimit {
		return field.Fail("You've already picked 10 countries in this semi-final.")
	}

	return nil
}

func (f *UpdatePrediction) requireFinalist(_ context.Context, field validation.Field) error {
	if !f.country.IsInFinal {
		return field.Fail("Only finalists can be placed.")
	}

	return nil
}

func (f *UpdatePrediction) requireFreePlace(ctx context.Context, field validation.Field, user *models.User) error {
	isTaken, err := model.Query[models.Prediction]().
		WhereEq("user_id", user.ID).
		WhereEq("year", f.country.Year).
		WhereEq("final_place", *f.FinalPlace).
		WhereNe("country_id", f.country.ID).
		Exists(ctx)
	if err != nil {
		return err
	}

	if isTaken {
		return field.Fail(placeTakenMessage)
	}

	return nil
}
