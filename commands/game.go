package commands

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"slices"
	"strconv"
	"time"

	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// ShowGame prints the settings row and the current stage's countries.
type ShowGame struct{}

func (*ShowGame) Name() string { return "game:show" }
func (*ShowGame) Description() string {
	return "Show the game settings and the current stage's countries"
}

func (*ShowGame) Run(ctx context.Context, c *console.Console) error {
	setting, err := models.CurrentGameSetting(ctx)
	if err != nil {
		return err
	}

	countries, err := models.CountriesForStage(ctx, setting.Year, setting.Stage)
	if err != nil {
		return err
	}

	printGameSetting(ctx, c, setting)
	c.NewLine()
	printCountries(c, countries)

	return nil
}

// UpdateGameSettings changes the stage, the year and the voting window. Options left out keep their values.
type UpdateGameSettings struct {
	year          int
	stage         string
	voting        string
	endsAt        string
	endsIn        time.Duration
	hasNoDeadline bool
}

const (
	votingOpen   = "open"
	votingClosed = "closed"
)

func (*UpdateGameSettings) Name() string        { return "game:settings" }
func (*UpdateGameSettings) Description() string { return "Change the season, stage or voting window" }

func (u *UpdateGameSettings) Flags(flags *flag.FlagSet) {
	flags.IntVar(&u.year, "year", 0, "The season's `year`")
	flags.StringVar(&u.stage, "stage", "", "The current `stage`: semi1, semi2 or final")
	flags.StringVar(&u.voting, "voting", "", "Open or close voting: `open` or closed")
	flags.StringVar(&u.endsAt, "ends-at", "", "Close voting at this RFC 3339 `time`, such as 2027-05-12T19:00:00Z")
	flags.DurationVar(&u.endsIn, "ends-in", 0, "Close voting after this `duration`, such as 30m or 2h")
	flags.BoolVar(&u.hasNoDeadline, "no-deadline", false, "Remove the voting deadline")
}

func (u *UpdateGameSettings) Run(ctx context.Context, c *console.Console) error {
	changes, err := u.changes(ctx)
	if err != nil {
		return err
	}

	setting, err := models.CurrentGameSetting(ctx)
	if err != nil {
		return err
	}

	if err := model.Update(ctx, &setting, changes); err != nil {
		return err
	}

	c.Success("Game settings updated.")
	printGameSetting(ctx, c, setting)

	return nil
}

func (u *UpdateGameSettings) changes(ctx context.Context) (db.Values, error) {
	changes := db.Values{}

	if u.year < 0 {
		return nil, errors.New("--year must be a positive year")
	}
	if u.year > 0 {
		changes["year"] = u.year
	}

	if u.stage != "" {
		if !slices.Contains(models.Stages, models.Stage(u.stage)) {
			return nil, fmt.Errorf("--stage must be semi1, semi2 or final, not %q", u.stage)
		}
		changes["stage"] = u.stage
	}

	switch u.voting {
	case "":
	case votingOpen, votingClosed:
		changes["is_voting_active"] = u.voting == votingOpen
	default:
		return nil, fmt.Errorf("--voting must be open or closed, not %q", u.voting)
	}

	deadline, isDeadlineSet, err := u.deadline(ctx)
	if err != nil {
		return nil, err
	}
	if isDeadlineSet {
		changes["voting_ends_at"] = deadline
	}

	if len(changes) == 0 {
		return nil, errors.New("pass at least one of --year, --stage, --voting, --ends-at, --ends-in or --no-deadline")
	}

	return changes, nil
}

// deadline returns the new voting deadline, nil to remove it, and whether any deadline option was given.
func (u *UpdateGameSettings) deadline(ctx context.Context) (*time.Time, bool, error) {
	optionCount := 0
	for _, isGiven := range []bool{u.endsAt != "", u.endsIn != 0, u.hasNoDeadline} {
		if isGiven {
			optionCount++
		}
	}

	switch {
	case optionCount > 1:
		return nil, false, errors.New("pass only one of --ends-at, --ends-in and --no-deadline")
	case u.endsAt != "":
		endsAt, err := time.Parse(time.RFC3339, u.endsAt)
		if err != nil {
			return nil, false, fmt.Errorf("--ends-at must be an RFC 3339 time, such as 2027-05-12T19:00:00Z: %w", err)
		}

		return new(endsAt.UTC()), true, nil
	case u.endsIn < 0:
		return nil, false, errors.New("--ends-in must be a positive duration")
	case u.endsIn > 0:
		return new(date.Now(ctx).Add(u.endsIn).UTC()), true, nil
	case u.hasNoDeadline:
		return nil, true, nil
	}

	return nil, false, nil
}

func printGameSetting(ctx context.Context, c *console.Console, setting models.GameSetting) {
	deadline := "none"
	if setting.VotingEndsAt != nil {
		deadline = setting.VotingEndsAt.UTC().Format(time.RFC3339)
	}

	voting := votingClosed
	if setting.IsVotingOpen(date.Now(ctx)) {
		voting = votingOpen
	}

	c.Table([]string{"Year", "Stage", "Voting active", "Voting ends at", "Voting now"}, [][]string{{
		strconv.Itoa(setting.Year),
		string(setting.Stage),
		strconv.FormatBool(setting.IsVotingActive),
		deadline,
		voting,
	}})
}
