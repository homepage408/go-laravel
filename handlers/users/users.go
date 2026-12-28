package users

import (
	"context"
	"net/http"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/actions"
	"app/handlers/documents"
	"app/models"
	"app/table"
)

func Index(r *web.Request) *web.Response {
	active := access.From(r)
	rows, err := table.Query(r, `
		SELECT users.id, users.name, users.email, users.deactivated_at IS NULL AS is_active, users.two_factor IS NOT NULL AS two_factor,
			json_agg(json_build_object('role', roles.slug, 'branch_id', user_roles.branch_id) ORDER BY roles.name) AS grants
		FROM users JOIN user_roles ON user_roles.user_id = users.id AND user_roles.company_id = ?
		JOIN roles ON roles.id = user_roles.role_id
		GROUP BY users.id ORDER BY users.deactivated_at IS NOT NULL, users.name
	`, active.Company.ID)
	if err != nil {
		return web.Fail(err)
	}

	roles := make([]inertia.Props, len(access.Roles))
	for i, role := range access.Roles {
		roles[i] = inertia.Props{"slug": role.Slug, "name": role.Name, "description": role.Description}
	}

	return inertia.Render("Users/Index", inertia.Props{"users": rows, "roles": roles, "branches": active.Branches, "self": active.User.ID})
}

type Form struct {
	Name      string          `json:"name"`
	Email     string          `json:"email"`
	Password  string          `json:"password"`
	Grants    []actions.Grant `json:"grants"`
	Confirmed bool            `json:"confirmed"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Name, rule.Max(255)),
		rule.Field(&f.Password, rule.Min(12), rule.Max(72)),
		rule.Field(&f.Grants, rule.Required),
	)
}

// Store creates a user, or lets someone who already has an account into this company.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	address := strings.ToLower(strings.TrimSpace(form.Email))

	err = db.Transaction(r, func(ctx context.Context) error {
		found, err := model.Query[models.User]().WhereEq("email", address).Get(ctx)
		if err != nil {
			return err
		}
		if len(found) > 0 {
			member, err := db.SelectOne[bool](ctx, `SELECT EXISTS (SELECT 1 FROM user_roles WHERE user_id = ? AND company_id = ?)`, found[0].ID, access.From(ctx).Company.ID)
			if err != nil {
				return err
			}
			if member {
				return &actions.Problem{Field: "email", Message: "Pengguna ini sudah ada di perusahaan ini."}
			}

			return actions.SetRoles(ctx, &found[0], form.Grants, form.Confirmed)
		}

		if strings.TrimSpace(form.Name) == "" {
			return &actions.Problem{Field: "name", Message: "Nama wajib diisi."}
		}
		if form.Password == "" {
			return &actions.Problem{Field: "password", Message: "Kata sandi awal wajib diisi."}
		}
		password, err := hash.Make(ctx, form.Password)
		if err != nil {
			return err
		}
		user := models.User{Name: strings.TrimSpace(form.Name), Email: address, Password: password}
		if err := model.Create(ctx, &user); err != nil {
			return err
		}
		if err := actions.Audit(ctx, actions.Change{Action: "created", Entity: "user", ID: user.ID, New: map[string]any{"name": user.Name, "email": user.Email}}); err != nil {
			return err
		}

		return actions.SetRoles(ctx, &user, form.Grants, form.Confirmed)
	})
	if err != nil {
		return documents.Failed(err)
	}

	return web.Back().With("status", "Pengguna disimpan.")
}

// member finds a user of the active company.
func member(r *web.Request) (*models.User, error) {
	id, err := r.PathInt("id")
	if err != nil {
		return nil, err
	}
	users, err := db.Select[models.User](r, `
		SELECT users.* FROM users WHERE id = ? AND EXISTS (SELECT 1 FROM user_roles WHERE user_id = users.id AND company_id = ?)
	`, id, access.From(r).Company.ID)
	if err != nil {
		return nil, err
	}
	if len(users) == 0 {
		return nil, &web.Error{Status: http.StatusNotFound}
	}

	return &users[0], nil
}

type RolesForm struct {
	Grants    []actions.Grant `json:"grants"`
	Confirmed bool            `json:"confirmed"`
}

func Update(r *web.Request) *web.Response {
	user, err := member(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[RolesForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.SetRoles(r, user, form.Grants, form.Confirmed); err != nil {
		return documents.Failed(err)
	}

	return web.Back().With("status", "Peran "+user.Name+" disimpan.")
}

type StatusForm struct {
	Active bool `json:"active"`
}

// UpdateStatus deactivates or reactivates an account. It works across companies, so only someone who manages
// users in every company of that person may do it.
func UpdateStatus(r *web.Request) *web.Response {
	user, err := member(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[StatusForm]()
	if err != nil {
		return web.Fail(err)
	}
	active := access.From(r)
	if user.ID == active.User.ID {
		return web.Invalid("active", "Anda tidak dapat menonaktifkan akun Anda sendiri.")
	}

	companies, err := db.Select[int64](r, `SELECT DISTINCT company_id FROM user_roles WHERE user_id = ?`, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	managed, err := db.Select[int64](r, `
		SELECT DISTINCT company_id FROM user_roles JOIN roles ON roles.id = user_roles.role_id
		WHERE user_id = ? AND roles.slug = 'super-admin' AND branch_id IS NULL
	`, active.User.ID)
	if err != nil {
		return web.Fail(err)
	}
	for _, company := range companies {
		if !slices.Contains(managed, company) {
			return web.Invalid("active", "Orang ini juga bekerja di perusahaan lain. Hapus saja perannya di perusahaan ini.")
		}
	}

	action := "activated"
	user.DeactivatedAt = nil
	if !form.Active {
		action = "deactivated"
		user.DeactivatedAt = new(date.Now(r).UTC())
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Save(ctx, user); err != nil {
			return err
		}

		return actions.Audit(ctx, actions.Change{Action: action, Entity: "user", ID: user.ID})
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", map[bool]string{true: user.Name + " dapat masuk lagi.", false: user.Name + " tidak dapat masuk lagi."}[form.Active])
}
