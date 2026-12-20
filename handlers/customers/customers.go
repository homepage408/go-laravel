package customers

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

type CustomerForm struct {
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	Email       string  `json:"email"`
	Phone       string  `json:"phone"`
	CreditLimit float64 `json:"credit_limit"`
}

func (f *CustomerForm) Rules() validation.Rules {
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

	items, err := model.Query[models.Customer]().
		Where("company_id", "=", companyID).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Master/Customers", map[string]any{
		"customers": items,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[CustomerForm]()
	if err != nil {
		return web.Fail(err)
	}

	companyID, err := defaultCompanyID(r)
	if err != nil {
		return web.Fail(err)
	}

	c := models.Customer{
		CompanyID:   companyID,
		Code:        strings.ToUpper(strings.TrimSpace(form.Code)),
		Name:        strings.TrimSpace(form.Name),
		Email:       optString(form.Email),
		Phone:       optString(form.Phone),
		CreditLimit: form.CreditLimit,
		IsActive:    true,
	}

	if err := model.Create(r, &c); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("customers.index").With("status", "Customer created.")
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

	if _, err := db.From(r).Exec(r, `DELETE FROM customers WHERE id = $1 AND company_id = $2`, id, companyID); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("customers.index").With("status", "Customer deleted.")
}
