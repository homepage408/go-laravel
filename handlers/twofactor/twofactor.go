package twofactor

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type CodeForm struct {
	Code string `json:"code"`
}

func (f *CodeForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Code, rule.Required, rule.Max(100)))
}

type PasswordForm struct {
	Password string `json:"password"`
}

func (f *PasswordForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required))
}

func ShowChallenge(r *web.Request) *web.Response {
	user, err := auth.ChallengedUser[models.User](r)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		return web.RedirectRoute("login")
	}

	return inertia.Render("Auth/TwoFactorChallenge", nil)
}

func Challenge(r *web.Request) *web.Response {
	form, err := r.Validate[CodeForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.CompleteTwoFactorChallenge(r, form.Code); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("dashboard")
}

func Show(r *web.Request) *web.Response {
	inertia.EncryptHistory(r)

	pending, err := auth.PendingTwoFactorSetup(r)
	if err != nil {
		return web.Fail(err)
	}

	var setup map[string]string
	if pending != nil {
		svg, err := pending.QRCodeSVG()
		if err != nil {
			return web.Fail(err)
		}
		setup = map[string]string{"qrCode": svg, "key": pending.Secret()}
	}

	// Recovery codes are only shown once, right after they are made.
	var codes []string
	credentials := models.CurrentUser(r).TwoFactorCredentials()
	if show, _ := r.Session().Pull[bool]("show_recovery_codes"); show && credentials != nil {
		codes = credentials.RecoveryCodes()
	}

	return inertia.Render("Settings/TwoFactor", inertia.Props{
		"enabled":       credentials != nil,
		"setup":         setup,
		"recoveryCodes": codes,
	})
}

func Store(r *web.Request) *web.Response {
	if err := auth.EnableTwoFactor(r); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("two-factor.show")
}

func Confirm(r *web.Request) *web.Response {
	form, err := r.Validate[CodeForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.ConfirmTwoFactor(r, form.Code); err != nil {
		return web.Fail(err)
	}
	r.Session().Put("show_recovery_codes", true)

	return web.RedirectRoute("two-factor.show").With("status", "Verifikasi dua langkah aktif. Simpan kode pemulihan di bawah ini.")
}

func Destroy(r *web.Request) *web.Response {
	form, err := r.Validate[PasswordForm]()
	if err != nil {
		return web.Fail(err)
	}
	if !auth.CheckPassword(r, form.Password) {
		return web.Invalid("password", "Kata sandi salah.")
	}
	if err := auth.DisableTwoFactor(r); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("two-factor.show").With("status", "Verifikasi dua langkah dimatikan.")
}
