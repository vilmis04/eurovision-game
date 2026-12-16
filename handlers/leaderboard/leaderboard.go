package leaderboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type LeaderboardQuery struct {
	Group *int64 `json:"group"`
}

func Show(r *web.Request) *web.Response {
	query, err := r.Query[LeaderboardQuery]()
	if err != nil {
		return web.Fail(err)
	}

	leaderboard, err := actions.BuildLeaderboard(r, models.CurrentUser(r), query.Group)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Leaderboard/Show", inertia.Props{
		"groups":          leaderboard.Groups,
		"selectedGroupId": query.Group,
		"players":         leaderboard.Players,
		"hasResults":      hasResults(leaderboard.Players),
	})
}

// hasResults replaces the old client's "every score is 0" check.
func hasResults(players []actions.LeaderboardPlayer) bool {
	for _, player := range players {
		if player.Points > 0 {
			return true
		}
	}

	return false
}
