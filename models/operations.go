package models

import (
	"time"

	"go.laravel.com/numeric"
)

type PurchaseOrder struct {
	ID           int64           `json:"id"`
	CompanyID    int64           `json:"company_id"`
	BranchID     *int64          `json:"branch_id"`
	VendorID     int64           `json:"vendor_id"`
	Number       string          `json:"number"`
	Status       string          `json:"status"`
	OrderDate    time.Time       `json:"order_date"`
	ExpectedDate *time.Time      `json:"expected_date"`
	TotalAmount  numeric.Decimal `json:"total_amount"`
	Notes        *string         `json:"notes"`
	CreatedBy    *int64          `json:"created_by"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

type PurchaseOrderItem struct {
	ID              int64           `json:"id"`
	PurchaseOrderID int64           `json:"purchase_order_id"`
	ProductID       int64           `json:"product_id"`
	QtyOrdered      numeric.Decimal `json:"qty_ordered"`
	QtyReceived     numeric.Decimal `json:"qty_received"`
	UnitPrice       numeric.Decimal `json:"unit_price"`
	Subtotal        numeric.Decimal `json:"subtotal"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

type GoodsReceipt struct {
	ID              int64      `json:"id"`
	CompanyID       int64      `json:"company_id"`
	PurchaseOrderID int64      `json:"purchase_order_id"`
	WarehouseID     int64      `json:"warehouse_id"`
	Number          string     `json:"number"`
	Status          string     `json:"status"`
	ReceivedAt      *time.Time `json:"received_at"`
	Notes           *string    `json:"notes"`
	CreatedBy       *int64     `json:"created_by"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type SalesOrder struct {
	ID          int64           `json:"id"`
	CompanyID   int64           `json:"company_id"`
	BranchID    *int64          `json:"branch_id"`
	CustomerID  int64           `json:"customer_id"`
	Number      string          `json:"number"`
	Status      string          `json:"status"`
	OrderDate   time.Time       `json:"order_date"`
	TotalAmount numeric.Decimal `json:"total_amount"`
	Notes       *string         `json:"notes"`
	CreatedBy   *int64          `json:"created_by"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

type SalesOrderItem struct {
	ID           int64           `json:"id"`
	SalesOrderID int64           `json:"sales_order_id"`
	ProductID    int64           `json:"product_id"`
	QtyOrdered   numeric.Decimal `json:"qty_ordered"`
	QtyDelivered numeric.Decimal `json:"qty_delivered"`
	UnitPrice    numeric.Decimal `json:"unit_price"`
	Subtotal     numeric.Decimal `json:"subtotal"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

type DeliveryOrder struct {
	ID           int64      `json:"id"`
	CompanyID    int64      `json:"company_id"`
	SalesOrderID int64      `json:"sales_order_id"`
	WarehouseID  int64      `json:"warehouse_id"`
	Number       string     `json:"number"`
	Status       string     `json:"status"`
	DeliveredAt  *time.Time `json:"delivered_at"`
	Notes        *string    `json:"notes"`
	CreatedBy    *int64     `json:"created_by"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}
