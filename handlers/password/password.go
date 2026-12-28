package password

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Form struct {
	Current      string `json:"current_password"`
	Password     string `json:"password"`
	Confirmation string `json:"password_confirmation"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Current, rule.Required),
		rule.Field(&f.Password, rule.Required, rule.Min(12), rule.Max(72)),
	)
}

func Show(r *web.Request) *web.Response {
	return inertia.Render("Settings/Password", nil)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if !auth.CheckPassword(r, form.Current) {
		return web.Invalid("current_password", "Kata sandi sekarang salah.")
	}
	if form.Password != form.Confirmation {
		return web.Invalid("password_confirmation", "Ulangi kata sandi baru dengan tepat.")
	}
	// This also signs the user out on their other devices.
	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, actions.Change{Action: "password", Entity: "user", ID: models.CurrentUser(r).ID}); err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", "Kata sandi diganti. Perangkat lain sudah dikeluarkan.")
}
