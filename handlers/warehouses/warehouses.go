package warehouses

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

type WarehouseForm struct {
	Code    string `json:"code"`
	Name    string `json:"name"`
	Address string `json:"address"`
}

func (f *WarehouseForm) Rules() validation.Rules {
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

func Index(r *web.Request) *web.Response {
	companyID, err := defaultCompanyID(r)
	if err != nil {
		return web.Fail(err)
	}

	items, err := model.Query[models.Warehouse]().
		Where("company_id", "=", companyID).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Master/Warehouses", map[string]any{
		"warehouses": items,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[WarehouseForm]()
	if err != nil {
		return web.Fail(err)
	}

	companyID, err := defaultCompanyID(r)
	if err != nil {
		return web.Fail(err)
	}

	var addr *string
	if trimmed := strings.TrimSpace(form.Address); trimmed != "" {
		addr = &trimmed
	}

	wh := models.Warehouse{
		CompanyID: companyID,
		Code:      strings.ToUpper(strings.TrimSpace(form.Code)),
		Name:      strings.TrimSpace(form.Name),
		Address:   addr,
		IsActive:  true,
	}

	err = model.Create(r, &wh)
	if db.IsUniqueViolation(err) {
		return web.Invalid("code", "Kode ini sudah dipakai gudang lain.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("warehouses.index").With("status", "Warehouse created.")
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

	_, err = db.From(r).Exec(r, `DELETE FROM warehouses WHERE id = $1 AND company_id = $2`, id, companyID)
	if db.FailureOf(err) == db.ForeignKeyViolation {
		return web.Invalid("delete", "Gudang ini tidak dapat dihapus karena sudah dipakai di stok atau transaksi.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("warehouses.index").With("status", "Warehouse deleted.")
}
