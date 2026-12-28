package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestThePublicCannotRegister(t *testing.T) {
	t.Parallel()
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":                  {"Stranger"},
		"email":                 {"stranger@example.com"},
		"password":              {"password123"},
		"password_confirmation": {"password123"},
	}).AssertNotFound()

	client.AssertDatabaseEmpty("users")
}

func TestAnAdministratorCanCreateAUserWhoSignsIn(t *testing.T) {
	t.Parallel()
	client := tests.New(t)

	client.Command("user:create",
		laraveltest.Answer("What is the user's name?", "Alice"),
		laraveltest.Answer("What is their email address?", "Alice@Example.com"),
		laraveltest.Answer("Choose a password", "secret-password"),
	).AssertSuccessful()

	client.Post("/login", url.Values{
		"email":    {"alice@example.com"},
		"password": {"secret-password"},
	}).AssertRedirect("/dashboard")
}

func TestAUserIsNotCreatedTwice(t *testing.T) {
	t.Parallel()
	client := tests.New(t)
	client.Create(factories.User, func(user *models.User) { user.Email = "alice@example.com" })

	client.Command("user:create",
		laraveltest.Answer("What is the user's name?", "Alice"),
		laraveltest.Answer("What is their email address?", "alice@example.com"),
	).AssertErrorOutputContains("already exists")

	client.AssertDatabaseCount("users", 1)
	client.AssertDatabaseHas("users", db.Values{"email": "alice@example.com"})
}
