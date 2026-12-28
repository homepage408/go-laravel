package actions

import (
	"cmp"
	"context"
	"fmt"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/access"
	"app/models"
)

// StockMovement moves a quantity in (positive) or out (negative) of a warehouse.
// Incoming stock brings its Value. Outgoing stock leaves at the moving average.
type StockMovement struct {
	Key       string
	Product   int64
	Warehouse int64
	Qty       numeric.Decimal
	Value     numeric.Decimal
	// Release is how much of the quantity was reserved for this movement.
	Release numeric.Decimal
	Notes   string
}

// MoveStock posts the movements of a document and returns the value each one moved, in the same order.
// Run it in the transaction that posts the document.
func MoveStock(ctx context.Context, doc *models.Document, day date.Date, movements []StockMovement) ([]numeric.Decimal, error) {
	order := make([]int, len(movements))
	for i := range order {
		order[i] = i
	}
	// Locking in one order keeps two documents from deadlocking on each other's rows.
	slices.SortStableFunc(order, func(a, b int) int {
		return cmp.Or(cmp.Compare(movements[a].Product, movements[b].Product), cmp.Compare(movements[a].Warehouse, movements[b].Warehouse))
	})

	values := make([]numeric.Decimal, len(movements))
	for _, i := range order {
		value, err := moveStock(ctx, doc, day, movements[i])
		if err != nil {
			return nil, err
		}
		values[i] = value
	}

	return values, nil
}

func moveStock(ctx context.Context, doc *models.Document, day date.Date, movement StockMovement) (numeric.Decimal, error) {
	active := access.From(ctx)
	if movement.Qty.IsZero() {
		return numeric.Decimal{}, nil
	}

	balance, err := lockBalance(ctx, movement.Product, movement.Warehouse)
	if err != nil {
		return numeric.Decimal{}, err
	}

	key := fmt.Sprintf("%s:%d:%s", doc.Kind, doc.ID, movement.Key)
	previous, err := model.Query[models.StockLedgerEntry]().WhereEq("idempotency_key", key).Get(ctx)
	if err != nil {
		return numeric.Decimal{}, err
	}
	if len(previous) > 0 {
		return previous[0].Value.Abs(), nil
	}

	entry := models.StockLedgerEntry{
		CompanyID:      active.Company.ID,
		ProductID:      movement.Product,
		WarehouseID:    movement.Warehouse,
		ReferenceType:  doc.Kind,
		ReferenceID:    doc.ID,
		DocumentID:     &doc.ID,
		IdempotencyKey: key,
		EntryDate:      day,
		CreatedBy:      &active.User.ID,
		CreatedAt:      date.Now(ctx).UTC(),
	}
	if movement.Notes != "" {
		entry.Notes = &movement.Notes
	}

	value := movement.Value
	if movement.Qty.Sign() > 0 {
		entry.QtyIn = movement.Qty
		entry.Value = value
	} else {
		qty := movement.Qty.Neg()
		balance.QtyReserved = balance.QtyReserved.Sub(movement.Release)
		if available := balance.QtyOnHand.Sub(balance.QtyReserved); available.Cmp(qty) < 0 {
			return numeric.Decimal{}, notEnoughStock(ctx, movement.Product, available)
		}

		// Take a share of the value, so the last unit out leaves no rounding residue...
		value = balance.TotalValue.Sub(balance.TotalValue.Mul(balance.QtyOnHand.Sub(qty)).Div(balance.QtyOnHand, 2))
		entry.QtyOut = qty
		entry.Value = value.Neg()
	}
	entry.UnitCost = value.Div(movement.Qty.Abs(), 6)

	balance.QtyOnHand = balance.QtyOnHand.Add(movement.Qty)
	balance.TotalValue = balance.TotalValue.Add(entry.Value)
	if movement.Qty.Sign() > 0 {
		balance.AvgCost = balance.TotalValue.Div(balance.QtyOnHand, 6)
	}
	entry.BalanceQty = balance.QtyOnHand
	entry.BalanceValue = balance.TotalValue

	if err := model.Save(ctx, &balance); err != nil {
		return numeric.Decimal{}, err
	}

	return value, model.Create(ctx, &entry)
}

func lockBalance(ctx context.Context, product, warehouse int64) (models.StockBalance, error) {
	company := access.From(ctx).Company.ID

	if _, err := db.Exec(ctx, `
		INSERT INTO stock_balances (company_id, product_id, warehouse_id, created_at, updated_at)
		VALUES (?, ?, ?, NOW(), NOW())
		ON CONFLICT (company_id, product_id, warehouse_id) DO NOTHING
	`, company, product, warehouse); err != nil {
		return models.StockBalance{}, err
	}

	return model.Query[models.StockBalance]().
		WhereEq("company_id", company).
		WhereEq("product_id", product).
		WhereEq("warehouse_id", warehouse).
		LockForUpdate().
		First(ctx)
}

func notEnoughStock(ctx context.Context, productID int64, available numeric.Decimal) error {
	product, err := model.Find[models.Product](ctx, productID)
	if err != nil {
		return err
	}

	return problem("document", "Stok %s tidak cukup. Yang tersedia hanya %s.", product.Name, written(available))
}

func trim(qty numeric.Decimal) string {
	for places := range 4 {
		if rounded := qty.Round(places); rounded.Equal(qty) {
			return rounded.String()
		}
	}

	return qty.String()
}

// reserve sets aside what is available for each line of a sales order.
func reserve(ctx context.Context, order *models.Document, lines []models.DocumentLine) error {
	delivered, err := consumed(ctx, lineIDs(lines), "delivery_order")
	if err != nil {
		return err
	}

	sorted := slices.Clone(lines)
	slices.SortFunc(sorted, func(a, b models.DocumentLine) int { return cmp.Compare(*a.ProductID, *b.ProductID) })

	for _, line := range sorted {
		balance, err := lockBalance(ctx, *line.ProductID, *order.WarehouseID)
		if err != nil {
			return err
		}

		held, err := db.SelectOne[numeric.Decimal](ctx, `
			SELECT COALESCE(SUM(qty), 0) FROM stock_reservations WHERE document_line_id = ?
		`, line.ID)
		if err != nil {
			return err
		}

		needed := line.BaseQty.Sub(delivered[line.ID].Qty).Sub(held)
		extra := smallest(needed, balance.QtyOnHand.Sub(balance.QtyReserved))
		if extra.Sign() <= 0 {
			continue
		}

		balance.QtyReserved = balance.QtyReserved.Add(extra)
		if err := model.Save(ctx, &balance); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, `
			INSERT INTO stock_reservations (company_id, document_line_id, product_id, warehouse_id, qty, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, NOW(), NOW())
			ON CONFLICT (document_line_id) DO UPDATE SET qty = stock_reservations.qty + EXCLUDED.qty, updated_at = NOW()
		`, order.CompanyID, line.ID, *line.ProductID, *order.WarehouseID, extra); err != nil {
			return err
		}
	}

	return nil
}

// release frees up to qty of a line's reservation and returns how much it freed. The balance keeps the reservation
// until the caller changes it, because a delivery lowers stock and reservation together.
func release(ctx context.Context, lineID int64, qty numeric.Decimal) (numeric.Decimal, error) {
	held, err := db.Select[numeric.Decimal](ctx, `SELECT qty FROM stock_reservations WHERE document_line_id = ? FOR UPDATE`, lineID)
	if err != nil || len(held) == 0 {
		return numeric.Decimal{}, err
	}

	freed := smallest(held[0], qty)
	_, err = db.Exec(ctx, `UPDATE stock_reservations SET qty = qty - ?, updated_at = NOW() WHERE document_line_id = ?`, freed, lineID)

	return freed, err
}

// releaseAll drops what is still reserved for a sales order.
func releaseAll(ctx context.Context, lines []models.DocumentLine) error {
	sorted := slices.Clone(lines)
	slices.SortFunc(sorted, func(a, b models.DocumentLine) int { return cmp.Compare(*a.ProductID, *b.ProductID) })

	for _, line := range sorted {
		if _, err := db.Exec(ctx, `
			UPDATE stock_balances SET qty_reserved = stock_balances.qty_reserved - held.qty, updated_at = NOW()
			FROM stock_reservations AS held
			WHERE held.document_line_id = ? AND stock_balances.product_id = held.product_id
				AND stock_balances.warehouse_id = held.warehouse_id
		`, line.ID); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, `DELETE FROM stock_reservations WHERE document_line_id = ?`, line.ID); err != nil {
			return err
		}
	}

	return nil
}

func smallest(a, b numeric.Decimal) numeric.Decimal {
	if a.Cmp(b) < 0 {
		return a
	}

	return b
}
