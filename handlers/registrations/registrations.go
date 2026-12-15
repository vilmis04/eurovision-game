package registrations

import (
	"context"
	"unicode"
	"unicode/utf8"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// SignUp's username is trimmed by the global TrimStrings middleware before these rules run.
type SignUp struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (f *SignUp) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Username,
			rule.Required,
			rule.Min(3),
			rule.Max(32),
			rule.Func(rejectUnprintable),
			model.Unique[models.User]().IgnoreCase(),
		),
		rule.Field(&f.Password, rule.Required, rule.Password, hash.Password, rule.Confirmed),
	)
}

func Create(*web.Request) *web.Response {
	return inertia.Render("Auth/SignUp", inertia.Props{})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SignUp]()
	if err != nil {
		return web.Fail(err)
	}

	hashedPassword, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Username: form.Username, Password: hashedPassword}
	if err := model.Create(r, &user); err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("username", "The username has already been taken.")
		}

		return web.Fail(err)
	}

	if err := auth.Login(r, &user, true); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("voting.show")
}

func rejectUnprintable(_ context.Context, field validation.Field) error {
	username := field.String()
	if !utf8.ValidString(username) {
		return field.Fail("The :attribute must be valid text.")
	}

	for _, character := range username {
		if !unicode.IsPrint(character) {
			return field.Fail("The :attribute may only contain printable characters and spaces.")
		}
	}

	return nil
}
