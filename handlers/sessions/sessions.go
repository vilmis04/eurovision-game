package sessions

import (
	"errors"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type Login struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Username, rule.Required),
		rule.Field(&f.Password, rule.Required),
	)
}

var failedLoginLimit = rate.PerMinute(5)

func Create(*web.Request) *web.Response {
	return inertia.Render("Auth/Login", inertia.Props{})
}

// Store logs the player in, remembered always, as the old 24-hour token cookie kept them logged in.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	throttleKey := "login:" + strings.ToLower(form.Username) + "|" + r.IP()

	if _, err := rate.Check(r, throttleKey, failedLoginLimit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("username", "Too many login attempts. Please try again later."))
		}

		return web.Fail(err)
	}

	if err := auth.Attempt(r, form.Username, form.Password, true); err != nil {
		if hitErr := rate.Hit(r, throttleKey, failedLoginLimit); hitErr != nil {
			return web.Fail(hitErr)
		}

		return web.Fail(err)
	}

	if err := rate.Clear(r, throttleKey); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("voting.show")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("login")
}
