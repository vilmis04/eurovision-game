package commands

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// ListCountries prints a season's entries.
type ListCountries struct {
	year int
}

func (*ListCountries) Name() string { return "countries:list" }
func (*ListCountries) Description() string {
	return "List a season's entries with their orders and results"
}

func (l *ListCountries) Flags(flags *flag.FlagSet) {
	flags.IntVar(&l.year, "year", 0, "The season's `year` (default: the current season)")
}

func (l *ListCountries) Run(ctx context.Context, c *console.Console) error {
	year, err := seasonYear(ctx, l.year)
	if err != nil {
		return err
	}

	countries, err := model.Query[models.Country]().
		WhereEq("year", year).
		InOrderOf("stage", models.StageSemi1, models.StageSemi2, models.StageFinal).
		OrderBy("semi_order").
		OrderBy("name").
		Get(ctx)
	if err != nil {
		return err
	}

	printCountries(c, countries)

	return nil
}

// UpdateCountry records a show's outcome for one entry.
type UpdateCountry struct {
	year        int
	isInFinal   string
	finalOrder  string
	finalPoints string
}

func (*UpdateCountry) Name() string { return "countries:update" }
func (*UpdateCountry) Description() string {
	return "Update an entry's finalist flag, final order or final points"
}

func (*UpdateCountry) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "CODE", Description: "The country's code, such as se", Required: true}}
}

func (u *UpdateCountry) Flags(flags *flag.FlagSet) {
	flags.IntVar(&u.year, "year", 0, "The season's `year` (default: the current season)")
	flags.StringVar(&u.isInFinal, "in-final", "", "Whether the country is in the final: `true` or false")
	flags.StringVar(&u.finalOrder, "final-order", "", "The country's running `order` in the final, from 1")
	flags.StringVar(&u.finalPoints, "final-points", "", "The country's `points` in the final")
}

func (u *UpdateCountry) Run(ctx context.Context, c *console.Console) error {
	changes, err := u.changes()
	if err != nil {
		return err
	}

	year, err := seasonYear(ctx, u.year)
	if err != nil {
		return err
	}

	code := strings.ToLower(c.Args[0])
	country, err := model.Query[models.Country]().WhereEq("year", year).WhereEq("code", code).First(ctx)
	if db.IsNotFound(err) {
		return fmt.Errorf("no country has the code %q in %d", code, year)
	}
	if err != nil {
		return err
	}

	if err := model.Update(ctx, &country, changes); err != nil {
		return err
	}

	c.Successf("%s updated.", country.Name)
	printCountries(c, []models.Country{country})

	return nil
}

func (u *UpdateCountry) changes() (db.Values, error) {
	changes := db.Values{}

	if u.isInFinal != "" {
		isInFinal, err := strconv.ParseBool(u.isInFinal)
		if err != nil {
			return nil, fmt.Errorf("--in-final must be true or false, not %q", u.isInFinal)
		}
		changes["is_in_final"] = isInFinal
	}

	if u.finalOrder != "" {
		finalOrder, err := strconv.Atoi(u.finalOrder)
		if err != nil || finalOrder < 1 {
			return nil, fmt.Errorf("--final-order must be a whole number from 1, not %q", u.finalOrder)
		}
		changes["final_order"] = finalOrder
	}

	// Zero is a valid result: an entry may finish the final with no points...
	if u.finalPoints != "" {
		finalPoints, err := strconv.Atoi(u.finalPoints)
		if err != nil || finalPoints < 0 {
			return nil, fmt.Errorf("--final-points must be a whole number from 0, not %q", u.finalPoints)
		}
		changes["final_points"] = finalPoints
	}

	if len(changes) == 0 {
		return nil, errors.New("pass at least one of --in-final, --final-order or --final-points")
	}

	return changes, nil
}

func seasonYear(ctx context.Context, year int) (int, error) {
	if year < 0 {
		return 0, errors.New("--year must be a positive year")
	}
	if year > 0 {
		return year, nil
	}

	setting, err := models.CurrentGameSetting(ctx)

	return setting.Year, err
}

func printCountries(c *console.Console, countries []models.Country) {
	rows := make([][]string, 0, len(countries))
	for _, country := range countries {
		rows = append(rows, []string{
			country.Name,
			country.Code,
			string(country.Stage),
			formatOptional(country.SemiOrder),
			formatOptional(country.FinalOrder),
			strconv.FormatBool(country.IsInFinal),
			formatOptional(country.FinalPoints),
		})
	}

	c.Table([]string{"Country", "Code", "Stage", "Semi order", "Final order", "In final", "Final points"}, rows)
}

func formatOptional(value *int) string {
	if value == nil {
		return "-"
	}

	return strconv.Itoa(*value)
}
