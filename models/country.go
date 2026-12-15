package models

import (
	"context"
	"time"

	"go.laravel.com/model"
)

type Country struct {
	ID          int64     `json:"id"`
	Year        int       `json:"year"`
	Name        string    `json:"name"`
	Code        string    `json:"code"`
	Stage       Stage     `json:"stage"`
	Artist      string    `json:"artist"`
	Song        string    `json:"song"`
	SemiOrder   *int      `json:"semiOrder"`
	FinalOrder  *int      `json:"finalOrder"`
	IsInFinal   bool      `json:"isInFinal" db:",default"`
	FinalPoints *int      `json:"finalPoints"`
	CreatedAt   time.Time `json:"-"`
	UpdatedAt   time.Time `json:"-"`
}

// CountriesForStage lists the countries a stage votes on, in running order.
func CountriesForStage(ctx context.Context, year int, stage Stage) ([]Country, error) {
	if stage == StageFinal {
		return Finalists(ctx, year)
	}

	return model.Query[Country]().
		WhereEq("year", year).
		WhereEq("stage", stage).
		OrderBy("semi_order").
		OrderBy("name").
		Get(ctx)
}

// Finalists orders the finalists by running order, with those not given one yet last, by name.
func Finalists(ctx context.Context, year int) ([]Country, error) {
	return finalistsQuery(year).
		OrderBy("final_order").
		OrderBy("name").
		Get(ctx)
}

func CountFinalists(ctx context.Context, year int) (int, error) {
	return finalistsQuery(year).Count(ctx)
}

func finalistsQuery(year int) *model.Builder[Country] {
	return model.Query[Country]().WhereEq("year", year).WhereEq("is_in_final", true)
}
