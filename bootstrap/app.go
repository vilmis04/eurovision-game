package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/headers"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:    routes.Web,
			API:    routes.API,
			Health: "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			// Traefik is the only proxy in front of the container, so its X-Forwarded-For gives the throttles the visitor's IP...
			m.Proxies = []string{"*"}

			m.Global.Append(headers.Security{}, headers.Caching{})

			m.Web.Append(auth.Session[models.User]{Username: "username"})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views:    resources.Views,
		Password: rule.Password.Min(10),

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

// sharedUser keeps new User fields out of every page unless they're added here on purpose.
type sharedUser struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
}

func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"name":      config.From(r).App.Name,
		"status":    r.Session().Get("status"),
		"auth.user": currentSharedUser(r),
	}, nil
}

func currentSharedUser(r *web.Request) *sharedUser {
	user := models.CurrentUser(r)
	if user == nil {
		return nil
	}

	return &sharedUser{ID: user.ID, Username: user.Username}
}
