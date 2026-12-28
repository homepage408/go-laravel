package vendors

import (
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type VendorForm struct {
	Code             string `json:"code"`
	Name             string `json:"name"`
	Email            string `json:"email"`
	Phone            string `json:"phone"`
	PaymentTermsDays int    `json:"payment_terms_days"`
}

func (f *VendorForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.String, rule.Max(50)),
		rule.Field(&f.Name, rule.Required, rule.String, rule.Max(255)),
	)
}

func defaultCompanyID(r *web.Request) (int64, error) {
	company, err := model.Query[models.Company]().Where("code", "=", "DEFAULT").First(r)
	if err != nil {
		return 0, err
	}
	return company.ID, nil
}

func optString(s string) *string {
	t := strings.TrimSpace(s)
	if t == "" {
		return nil
	}
	return &t
}

func Index(r *web.Request) *web.Response {
	companyID, err := defaultCompanyID(r)
	if err != nil {
		return web.Fail(err)
	}

	items, err := model.Query[models.Vendor]().
		Where("company_id", "=", companyID).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Master/Vendors", map[string]any{
		"vendors": items,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[VendorForm]()
	if err != nil {
		return web.Fail(err)
	}

	companyID, err := defaultCompanyID(r)
	if err != nil {
		return web.Fail(err)
	}

	terms := form.PaymentTermsDays
	if terms <= 0 {
		terms = 30
	}

	v := models.Vendor{
		CompanyID:        companyID,
		Code:             strings.ToUpper(strings.TrimSpace(form.Code)),
		Name:             strings.TrimSpace(form.Name),
		Email:            optString(form.Email),
		Phone:            optString(form.Phone),
		PaymentTermsDays: terms,
		IsActive:         true,
	}

	err = model.Create(r, &v)
	if db.IsUniqueViolation(err) {
		return web.Invalid("code", "Kode ini sudah dipakai vendor lain.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("vendors.index").With("status", "Vendor created.")
}

func Destroy(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.Abort(404)
	}

	companyID, err := defaultCompanyID(r)
	if err != nil {
		return web.Fail(err)
	}

	_, err = db.From(r).Exec(r, `DELETE FROM vendors WHERE id = $1 AND company_id = $2`, id, companyID)
	if db.FailureOf(err) == db.ForeignKeyViolation {
		return web.Invalid("delete", "Vendor ini tidak dapat dihapus karena sudah dipakai di transaksi.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("vendors.index").With("status", "Vendor deleted.")
}
