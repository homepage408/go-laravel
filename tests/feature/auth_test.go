package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestLoginPageRendersForGuest(t *testing.T) {
	t.Parallel()
	client := tests.New(t)

	client.Get("/login").
		AssertOK().
		AssertInertia("Auth/Login")
}

func TestUserCanLoginWithValidCredentials(t *testing.T) {
	t.Parallel()
	client := tests.New(t).Seed("erp")

	password, err := hash.Make(client.Context(), "secret-password")
	if err != nil {
		t.Fatal(err)
	}

	user := models.User{
		Name:     "Alice",
		Email:    "alice@example.com",
		Password: password,
	}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	client.Post("/login", url.Values{
		"email":    {"alice@example.com"},
		"password": {"secret-password"},
	}).AssertRedirect("/dashboard")

	client.Get("/dashboard").AssertForbidden().AssertInertia("NoAccess")

	client.Command("user:grant alice@example.com super-admin").AssertSuccessful()
	client.Get("/dashboard").AssertOK().AssertInertia("Dashboard")
}

func TestUserCannotLoginWithInvalidPassword(t *testing.T) {
	t.Parallel()
	client := tests.New(t)

	password, err := hash.Make(client.Context(), "secret-password")
	if err != nil {
		t.Fatal(err)
	}

	user := models.User{
		Name:     "Bob",
		Email:    "bob@example.com",
		Password: password,
	}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	client.From("/login").Post("/login", url.Values{
		"email":    {"bob@example.com"},
		"password": {"wrong-password"},
	}).AssertRedirect("/login")

	client.Get("/dashboard").AssertRedirect("/login")
}

func TestLoginIsThrottledAfterFiveFailedAttempts(t *testing.T) {
	t.Parallel()
	client := tests.New(t)

	password, err := hash.Make(client.Context(), "secret-password")
	if err != nil {
		t.Fatal(err)
	}
	client.Create(factories.User, func(user *models.User) {
		user.Email = "dewi@example.com"
		user.Password = password
	})

	login := func(password string) *webtest.Response {
		return client.From("/login").Post("/login", url.Values{
			"email":    {"dewi@example.com"},
			"password": {password},
		})
	}

	for range 5 {
		login("wrong-password").AssertInvalid("email")
	}

	login("secret-password").AssertInvalid("email")
	client.Get("/dashboard").AssertRedirect("/login")
}

func TestGuestIsRedirectedFromProtectedRoute(t *testing.T) {
	t.Parallel()
	client := tests.New(t)

	client.Get("/dashboard").AssertRedirect("/login")
}

func TestAuthenticatedUserCanLogout(t *testing.T) {
	t.Parallel()
	client := tests.New(t)

	user := models.User{
		Name:     "Charlie",
		Email:    "charlie@example.com",
		Password: "hashed-password",
	}
	if err := model.Create(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).
		Post("/logout", nil).
		AssertRedirect("/login")

	client.Get("/dashboard").AssertRedirect("/login")
}
