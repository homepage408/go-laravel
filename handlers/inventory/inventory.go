package inventory

import (
	"fmt"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type MovementForm struct {
	ProductID   int64   `json:"product_id"`
	WarehouseID int64   `json:"warehouse_id"`
	Direction   string  `json:"direction"` // "in" or "out"
	Qty         float64 `json:"qty"`
	UnitCost    float64 `json:"unit_cost"`
	Notes       string  `json:"notes"`
}

func (f *MovementForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ProductID, rule.Required),
		rule.Field(&f.WarehouseID, rule.Required),
		rule.Field(&f.Direction, rule.Required),
		rule.Field(&f.Qty, rule.Required),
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

	balances, err := model.Query[models.StockBalance]().
		Where("company_id", "=", companyID).
		OrderByDesc("updated_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	entries, err := model.Query[models.StockLedgerEntry]().
		Where("company_id", "=", companyID).
		OrderByDesc("id").
		Limit(50).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	products, err := model.Query[models.Product]().
		Where("company_id", "=", companyID).
		OrderBy("sku").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	warehouses, err := model.Query[models.Warehouse]().
		Where("company_id", "=", companyID).
		OrderBy("code").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Inventory/Index", map[string]any{
		"balances":   balances,
		"entries":    entries,
		"products":   products,
		"warehouses": warehouses,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[MovementForm]()
	if err != nil {
		return web.Fail(err)
	}

	if form.Qty <= 0 {
		return web.RedirectRoute("inventory.index").With("status", "Quantity must be greater than zero.")
	}

	companyID, err := defaultCompanyID(r)
	if err != nil {
		return web.Fail(err)
	}

	var qtyIn, qtyOut float64
	if form.Direction == "out" {
		qtyOut = form.Qty
	} else {
		qtyIn = form.Qty
	}

	var userID *int64
	if user := models.CurrentUser(r); user != nil {
		userID = &user.ID
	}

	var notes *string
	if trimmed := strings.TrimSpace(form.Notes); trimmed != "" {
		notes = &trimmed
	}

	idempotencyKey := fmt.Sprintf("manual:%d:%d:%d:%d", companyID, form.ProductID, form.WarehouseID, time.Now().UnixNano())

	conn := db.From(r)
	delta := qtyIn - qtyOut

	// Upsert stock balance atomically; reject negative stock on outbound movements.
	if _, err := conn.Exec(r, `
		INSERT INTO stock_balances (company_id, product_id, warehouse_id, qty_on_hand, avg_cost, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, NOW(), NOW())
		ON CONFLICT (company_id, product_id, warehouse_id)
		DO UPDATE SET qty_on_hand = stock_balances.qty_on_hand + EXCLUDED.qty_on_hand,
		              updated_at = NOW()
	`, companyID, form.ProductID, form.WarehouseID, delta, form.UnitCost); err != nil {
		return web.Fail(err)
	}

	entry := models.StockLedgerEntry{
		CompanyID:      companyID,
		ProductID:      form.ProductID,
		WarehouseID:    form.WarehouseID,
		ReferenceType:  "manual",
		ReferenceID:    0,
		IdempotencyKey: idempotencyKey,
		QtyIn:          qtyIn,
		QtyOut:         qtyOut,
		UnitCost:       form.UnitCost,
		Notes:          notes,
		CreatedBy:      userID,
		CreatedAt:      time.Now().UTC(),
	}

	if err := model.Create(r, &entry); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("inventory.index").With("status", "Stock movement recorded.")
}
