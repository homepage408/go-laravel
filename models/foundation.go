package models

import (
	"encoding/json"
	"time"

	"go.laravel.com/numeric"
)

type Company struct {
	ID                    int64           `json:"id"`
	Code                  string          `json:"code"`
	Name                  string          `json:"name"`
	TaxID                 *string         `json:"tax_id"`
	Currency              string          `json:"currency"`
	Address               *string         `json:"address"`
	NITKU                 *string         `json:"nitku" db:"nitku"`
	IsTaxable             bool            `json:"is_taxable"`
	OverReceiptPercent    numeric.Decimal `json:"over_receipt_percent"`
	MaxDiscountPercent    numeric.Decimal `json:"max_discount_percent"`
	PriceTolerancePercent numeric.Decimal `json:"price_tolerance_percent"`
	PriceToleranceAmount  numeric.Decimal `json:"price_tolerance_amount"`
	RequireTwoFactor      bool            `json:"require_two_factor"`
	IsActive              bool            `json:"is_active"`
	CreatedAt             time.Time       `json:"created_at"`
	UpdatedAt             time.Time       `json:"updated_at"`
}

type Branch struct {
	ID        int64     `json:"id"`
	CompanyID int64     `json:"company_id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Address   *string   `json:"address"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Role struct {
	ID          int64     `json:"id"`
	Slug        string    `json:"slug"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Permission struct {
	ID          int64     `json:"id"`
	Slug        string    `json:"slug"`
	Module      string    `json:"module"`
	Description *string   `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type AuditLog struct {
	ID         int64            `json:"id"`
	CompanyID  *int64           `json:"company_id"`
	UserID     *int64           `json:"user_id"`
	UserName   *string          `json:"user_name"`
	Reason     *string          `json:"reason"`
	Action     string           `json:"action"`
	EntityType string           `json:"entity_type"`
	EntityID   int64            `json:"entity_id"`
	OldValues  *json.RawMessage `json:"old_values"`
	NewValues  *json.RawMessage `json:"new_values"`
	IPAddress  *string          `json:"ip_address"`
	CreatedAt  time.Time        `json:"created_at"`
}
