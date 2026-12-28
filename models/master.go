package models

import (
	"time"

	"go.laravel.com/numeric"
)

type UOM struct {
	ID          int64     `json:"id"`
	CompanyID   int64     `json:"company_id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	CoretaxCode *string   `json:"coretax_code"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ProductCategory struct {
	ID          int64     `json:"id"`
	CompanyID   int64     `json:"company_id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	IsActive    bool      `json:"is_active"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Product struct {
	ID                int64           `json:"id"`
	CompanyID         int64           `json:"company_id"`
	ProductCategoryID *int64          `json:"product_category_id"`
	UOMID             int64           `json:"uom_id" db:"uom_id"`
	SKU               string          `json:"sku"`
	Name              string          `json:"name"`
	Description       *string         `json:"description"`
	StandardCost      numeric.Decimal `json:"standard_cost"`
	SellingPrice      numeric.Decimal `json:"selling_price"`
	TrackBatch        bool            `json:"track_batch"`
	Barcode           *string         `json:"barcode"`
	Type              string          `json:"type"`
	SalesTaxCodeID    *int64          `json:"sales_tax_code_id"`
	PurchaseTaxCodeID *int64          `json:"purchase_tax_code_id"`
	IsActive          bool            `json:"is_active"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
}

type Warehouse struct {
	ID        int64     `json:"id"`
	CompanyID int64     `json:"company_id"`
	BranchID  *int64    `json:"branch_id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Address   *string   `json:"address"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Customer struct {
	ID            int64           `json:"id"`
	CompanyID     int64           `json:"company_id"`
	Code          string          `json:"code"`
	Name          string          `json:"name"`
	Email         *string         `json:"email"`
	Phone         *string         `json:"phone"`
	Address       *string         `json:"address"`
	TaxID         *string         `json:"tax_id"`
	NITKU         *string         `json:"nitku" db:"nitku"`
	ContactName   *string         `json:"contact_name"`
	PaymentTermID *int64          `json:"payment_term_id"`
	CreditLimit   numeric.Decimal `json:"credit_limit"`
	IsActive      bool            `json:"is_active"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

type Vendor struct {
	ID               int64     `json:"id"`
	CompanyID        int64     `json:"company_id"`
	Code             string    `json:"code"`
	Name             string    `json:"name"`
	Email            *string   `json:"email"`
	Phone            *string   `json:"phone"`
	Address          *string   `json:"address"`
	TaxID            *string   `json:"tax_id"`
	NITKU            *string   `json:"nitku" db:"nitku"`
	ContactName      *string   `json:"contact_name"`
	PaymentTermID    *int64    `json:"payment_term_id"`
	PaymentTermsDays int       `json:"payment_terms_days"`
	IsActive         bool      `json:"is_active"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}
