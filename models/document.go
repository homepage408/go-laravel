package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

// Document is any business document, from a purchase request to a journal. Kind says which one.
type Document struct {
	ID                  int64           `json:"id"`
	CompanyID           int64           `json:"company_id"`
	BranchID            *int64          `json:"branch_id"`
	Kind                string          `json:"kind"`
	Number              *string         `json:"number"`
	Status              string          `json:"status"`
	Revision            int             `json:"revision"`
	DocDate             date.Date       `json:"doc_date"`
	DueDate             *date.Date      `json:"due_date"`
	CustomerID          *int64          `json:"customer_id"`
	VendorID            *int64          `json:"vendor_id"`
	WarehouseID         *int64          `json:"warehouse_id"`
	ToWarehouseID       *int64          `json:"to_warehouse_id"`
	BankAccountID       *int64          `json:"bank_account_id"`
	ToBankAccountID     *int64          `json:"to_bank_account_id"`
	VendorBankAccountID *int64          `json:"vendor_bank_account_id"`
	SourceID            *int64          `json:"source_id"`
	AdvanceTaxCodeID    *int64          `json:"advance_tax_code_id"`
	Reference           *string         `json:"reference"`
	TaxInvoiceNo        *string         `json:"tax_invoice_no"`
	WithholdingNo       *string         `json:"withholding_no"`
	Variant             *string         `json:"variant"`
	Notes               *string         `json:"notes"`
	HoldReason          *string         `json:"hold_reason"`
	Subtotal            numeric.Decimal `json:"subtotal"`
	TaxBase             numeric.Decimal `json:"tax_base"`
	TaxAmount           numeric.Decimal `json:"tax_amount"`
	Withheld            numeric.Decimal `json:"withheld"`
	Total               numeric.Decimal `json:"total"`
	Settled             numeric.Decimal `json:"settled"`
	FormKey             string          `json:"-"`
	CreatedBy           int64           `json:"created_by"`
	SubmittedAt         *time.Time      `json:"submitted_at"`
	PostedBy            *int64          `json:"posted_by"`
	PostedAt            *time.Time      `json:"posted_at"`
	ReversedAt          *time.Time      `json:"reversed_at"`
	CreatedAt           time.Time       `json:"created_at"`
	UpdatedAt           time.Time       `json:"updated_at"`
}

// Open is the part of the document's total that no payment or note has settled yet.
func (d Document) Open() numeric.Decimal {
	return d.Total.Sub(d.Settled)
}

type DocumentLine struct {
	ID                int64            `json:"id"`
	CompanyID         int64            `json:"company_id"`
	DocumentID        int64            `json:"document_id"`
	Position          int              `json:"position"`
	ProductID         *int64           `json:"product_id"`
	AccountID         *int64           `json:"account_id"`
	Description       *string          `json:"description"`
	UOMID             *int64           `json:"uom_id" db:"uom_id"`
	Factor            numeric.Decimal  `json:"factor"`
	Qty               numeric.Decimal  `json:"qty"`
	BaseQty           numeric.Decimal  `json:"base_qty"`
	DamagedQty        numeric.Decimal  `json:"damaged_qty"`
	SystemQty         *numeric.Decimal `json:"system_qty"`
	CountedQty        *numeric.Decimal `json:"counted_qty"`
	UnitPrice         numeric.Decimal  `json:"unit_price"`
	DiscountPercent   numeric.Decimal  `json:"discount_percent"`
	Amount            numeric.Decimal  `json:"amount"`
	TaxCodeID         *int64           `json:"tax_code_id"`
	TaxRate           numeric.Decimal  `json:"tax_rate"`
	TaxBase           numeric.Decimal  `json:"tax_base"`
	TaxAmount         numeric.Decimal  `json:"tax_amount"`
	WithholdingCodeID *int64           `json:"withholding_code_id"`
	Withheld          numeric.Decimal  `json:"withheld"`
	CostValue         numeric.Decimal  `json:"cost_value"`
	Debit             numeric.Decimal  `json:"debit"`
	Credit            numeric.Decimal  `json:"credit"`
	SourceLineID      *int64           `json:"source_line_id"`
	TargetID          *int64           `json:"target_id"`
	CreatedAt         time.Time        `json:"created_at"`
	UpdatedAt         time.Time        `json:"updated_at"`
}

type Approval struct {
	ID            int64      `json:"id"`
	CompanyID     int64      `json:"company_id"`
	DocumentID    int64      `json:"document_id"`
	Revision      int        `json:"revision"`
	Round         int        `json:"round"`
	Level         int        `json:"level"`
	Role          string     `json:"role"`
	Status        string     `json:"status"`
	DecidedBy     *int64     `json:"decided_by"`
	DelegatedFrom *int64     `json:"delegated_from"`
	DecidedAt     *time.Time `json:"decided_at"`
	Note          *string    `json:"note"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

type Attachment struct {
	ID         int64     `json:"id"`
	CompanyID  int64     `json:"company_id"`
	DocumentID int64     `json:"document_id"`
	Name       string    `json:"name"`
	Path       string    `json:"-"`
	Size       int64     `json:"size"`
	CreatedBy  int64     `json:"created_by"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
