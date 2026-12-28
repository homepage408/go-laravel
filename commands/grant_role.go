package commands

import (
	"context"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/model"

	"app/access"
	"app/actions"
	"app/models"
)

// GrantRole gives a user a role from the command line, which is how the first administrator gets in.
type GrantRole struct{}

func (*GrantRole) Name() string        { return "user:grant" }
func (*GrantRole) Description() string { return "Give a user a role in a company" }

func (*GrantRole) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "EMAIL", Description: "The user's email address", Required: true},
		{Name: "ROLE", Description: "The role, such as super-admin", Required: true},
		{Name: "COMPANY", Description: "The company's code (DEFAULT if left out)"},
	}
}

func (*GrantRole) Run(ctx context.Context, c *console.Console) error {
	code := "DEFAULT"
	if len(c.Args) > 2 {
		code = c.Args[2]
	}
	if _, ok := access.RoleNamed(c.Args[1]); !ok {
		var slugs []string
		for _, role := range access.Roles {
			slugs = append(slugs, role.Slug)
		}
		c.Errorf("There is no role %q. Choose from: %s.", c.Args[1], strings.Join(slugs, ", "))

		return console.Exit(1)
	}

	users, err := model.Query[models.User]().WhereEq("email", strings.ToLower(c.Args[0])).Get(ctx)
	if err != nil {
		return err
	}
	companies, err := model.Query[models.Company]().WhereEq("code", code).Get(ctx)
	if err != nil {
		return err
	}
	if len(users) == 0 || len(companies) == 0 {
		c.Error("That user or company doesn't exist. Run user:create or db:seed erp first.")

		return console.Exit(1)
	}

	// Rebuild the roles, in case this is an update from an older version.
	if err := actions.SyncRoles(ctx); err != nil {
		return err
	}
	if err := actions.GrantRole(ctx, users[0].ID, companies[0].ID, c.Args[1]); err != nil {
		return err
	}
	c.Successf("%s now has the role %s in %s.", users[0].Name, c.Args[1], companies[0].Name)

	return nil
}
