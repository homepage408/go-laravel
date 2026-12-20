package models

import "time"

type StockLedgerEntry struct {
	ID             int64      `json:"id"`
	CompanyID      int64      `json:"company_id"`
	ProductID      int64      `json:"product_id"`
	WarehouseID    int64      `json:"warehouse_id"`
	ReferenceType  string     `json:"reference_type"`
	ReferenceID    int64      `json:"reference_id"`
	IdempotencyKey string     `json:"idempotency_key"`
	QtyIn          float64    `json:"qty_in"`
	QtyOut         float64    `json:"qty_out"`
	UnitCost       float64    `json:"unit_cost"`
	BatchNo        *string    `json:"batch_no"`
	ExpiryDate     *time.Time `json:"expiry_date"`
	Notes          *string    `json:"notes"`
	CreatedBy      *int64     `json:"created_by"`
	CreatedAt      time.Time  `json:"created_at"`
}

type StockBalance struct {
	ID          int64     `json:"id"`
	CompanyID   int64     `json:"company_id"`
	ProductID   int64     `json:"product_id"`
	WarehouseID int64     `json:"warehouse_id"`
	QtyOnHand   float64   `json:"qty_on_hand"`
	AvgCost     float64   `json:"avg_cost"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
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
