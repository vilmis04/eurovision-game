package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func signUpForm(username, password string) url.Values {
	return url.Values{
		"username":              {username},
		"password":              {password},
		"password_confirmation": {password},
	}
}

func TestGuestsAreSentToTheLoginPage(t *testing.T) {
	client := tests.New(t)

	client.Get("/voting").AssertRedirect("/login")
	client.Get("/").AssertRedirect("/login")
}

func TestTheHealthCheckNeedsNoSession(t *testing.T) {
	client := tests.New(t)

	client.Get("/up").AssertOK()
}

func TestTheAuthPagesRender(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().AssertInertia("Auth/Login").AssertProp("auth.user", nil)
	client.Get("/sign-up").AssertOK().AssertInertia("Auth/SignUp")
}

func TestPlayersCanSignUp(t *testing.T) {
	client := tests.New(t)

	response := client.Post("/sign-up", signUpForm("Anna", "correct horse")).AssertRedirect("/voting")

	user, err := model.Query[models.User]().WhereEq("username", "Anna").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	response.AssertAuthenticatedAs(&user).AssertCookiePresent("remember_web")
	if user.Password == "correct horse" || !hash.Check("correct horse", user.Password) {
		t.Error("the password isn't stored as its hash")
	}
}

func TestSignUpTrimsTheUsername(t *testing.T) {
	client := tests.New(t)

	client.Post("/sign-up", signUpForm("  Anna  ", "correct horse")).AssertRedirect("/voting")

	client.AssertDatabaseHas("users", db.Values{"username": "Anna"})
}

func TestSignUpRejectsInvalidInput(t *testing.T) {
	cases := []struct {
		rule  string
		form  url.Values
		field string
	}{
		{"a username under 3 characters", signUpForm("an", "correct horse"), "username"},
		{"a username over 32 characters", signUpForm(strings.Repeat("a", 33), "correct horse"), "username"},
		{"a username with control characters", signUpForm("an\u0007na", "correct horse"), "username"},
		{"a password under 10 characters", signUpForm("anna", "123456789"), "password"},
		{"a password over 72 bytes", signUpForm("anna", strings.Repeat("ą", 37)), "password"},
		{"an unconfirmed password", url.Values{"username": {"anna"}, "password": {"correct horse"}, "password_confirmation": {"correct house"}}, "password"},
	}

	for _, testCase := range cases {
		t.Run(testCase.rule, func(t *testing.T) {
			client := tests.New(t)

			client.From("/sign-up").Post("/sign-up", testCase.form).
				AssertRedirectBackWithErrors(testCase.field).
				AssertGuest()

			client.AssertDatabaseEmpty("users")
		})
	}
}

func TestSignUpRejectsAUsernameTakenInAnotherCase(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User, func(user *models.User) { user.Username = "Anna" })

	client.From("/sign-up").Post("/sign-up", signUpForm("anna", "correct horse")).
		AssertRedirectBackWithErrors("username")

	client.AssertDatabaseCount("users", 1)
}

func TestPlayersCanLogInAndReturnToTheIntendedPage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Get("/groups").AssertRedirect("/login")
	client.Post("/login", url.Values{"username": {user.Username}, "password": {"password"}}).
		AssertRedirect("/groups").
		AssertAuthenticatedAs(&user)
}

func TestLoginWithoutAnIntendedPageOpensVoting(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"username": {user.Username}, "password": {"password"}}).
		AssertRedirect("/voting").
		AssertCookiePresent("remember_web")
}

func TestLoginRejectsWrongCredentials(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/login").Post("/login", url.Values{"username": {user.Username}, "password": {"wrong password"}}).
		AssertRedirectBackWithErrors("username").
		AssertGuest()

	client.From("/login").Post("/login", url.Values{"username": {"nobody"}, "password": {"password"}}).
		AssertRedirectBackWithErrors("username").
		AssertGuest()
}

func TestTheSixthFailedLoginInAMinuteIsThrottled(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	wrongLogin := url.Values{"username": {user.Username}, "password": {"wrong password"}}

	for range 5 {
		client.From("/login").Post("/login", wrongLogin).AssertInvalidMessage("username", "do not match")
	}

	client.From("/login").Post("/login", wrongLogin).AssertInvalidMessage("username", "Too many login attempts")
	client.From("/login").Post("/login", url.Values{"username": {user.Username}, "password": {"password"}}).
		AssertInvalidMessage("username", "Too many login attempts").
		AssertGuest()
}

func TestASuccessfulLoginClearsTheFailedAttempts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	wrongLogin := url.Values{"username": {user.Username}, "password": {"wrong password"}}
	rightLogin := url.Values{"username": {user.Username}, "password": {"password"}}

	for range 4 {
		client.From("/login").Post("/login", wrongLogin)
	}
	client.Post("/login", rightLogin).AssertRedirect("/voting")
	client.Post("/logout", nil).AssertRedirect("/login")

	for range 5 {
		client.From("/login").Post("/login", wrongLogin).AssertInvalidMessage("username", "do not match")
	}
}

func TestPlayersCanLogOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Post("/login", url.Values{"username": {user.Username}, "password": {"password"}}).AssertAuthenticated()

	client.Post("/logout", nil).AssertRedirect("/login").AssertGuest()
}

func TestLoggedInPlayersSkipTheGuestPages(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/login").AssertRedirect("/")
	client.ActingAs(&user).Get("/sign-up").AssertRedirect("/")
}

func TestPagesShareOnlyTheUsersIDAndName(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/voting").
		AssertProp("auth.user", map[string]any{"id": user.ID, "username": user.Username}).
		AssertPropMissing("auth.user.password").
		AssertPropMissing("auth.user.groups")
}
