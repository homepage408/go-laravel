package models

import (
	"time"

	"go.laravel.com/numeric"
)

type ChartOfAccount struct {
	ID          int64     `json:"id"`
	CompanyID   int64     `json:"company_id"`
	ParentID    *int64    `json:"parent_id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	AccountType string    `json:"account_type"`
	IsGroup     bool      `json:"is_group"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type JournalEntry struct {
	ID             int64     `json:"id"`
	CompanyID      int64     `json:"company_id"`
	BranchID       *int64    `json:"branch_id"`
	Number         string    `json:"number"`
	EntryDate      time.Time `json:"entry_date"`
	ReferenceType  *string   `json:"reference_type"`
	ReferenceID    *int64    `json:"reference_id"`
	IdempotencyKey string    `json:"idempotency_key"`
	Status         string    `json:"status"`
	Description    *string   `json:"description"`
	CreatedBy      *int64    `json:"created_by"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type JournalLine struct {
	ID             int64           `json:"id"`
	JournalEntryID int64           `json:"journal_entry_id"`
	AccountID      int64           `json:"account_id"`
	Debit          numeric.Decimal `json:"debit"`
	Credit         numeric.Decimal `json:"credit"`
	Memo           *string         `json:"memo"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

type VendorBill struct {
	ID              int64           `json:"id"`
	CompanyID       int64           `json:"company_id"`
	VendorID        int64           `json:"vendor_id"`
	PurchaseOrderID *int64          `json:"purchase_order_id"`
	GoodsReceiptID  *int64          `json:"goods_receipt_id"`
	Number          string          `json:"number"`
	Status          string          `json:"status"`
	BillDate        time.Time       `json:"bill_date"`
	DueDate         time.Time       `json:"due_date"`
	TotalAmount     numeric.Decimal `json:"total_amount"`
	PaidAmount      numeric.Decimal `json:"paid_amount"`
	MatchStatus     string          `json:"match_status"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

type CustomerInvoice struct {
	ID              int64           `json:"id"`
	CompanyID       int64           `json:"company_id"`
	CustomerID      int64           `json:"customer_id"`
	SalesOrderID    *int64          `json:"sales_order_id"`
	DeliveryOrderID *int64          `json:"delivery_order_id"`
	Number          string          `json:"number"`
	Status          string          `json:"status"`
	InvoiceDate     time.Time       `json:"invoice_date"`
	DueDate         time.Time       `json:"due_date"`
	TotalAmount     numeric.Decimal `json:"total_amount"`
	PaidAmount      numeric.Decimal `json:"paid_amount"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

type Payment struct {
	ID             int64           `json:"id"`
	CompanyID      int64           `json:"company_id"`
	Number         string          `json:"number"`
	PaymentType    string          `json:"payment_type"`
	ReferenceType  string          `json:"reference_type"`
	ReferenceID    int64           `json:"reference_id"`
	PaymentDate    time.Time       `json:"payment_date"`
	Amount         numeric.Decimal `json:"amount"`
	Method         string          `json:"method"`
	IdempotencyKey string          `json:"idempotency_key"`
	Notes          *string         `json:"notes"`
	CreatedBy      *int64          `json:"created_by"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}
