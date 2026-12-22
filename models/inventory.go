package models

import (
	"time"

	"go.laravel.com/numeric"
)

type StockLedgerEntry struct {
	ID             int64           `json:"id"`
	CompanyID      int64           `json:"company_id"`
	ProductID      int64           `json:"product_id"`
	WarehouseID    int64           `json:"warehouse_id"`
	ReferenceType  string          `json:"reference_type"`
	ReferenceID    int64           `json:"reference_id"`
	IdempotencyKey string          `json:"idempotency_key"`
	QtyIn          numeric.Decimal `json:"qty_in"`
	QtyOut         numeric.Decimal `json:"qty_out"`
	UnitCost       numeric.Decimal `json:"unit_cost"`
	BatchNo        *string         `json:"batch_no"`
	ExpiryDate     *time.Time      `json:"expiry_date"`
	Notes          *string         `json:"notes"`
	CreatedBy      *int64          `json:"created_by"`
	CreatedAt      time.Time       `json:"created_at"`
}

type StockBalance struct {
	ID          int64           `json:"id"`
	CompanyID   int64           `json:"company_id"`
	ProductID   int64           `json:"product_id"`
	WarehouseID int64           `json:"warehouse_id"`
	QtyOnHand   numeric.Decimal `json:"qty_on_hand"`
	AvgCost     numeric.Decimal `json:"avg_cost"`
	TotalValue  numeric.Decimal `json:"total_value"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

type StockAdjustment struct {
	ID          int64     `json:"id"`
	CompanyID   int64     `json:"company_id"`
	WarehouseID int64     `json:"warehouse_id"`
	Number      string    `json:"number"`
	Status      string    `json:"status"`
	Reason      *string   `json:"reason"`
	CreatedBy   *int64    `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type StockTransfer struct {
	ID              int64     `json:"id"`
	CompanyID       int64     `json:"company_id"`
	FromWarehouseID int64     `json:"from_warehouse_id"`
	ToWarehouseID   int64     `json:"to_warehouse_id"`
	Number          string    `json:"number"`
	Status          string    `json:"status"`
	Notes           *string   `json:"notes"`
	CreatedBy       *int64    `json:"created_by"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}
