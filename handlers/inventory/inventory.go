package inventory

import (
	"crypto/rand"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type MovementForm struct {
	IdempotencyKey string           `json:"idempotency_key"`
	ProductID      int64            `json:"product_id"`
	WarehouseID    int64            `json:"warehouse_id"`
	Direction      string           `json:"direction"`
	Qty            numeric.Decimal  `json:"qty"`
	UnitCost       *numeric.Decimal `json:"unit_cost"`
	Notes          string           `json:"notes"`
}

func (f *MovementForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.IdempotencyKey, rule.Required, rule.Max(64)),
		rule.Field(&f.ProductID, rule.Required),
		rule.Field(&f.WarehouseID, rule.Required),
		rule.Field(&f.Direction, rule.Required, rule.In("in", "out")),
		rule.Field(&f.Qty, rule.Required, rule.DecimalBetween(0, 4), rule.Min(0.0001), rule.Max(1_000_000_000)),
		rule.Field(&f.UnitCost, rule.DecimalBetween(0, 6), rule.Min(0), rule.Max(100_000_000_000)),
		rule.Field(&f.Notes, rule.Max(255)),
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
		"balances":    balances,
		"entries":     entries,
		"products":    products,
		"warehouses":  warehouses,
		"movementKey": rand.Text(),
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[MovementForm]()
	if err != nil {
		return web.Fail(err)
	}

	if form.Direction == "in" && form.UnitCost == nil {
		return web.Invalid("unit_cost", "The unit cost is required for incoming stock.")
	}

	companyID, err := defaultCompanyID(r)
	if err != nil {
		return web.Fail(err)
	}

	productExists, err := model.Query[models.Product]().
		WhereEq("id", form.ProductID).
		WhereEq("company_id", companyID).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if !productExists {
		return web.Invalid("product_id", "The selected product is invalid.")
	}

	warehouseExists, err := model.Query[models.Warehouse]().
		WhereEq("id", form.WarehouseID).
		WhereEq("company_id", companyID).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if !warehouseExists {
		return web.Invalid("warehouse_id", "The selected warehouse is invalid.")
	}

	movement := actions.StockMovement{
		CompanyID:      companyID,
		ProductID:      form.ProductID,
		WarehouseID:    form.WarehouseID,
		ReferenceType:  "manual",
		IdempotencyKey: fmt.Sprintf("manual:%d:%s", companyID, form.IdempotencyKey),
		CreatedBy:      &models.CurrentUser(r).ID,
	}
	if form.Direction == "in" {
		movement.QtyIn = form.Qty
		movement.UnitCost = *form.UnitCost
	} else {
		movement.QtyOut = form.Qty
	}
	if notes := strings.TrimSpace(form.Notes); notes != "" {
		movement.Notes = &notes
	}

	err = actions.PostStockMovement(r, movement)
	if errors.Is(err, actions.ErrInsufficientStock) {
		return web.Invalid("qty", "The quantity exceeds the stock on hand.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("inventory.index").With("status", "Stock movement recorded.")
}
