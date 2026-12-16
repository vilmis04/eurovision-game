package actions

import (
	"cmp"
	"context"
	"math"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/scoring"
)

type LeaderboardGroup struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type LeaderboardPlayer struct {
	Username string `json:"username"`
	Points   int    `json:"points"`
	Position int    `json:"position"`
}

type Leaderboard struct {
	Groups  []LeaderboardGroup
	Players []LeaderboardPlayer
}

// BuildLeaderboard ranks the members of the user's groups, or of the one group selectedGroupID names, which must be
// one of the user's groups. Members and their predictions load with one query each, however many members there are.
func BuildLeaderboard(ctx context.Context, user *models.User, selectedGroupID *int64) (Leaderboard, error) {
	userGroups, err := model.Related[models.Group](user, "groups").OrderBy("name").Get(ctx)
	if err != nil {
		return Leaderboard{}, err
	}

	rankedGroupIDs := model.Keys(userGroups)
	if selectedGroupID != nil {
		isUserGroup := slices.ContainsFunc(userGroups, func(group models.Group) bool { return group.ID == *selectedGroupID })
		if !isUserGroup {
			return Leaderboard{}, &db.NotFoundError{Table: "groups"}
		}
		rankedGroupIDs = []any{*selectedGroupID}
	}

	setting, err := models.CurrentGameSetting(ctx)
	if err != nil {
		return Leaderboard{}, err
	}

	members, err := model.Query[models.User]().
		WhereIn("id", db.Table("group_user").WhereIn("group_id", rankedGroupIDs).Select("user_id")).
		Get(ctx)
	if err != nil {
		return Leaderboard{}, err
	}

	finalists, err := models.Finalists(ctx, setting.Year)
	if err != nil {
		return Leaderboard{}, err
	}

	predictions, err := model.Query[models.Prediction]().
		WhereEq("year", setting.Year).
		WhereIn("user_id", model.Keys(members)).
		Get(ctx)
	if err != nil {
		return Leaderboard{}, err
	}

	return Leaderboard{
		Groups:  toLeaderboardGroups(userGroups),
		Players: rankPlayers(members, predictions, finalists, setting.IsFinalScored(date.Now(ctx), finalists)),
	}, nil
}

func toLeaderboardGroups(userGroups []models.Group) []LeaderboardGroup {
	groups := make([]LeaderboardGroup, 0, len(userGroups))
	for _, group := range userGroups {
		groups = append(groups, LeaderboardGroup{ID: group.ID, Name: group.Name})
	}

	return groups
}

// rankPlayers gives equal points the same position, and the next points the next position (30, 30, 20 rank 1, 1, 2).
func rankPlayers(members []models.User, predictions []models.Prediction, finalists []models.Country, isFinalScored bool) []LeaderboardPlayer {
	scoredFinalists := toScoringFinalists(finalists)
	picksByUser := map[int64][]scoring.Pick{}
	for _, prediction := range predictions {
		picksByUser[prediction.UserID] = append(picksByUser[prediction.UserID], scoring.Pick{
			CountryID:      prediction.CountryID,
			PickedForFinal: prediction.PickedForFinal,
			FinalPlace:     prediction.FinalPlace,
		})
	}

	players := make([]LeaderboardPlayer, 0, len(members))
	for _, member := range members {
		players = append(players, LeaderboardPlayer{
			Username: member.Username,
			Points:   scoring.Total(scoredFinalists, picksByUser[member.ID], isFinalScored),
		})
	}

	slices.SortFunc(players, func(first, second LeaderboardPlayer) int {
		return cmp.Or(cmp.Compare(second.Points, first.Points), cmp.Compare(first.Username, second.Username))
	})

	for index := range players {
		switch {
		case index == 0:
			players[index].Position = 1
		case players[index].Points == players[index-1].Points:
			players[index].Position = players[index-1].Position
		default:
			players[index].Position = players[index-1].Position + 1
		}
	}

	return players
}

// toScoringFinalists sorts a finalist without a running order after those with one.
func toScoringFinalists(finalists []models.Country) []scoring.Finalist {
	scoredFinalists := make([]scoring.Finalist, 0, len(finalists))
	for _, finalist := range finalists {
		scoredFinalists = append(scoredFinalists, scoring.Finalist{
			CountryID:   finalist.ID,
			FinalPoints: valueOr(finalist.FinalPoints, 0),
			FinalOrder:  valueOr(finalist.FinalOrder, math.MaxInt),
		})
	}

	return scoredFinalists
}

func valueOr(value *int, fallback int) int {
	if value == nil {
		return fallback
	}

	return *value
}
