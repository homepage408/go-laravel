package commands

import (
	"context"
	"errors"
	"net/mail"
	"strings"
	"unicode/utf8"

	"go.laravel.com/console"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

// CreateUser creates a user who can sign in.
type CreateUser struct{}

func (*CreateUser) Name() string        { return "user:create" }
func (*CreateUser) Description() string { return "Create a user who can sign in" }

func (*CreateUser) Run(ctx context.Context, c *console.Console) error {
	name, err := c.Ask(ctx, "What is the user's name?", console.Required())
	if err != nil {
		return err
	}

	email, err := c.Ask(ctx, "What is their email address?", console.Required(), console.Validate(validEmail))
	if err != nil {
		return err
	}
	email = strings.ToLower(strings.TrimSpace(email))

	taken, err := model.Query[models.User]().WhereEq("email", email).Exists(ctx)
	if err != nil {
		return err
	}
	if taken {
		c.Error("A user with that email address already exists.")

		return console.Exit(1)
	}

	password, err := c.Secret(ctx, "Choose a password", console.Required(), console.Validate(validPassword))
	if err != nil {
		return err
	}

	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}

	user := models.User{Name: strings.TrimSpace(name), Email: email, Password: hashed}
	if err := model.Create(ctx, &user); err != nil {
		return err
	}

	c.Success("User created.")
	c.Infof("They can't open anything yet. Give them a role: user:grant %s super-admin", email)

	return nil
}

func validEmail(email string) error {
	email = strings.TrimSpace(email)
	if address, err := mail.ParseAddress(email); err != nil || address.Address != email {
		return errors.New("Enter a valid email address.")
	}

	return nil
}

func validPassword(password string) error {
	if utf8.RuneCountInString(password) < 12 {
		return errors.New("Use at least 12 characters.")
	}

	return nil
}
