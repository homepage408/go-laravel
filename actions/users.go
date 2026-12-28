package actions

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/db"

	"app/access"
	"app/models"
)

// GrantRole gives a user a role in a company. Granting it again does nothing.
func GrantRole(ctx context.Context, userID, companyID int64, role string) error {
	_, err := db.Exec(ctx, `
		INSERT INTO user_roles (user_id, role_id, company_id) SELECT ?, id, ? FROM roles WHERE slug = ?
		ON CONFLICT DO NOTHING
	`, userID, companyID, role)

	return err
}

// Grant is a role, for one branch or the whole company.
type Grant struct {
	Role     string `json:"role"`
	BranchID *int64 `json:"branch_id"`
}

// SetRoles replaces what a user may do in the active company. Combinations that break the separation of duties
// are allowed, because small companies can't avoid them, but the log keeps them for the auditor.
func SetRoles(ctx context.Context, user *models.User, grants []Grant, confirmed bool) error {
	active := access.From(ctx)
	if user.ID == active.User.ID {
		return problem("roles", "Anda tidak dapat mengubah peran Anda sendiri. Minta administrator lain.")
	}

	var roles []string
	for _, grant := range grants {
		if _, ok := access.RoleNamed(grant.Role); !ok {
			return problem("roles", "Peran yang dipilih tidak ada.")
		}
		if grant.BranchID != nil && !slices.ContainsFunc(active.Branches, func(branch models.Branch) bool { return branch.ID == *grant.BranchID }) {
			return problem("roles", "Cabang yang dipilih tidak ada.")
		}
		roles = append(roles, grant.Role)
	}
	risks := access.Conflicts(roles)
	if len(risks) > 0 && !confirmed {
		return problem("conflicts", "Kombinasi peran ini membuat satu orang dapat %s.", strings.Join(risks, "; "))
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		old, err := rolesOf(ctx, user.ID)
		if err != nil {
			return err
		}
		if _, err := db.Exec(ctx, `DELETE FROM user_roles WHERE user_id = ? AND company_id = ?`, user.ID, active.Company.ID); err != nil {
			return err
		}
		for _, grant := range grants {
			if _, err := db.Exec(ctx, `
				INSERT INTO user_roles (user_id, role_id, company_id, branch_id) SELECT ?, id, ?, ? FROM roles WHERE slug = ?
				ON CONFLICT DO NOTHING
			`, user.ID, active.Company.ID, grant.BranchID, grant.Role); err != nil {
				return err
			}
		}

		return Audit(ctx, Change{
			Action: "roles", Entity: "user", ID: user.ID, Reason: strings.Join(risks, "; "),
			Old: map[string]any{"roles": old}, New: map[string]any{"roles": grants},
		})
	})
}

func rolesOf(ctx context.Context, userID int64) ([]Grant, error) {
	return db.Select[Grant](ctx, `
		SELECT roles.slug AS role, user_roles.branch_id FROM user_roles JOIN roles ON roles.id = user_roles.role_id
		WHERE user_id = ? AND company_id = ? ORDER BY roles.slug
	`, userID, access.From(ctx).Company.ID)
}
