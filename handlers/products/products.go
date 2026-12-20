package products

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

type ProductForm struct {
	SKU          string  `json:"sku"`
	Name         string  `json:"name"`
	UOMID        int64   `json:"uom_id"`
	StandardCost float64 `json:"standard_cost"`
	SellingPrice float64 `json:"selling_price"`
}

func (f *ProductForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SKU, rule.Required, rule.String, rule.Max(100)),
		rule.Field(&f.Name, rule.Required, rule.String, rule.Max(255)),
		rule.Field(&f.UOMID, rule.Required),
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

	items, err := model.Query[models.Product]().
		Where("company_id", "=", companyID).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	uoms, err := model.Query[models.UOM]().
		Where("company_id", "=", companyID).
		OrderBy("code").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Master/Products", map[string]any{
		"products": items,
		"uoms":     uoms,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ProductForm]()
	if err != nil {
		return web.Fail(err)
	}

	companyID, err := defaultCompanyID(r)
	if err != nil {
		return web.Fail(err)
	}

	product := models.Product{
		CompanyID:    companyID,
		UOMID:        form.UOMID,
		SKU:          strings.ToUpper(strings.TrimSpace(form.SKU)),
		Name:         strings.TrimSpace(form.Name),
		StandardCost: form.StandardCost,
		SellingPrice: form.SellingPrice,
		IsActive:     true,
	}

	if err := model.Create(r, &product); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("products.index").With("status", "Product created.")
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

	if _, err := db.From(r).Exec(r, `DELETE FROM products WHERE id = $1 AND company_id = $2`, id, companyID); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("products.index").With("status", "Product deleted.")
}
