package actions

import (
	"context"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

var ErrInsufficientStock = errors.New("the quantity exceeds the stock on hand")

// StockMovement moves stock in or out, so exactly one of QtyIn and QtyOut is positive.
// UnitCost is only read for incoming stock. Outgoing stock leaves at the moving average.
type StockMovement struct {
	CompanyID      int64
	ProductID      int64
	WarehouseID    int64
	ReferenceType  string
	ReferenceID    int64
	IdempotencyKey string
	QtyIn          numeric.Decimal
	QtyOut         numeric.Decimal
	UnitCost       numeric.Decimal
	Notes          *string
	CreatedBy      *int64
}

// PostStockMovement updates the balance and appends the ledger entry in one transaction.
// Repeating a movement with the same idempotency key does nothing.
func PostStockMovement(ctx context.Context, movement StockMovement) error {
	if movement.QtyIn.Sign() < 0 || movement.QtyOut.Sign() < 0 || movement.QtyIn.Sign()+movement.QtyOut.Sign() != 1 {
		return errors.New("a stock movement needs either a positive QtyIn or a positive QtyOut")
	}

	return db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		balance, err := lockStockBalance(ctx, movement)
		if err != nil {
			return err
		}

		posted, err := model.Query[models.StockLedgerEntry]().
			WhereEq("idempotency_key", movement.IdempotencyKey).
			Exists(ctx)
		if err != nil || posted {
			return err
		}

		unitCost := movement.UnitCost
		if movement.QtyOut.Sign() > 0 {
			unitCost = balance.AvgCost
		}

		if err := applyMovement(&balance, movement); err != nil {
			return err
		}
		if err := model.Save(ctx, &balance); err != nil {
			return err
		}

		return model.Create(ctx, &models.StockLedgerEntry{
			CompanyID:      movement.CompanyID,
			ProductID:      movement.ProductID,
			WarehouseID:    movement.WarehouseID,
			ReferenceType:  movement.ReferenceType,
			ReferenceID:    movement.ReferenceID,
			IdempotencyKey: movement.IdempotencyKey,
			QtyIn:          movement.QtyIn,
			QtyOut:         movement.QtyOut,
			UnitCost:       unitCost,
			Notes:          movement.Notes,
			CreatedBy:      movement.CreatedBy,
			CreatedAt:      date.Now(ctx).UTC(),
		})
	})
}

func lockStockBalance(ctx context.Context, movement StockMovement) (models.StockBalance, error) {
	_, err := db.Exec(ctx, `
		INSERT INTO stock_balances (company_id, product_id, warehouse_id, created_at, updated_at)
		VALUES (?, ?, ?, NOW(), NOW())
		ON CONFLICT (company_id, product_id, warehouse_id) DO NOTHING
	`, movement.CompanyID, movement.ProductID, movement.WarehouseID)
	if err != nil {
		return models.StockBalance{}, err
	}

	return model.Query[models.StockBalance]().
		WhereEq("company_id", movement.CompanyID).
		WhereEq("product_id", movement.ProductID).
		WhereEq("warehouse_id", movement.WarehouseID).
		LockForUpdate().
		First(ctx)
}

func applyMovement(balance *models.StockBalance, movement StockMovement) error {
	if movement.QtyIn.Sign() > 0 {
		balance.QtyOnHand = balance.QtyOnHand.Add(movement.QtyIn)
		balance.TotalValue = balance.TotalValue.Add(movement.QtyIn.Mul(movement.UnitCost).Round(2))
		balance.AvgCost = balance.TotalValue.Div(balance.QtyOnHand, 6)

		return nil
	}

	remaining := balance.QtyOnHand.Sub(movement.QtyOut)
	if remaining.Sign() < 0 {
		return ErrInsufficientStock
	}

	// Take a share of the value, so the last unit out leaves no rounding residue...
	balance.TotalValue = balance.TotalValue.Mul(remaining).Div(balance.QtyOnHand, 2)
	balance.QtyOnHand = remaining

	return nil
}
