package models

import (
	"encoding/json"
	"time"

	"go.laravel.com/date"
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
	IsControl   bool      `json:"is_control"`
	IsCash      bool      `json:"is_cash"`
	CashFlow    string    `json:"cash_flow"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type FiscalPeriod struct {
	ID        int64     `json:"id"`
	CompanyID int64     `json:"company_id"`
	StartsOn  date.Date `json:"starts_on"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type JournalEntry struct {
	ID             int64     `json:"id"`
	CompanyID      int64     `json:"company_id"`
	BranchID       *int64    `json:"branch_id"`
	FiscalPeriodID int64     `json:"fiscal_period_id"`
	DocumentID     *int64    `json:"document_id"`
	Number         string    `json:"number"`
	EntryDate      date.Date `json:"entry_date"`
	Description    string    `json:"description"`
	IdempotencyKey string    `json:"idempotency_key"`
	ReversalOf     *int64    `json:"reversal_of"`
	IsClosing      bool      `json:"is_closing"`
	CreatedBy      *int64    `json:"created_by"`
	CreatedAt      time.Time `json:"created_at"`
}

type JournalLine struct {
	ID             int64           `json:"id"`
	CompanyID      int64           `json:"company_id"`
	JournalEntryID int64           `json:"journal_entry_id"`
	Position       int             `json:"position"`
	AccountID      int64           `json:"account_id"`
	CustomerID     *int64          `json:"customer_id"`
	VendorID       *int64          `json:"vendor_id"`
	Debit          numeric.Decimal `json:"debit"`
	Credit         numeric.Decimal `json:"credit"`
	Memo           *string         `json:"memo"`
}

type BankAccount struct {
	ID            int64     `json:"id"`
	CompanyID     int64     `json:"company_id"`
	AccountID     int64     `json:"account_id"`
	Code          string    `json:"code"`
	Name          string    `json:"name"`
	AccountNumber *string   `json:"account_number"`
	IsActive      bool      `json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type BankStatementLine struct {
	ID            int64           `json:"id"`
	CompanyID     int64           `json:"company_id"`
	BankAccountID int64           `json:"bank_account_id"`
	EntryDate     date.Date       `json:"entry_date"`
	Description   string          `json:"description"`
	Amount        numeric.Decimal `json:"amount"`
	Fingerprint   string          `json:"-"`
	JournalLineID *int64          `json:"journal_line_id"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

type VendorBankAccount struct {
	ID            int64     `json:"id"`
	CompanyID     int64     `json:"company_id"`
	VendorID      int64     `json:"vendor_id"`
	BankName      string    `json:"bank_name"`
	AccountNumber string    `json:"account_number"`
	AccountName   string    `json:"account_name"`
	Status        string    `json:"status"`
	RequestedBy   int64     `json:"requested_by"`
	DecidedBy     *int64    `json:"decided_by"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type Import struct {
	ID          int64           `json:"id"`
	CompanyID   int64           `json:"company_id"`
	Kind        string          `json:"kind"`
	Rows        json.RawMessage `json:"rows"`
	CreatedBy   int64           `json:"created_by"`
	CompletedAt *time.Time      `json:"completed_at"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

type Export struct {
	ID        int64           `json:"id"`
	CompanyID int64           `json:"company_id"`
	UserID    int64           `json:"user_id"`
	Report    string          `json:"report"`
	Format    string          `json:"format"`
	Filters   json.RawMessage `json:"filters"`
	Status    string          `json:"status"`
	Path      *string         `json:"-"`
	ExpiresAt time.Time       `json:"expires_at"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}
