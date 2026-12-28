// Package access decides which company a user works in and what they may do there.
package access

import (
	"context"
	"net/http"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

const (
	companyKey = "company_id"
	branchKey  = "branch_id"
)

type contextKey struct{}

// Active is the company a user works in and what they may do there.
type Active struct {
	Company   models.Company
	Companies []models.Company
	// Branch limits what the user sees and makes to one branch. It is nil for the whole company.
	Branch   *models.Branch
	Branches []models.Branch
	// AllBranches reports whether the user may work across branches.
	AllBranches bool
	User        *models.User
	Roles       []string

	permissions map[string]bool
}

// From returns who is acting. It panics without one, because acting without a company is a programming error.
func From(ctx context.Context) *Active {
	return ctx.Value(contextKey{}).(*Active)
}

// Lookup returns who is acting, or nil outside an active company.
func Lookup(ctx context.Context) *Active {
	active, _ := ctx.Value(contextKey{}).(*Active)

	return active
}

func With(ctx context.Context, active *Active) context.Context {
	return context.WithValue(ctx, contextKey{}, active)
}

func (a *Active) Can(permissions ...string) bool {
	return slices.ContainsFunc(permissions, func(permission string) bool { return a.permissions[permission] })
}

func (a *Active) HasRole(role string) bool {
	return slices.Contains(a.Roles, role)
}

func (a *Active) Permissions() []string {
	permissions := make([]string, 0, len(a.permissions))
	for permission := range a.permissions {
		permissions = append(permissions, permission)
	}
	slices.Sort(permissions)

	return permissions
}

// Load reads the user's roles from the database. It prefers the given company and branch,
// and returns nil for a user without roles.
func Load(ctx context.Context, user *models.User, companyID, branchID int64) (*Active, error) {
	companies, err := db.Select[models.Company](ctx, `
		SELECT companies.* FROM companies
		WHERE is_active AND EXISTS (
			SELECT 1 FROM user_roles WHERE user_id = ? AND company_id = companies.id
		)
		ORDER BY name, id
	`, user.ID)
	if err != nil || len(companies) == 0 {
		return nil, err
	}

	index := max(0, slices.IndexFunc(companies, func(company models.Company) bool { return company.ID == companyID }))
	active := &Active{Company: companies[index], Companies: companies, User: user, permissions: map[string]bool{}}

	grants, err := db.Select[struct {
		Slug     string
		BranchID *int64
	}](ctx, `
		SELECT roles.slug, user_roles.branch_id FROM roles
		JOIN user_roles ON user_roles.role_id = roles.id
		WHERE user_roles.user_id = ? AND user_roles.company_id = ?
		ORDER BY roles.slug
	`, user.ID, active.Company.ID)
	if err != nil {
		return nil, err
	}

	active.Branches, err = db.Select[models.Branch](ctx, `
		SELECT * FROM branches WHERE company_id = ? AND is_active ORDER BY name, id
	`, active.Company.ID)
	if err != nil {
		return nil, err
	}
	for _, grant := range grants {
		active.AllBranches = active.AllBranches || grant.BranchID == nil
	}
	if !active.AllBranches {
		active.Branches = slices.DeleteFunc(active.Branches, func(branch models.Branch) bool {
			return !slices.ContainsFunc(grants, func(grant struct {
				Slug     string
				BranchID *int64
			}) bool {
				return *grant.BranchID == branch.ID
			})
		})
		if len(active.Branches) == 0 {
			return nil, nil
		}
		active.Branch = &active.Branches[0]
	}
	if index := slices.IndexFunc(active.Branches, func(branch models.Branch) bool { return branch.ID == branchID }); index >= 0 {
		active.Branch = &active.Branches[index]
	}

	for _, grant := range grants {
		if grant.BranchID != nil && (active.Branch == nil || active.Branch.ID != *grant.BranchID) || active.HasRole(grant.Slug) {
			continue
		}
		active.Roles = append(active.Roles, grant.Slug)
		role, _ := RoleNamed(grant.Slug)
		for _, permission := range role.Permissions {
			active.permissions[permission] = true
		}
	}

	return active, nil
}

// BranchID is the branch to filter by, or nil.
func (a *Active) BranchID() *int64 {
	if a.Branch == nil {
		return nil
	}

	return &a.Branch.ID
}

// InCompany loads the user's roles on every request, so revoking one takes effect immediately.
type InCompany struct{}

func (InCompany) Handle(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)

	active, err := Load(r, user, r.Session().ValueOr(companyKey, int64(0)), r.Session().ValueOr(branchKey, int64(0)))
	if err != nil {
		return web.Fail(err)
	}
	if active == nil {
		return inertia.Render("NoAccess", nil).WithStatus(http.StatusForbidden)
	}

	if active.Company.RequireTwoFactor && active.sensitive() && !auth.HasTwoFactor(user) &&
		!r.RouteIs("two-factor.*") && !r.RouteIs("logout") {
		return web.RedirectRoute("two-factor.show").
			With("status", "Perusahaan ini mewajibkan verifikasi dua langkah untuk peran Anda. Aktifkan dulu untuk melanjutkan.")
	}

	return next(r.WithContext(With(r.Context(), active)))
}

func (a *Active) sensitive() bool {
	return slices.ContainsFunc(a.Roles, func(slug string) bool {
		role, _ := RoleNamed(slug)

		return role.Approves || slug == "super-admin" || slug == "finance"
	})
}

// Switch makes another company and branch active for the rest of the session. Branch 0 means all branches.
func Switch(r *web.Request, companyID, branchID int64) bool {
	active := From(r)
	if !slices.ContainsFunc(active.Companies, func(company models.Company) bool { return company.ID == companyID }) {
		return false
	}

	// Load checks the branch again, so one that the user can't work in is ignored.
	r.Session().Put(companyKey, companyID)
	r.Session().Put(branchKey, branchID)

	return true
}

// Can lets a request through when the user holds any of the permissions.
type Can []string

func (c Can) Handle(r *web.Request, next web.Next) *web.Response {
	if !From(r).Can(c...) {
		return web.Abort(http.StatusForbidden)
	}

	return next(r)
}
