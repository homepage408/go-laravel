package dashboard

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/models"
)

const listLimit = 8

func Show(r *web.Request) *web.Response {
	company, err := model.Query[models.Company]().WhereEq("code", "DEFAULT").First(r)
	if err != nil {
		return web.Fail(err)
	}

	stockValue, err := db.SelectOne[numeric.Decimal](r, `
		SELECT COALESCE(SUM(total_value), 0) FROM stock_balances WHERE company_id = ?
	`, company.ID)
	if err != nil {
		return web.Fail(err)
	}

	outOfStock, err := db.Select[models.Product](r, `
		SELECT products.* FROM products
		WHERE company_id = ? AND is_active AND NOT EXISTS (
			SELECT 1 FROM stock_balances WHERE product_id = products.id AND qty_on_hand > 0
		)
		ORDER BY name
	`, company.ID)
	if err != nil {
		return web.Fail(err)
	}

	entries, err := model.Query[models.StockLedgerEntry]().
		WhereEq("company_id", company.ID).
		OrderByDesc("id").
		Limit(listLimit).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	productIDs := make([]int64, 0, len(entries))
	for _, entry := range entries {
		productIDs = append(productIDs, entry.ProductID)
	}

	products, err := model.Query[models.Product]().WhereIn("id", productIDs).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	warehouses, err := model.Query[models.Warehouse]().WhereEq("company_id", company.ID).OrderBy("code").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	productCount, err := model.Query[models.Product]().WhereEq("company_id", company.ID).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard", inertia.Props{
		"company":         company.Name,
		"stockValue":      stockValue,
		"productCount":    productCount,
		"outOfStock":      outOfStock[:min(len(outOfStock), listLimit)],
		"outOfStockCount": len(outOfStock),
		"entries":         entries,
		"products":        products,
		"warehouses":      warehouses,
	})
}
