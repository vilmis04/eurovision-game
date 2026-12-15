package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/groups"
	"app/handlers/leaderboard"
	"app/handlers/memberships"
	"app/handlers/predictions"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/voting"
)

func Web(route *routing.Router, cfg *config.Config) {
	guest := route.Middleware(auth.RedirectIfAuthenticated{})

	guest.Get("/login", sessions.Create).Name("login")
	guest.Post("/login", sessions.Store)
	guest.Get("/sign-up", registrations.Create).Name("sign-up")
	guest.Post("/sign-up", registrations.Store).Middleware(middleware.ThrottlePerHour(5).WithBucket("sign-up"))

	player := route.Middleware(auth.Authenticate{}).
		Where("country", routing.Number).
		Where("group", routing.Number)

	player.Get("/", redirectHome).Name("home")
	player.Post("/logout", sessions.Destroy).Name("logout")

	player.Get("/voting", voting.Show).Name("voting.show")
	player.Prefix("/countries/{country}").Name("countries.").Singleton("prediction", routing.Singleton{
		Update: predictions.Update,
	})

	player.Resource("groups", routing.Resource{
		Index:   groups.Index,
		Store:   groups.Store,
		Show:    groups.Show,
		Destroy: groups.Destroy,
	})

	invited := player.Middleware(middleware.ValidateSignature{})
	invited.Get("/groups/{group}/join", memberships.Create).Name("groups.join")
	invited.Post("/groups/{group}/join", memberships.Store)

	player.Get("/leaderboard", leaderboard.Show).Name("leaderboard.show")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}

func redirectHome(*web.Request) *web.Response {
	return web.RedirectRoute("voting.show")
}
