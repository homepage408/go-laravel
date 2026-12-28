package actions

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/access"
	"app/models"
)

// Purposes that automatic journals look up in account_mappings.
const (
	Inventory        = "inventory"
	Transit          = "transit"
	GRNI             = "grni"
	Receivable       = "receivable"
	UnbilledRevenue  = "unbilled_receivable"
	Payable          = "payable"
	VATIn            = "vat_in"
	VATOut           = "vat_out"
	WithholdingOwed  = "withholding_payable"
	WithholdingPaid  = "withholding_prepaid"
	VendorAdvances   = "vendor_advance"
	CustomerAdvances = "customer_advance"
	Sales            = "sales"
	SalesReturns     = "sales_return"
	CostOfSales      = "cost_of_sales"
	PriceVariance    = "price_variance"
	StockVariance    = "stock_variance"
	OpeningBalance   = "opening_balance"
	RetainedEarnings = "retained_earnings"
)

// Purposes labels every account mapping.
var Purposes = []struct{ Slug, Name string }{
	{Inventory, "Persediaan"},
	{Transit, "Persediaan dalam perjalanan"},
	{GRNI, "Barang diterima belum ditagih"},
	{Receivable, "Piutang usaha"},
	{UnbilledRevenue, "Piutang belum ditagih"},
	{Payable, "Utang usaha"},
	{VATIn, "PPN masukan"},
	{VATOut, "PPN keluaran"},
	{WithholdingOwed, "Utang PPh"},
	{WithholdingPaid, "PPh dibayar di muka"},
	{VendorAdvances, "Uang muka pembelian"},
	{CustomerAdvances, "Uang muka pelanggan"},
	{Sales, "Penjualan"},
	{SalesReturns, "Retur penjualan"},
	{CostOfSales, "Harga pokok penjualan"},
	{PriceVariance, "Selisih harga pembelian"},
	{StockVariance, "Selisih persediaan"},
	{OpeningBalance, "Saldo awal"},
	{RetainedEarnings, "Laba ditahan"},
}

// Posting is one side of a journal: positive amounts are debits, negative amounts are credits.
type Posting struct {
	Account  int64
	Customer *int64
	Vendor   *int64
	Amount   numeric.Decimal
	Memo     string
}

type Journal struct {
	Document    *models.Document
	Branch      *int64
	Date        date.Date
	Description string
	Key         string
	ReversalOf  *int64
	Closing     bool
	Postings    []Posting
}

func PeriodStart(day date.Date) date.Date {
	return date.Of(time.Date(day.Year, day.Month, 1, 0, 0, 0, 0, time.UTC))
}

// openPeriod returns the period of the day, and keeps it from closing until the transaction ends.
func openPeriod(ctx context.Context, day date.Date) (models.FiscalPeriod, error) {
	active := access.From(ctx)
	start := PeriodStart(day)

	if _, err := db.Exec(ctx, `
		INSERT INTO fiscal_periods (company_id, starts_on, created_at, updated_at) VALUES (?, ?, NOW(), NOW())
		ON CONFLICT (company_id, starts_on) DO NOTHING
	`, active.Company.ID, start); err != nil {
		return models.FiscalPeriod{}, err
	}

	period, err := db.SelectOne[models.FiscalPeriod](ctx, `
		SELECT * FROM fiscal_periods WHERE company_id = ? AND starts_on = ? FOR SHARE
	`, active.Company.ID, start)
	if err != nil {
		return period, err
	}

	if period.Status == "locked" {
		return period, problem("doc_date", "Periode %s sudah dikunci. Pakai tanggal di periode yang masih terbuka.", start.Format("01/2006"))
	}
	if period.Status == "closing" && !active.Can(access.PeriodManage) {
		return period, problem("doc_date", "Periode %s sedang ditutup. Hanya akuntan yang dapat memposting di periode ini.", start.Format("01/2006"))
	}

	return period, nil
}

func nextNumber(ctx context.Context, kind, prefix string, day date.Date) (string, error) {
	period := day.Format("200601")

	number, err := db.SelectOne[int](ctx, `
		INSERT INTO document_sequences (company_id, kind, period, last_number) VALUES (?, ?, ?, 1)
		ON CONFLICT (company_id, kind, period) DO UPDATE SET last_number = document_sequences.last_number + 1
		RETURNING last_number
	`, access.From(ctx).Company.ID, kind, period)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%s/%s/%04d", prefix, period, number), nil
}

// Account finds the account for a purpose, preferring the one of the product category.
func Account(ctx context.Context, purpose string, categoryID *int64) (int64, error) {
	id, err := db.SelectOne[int64](ctx, `
		SELECT account_id FROM account_mappings
		WHERE company_id = ? AND purpose = ? AND (product_category_id IS NULL OR product_category_id = ?)
		ORDER BY product_category_id NULLS LAST LIMIT 1
	`, access.From(ctx).Company.ID, purpose, categoryID)
	if errors.Is(err, sql.ErrNoRows) {
		name := purpose
		if index := slices.IndexFunc(Purposes, func(p struct{ Slug, Name string }) bool { return p.Slug == purpose }); index >= 0 {
			name = Purposes[index].Name
		}

		return 0, problem("document", "Akun untuk \"%s\" belum diatur. Lengkapi di menu Pemetaan Akun.", name)
	}

	return id, err
}

// PostJournal writes a balanced entry. Repeating a key does nothing.
func PostJournal(ctx context.Context, journal Journal) error {
	lines := combine(journal.Postings)
	if len(lines) == 0 {
		return nil
	}

	var sum numeric.Decimal
	for _, line := range lines {
		sum = sum.Add(line.Amount)
	}
	if !sum.IsZero() {
		return fmt.Errorf("journal %s is off by %s", journal.Key, sum)
	}

	active := access.From(ctx)

	return db.Transaction(ctx, func(ctx context.Context) error {
		period, err := openPeriod(ctx, journal.Date)
		if err != nil {
			return err
		}

		posted, err := model.Query[models.JournalEntry]().WhereEq("idempotency_key", journal.Key).Exists(ctx)
		if err != nil || posted {
			return err
		}

		number, err := nextNumber(ctx, "journal_entry", "JU", journal.Date)
		if err != nil {
			return err
		}

		entry := models.JournalEntry{
			CompanyID:      active.Company.ID,
			BranchID:       journal.Branch,
			FiscalPeriodID: period.ID,
			Number:         number,
			EntryDate:      journal.Date,
			Description:    journal.Description,
			IdempotencyKey: journal.Key,
			ReversalOf:     journal.ReversalOf,
			IsClosing:      journal.Closing,
			CreatedBy:      &active.User.ID,
			CreatedAt:      date.Now(ctx).UTC(),
		}
		if journal.Document != nil {
			entry.DocumentID = &journal.Document.ID
			entry.BranchID = journal.Document.BranchID
		}
		if err := model.Create(ctx, &entry); err != nil {
			return err
		}

		rows := make([]models.JournalLine, len(lines))
		for i, line := range lines {
			rows[i] = models.JournalLine{
				CompanyID:      active.Company.ID,
				JournalEntryID: entry.ID,
				Position:       i + 1,
				AccountID:      line.Account,
				CustomerID:     line.Customer,
				VendorID:       line.Vendor,
			}
			if line.Memo != "" {
				rows[i].Memo = &line.Memo
			}
			if line.Amount.Sign() > 0 {
				rows[i].Debit = line.Amount
			} else {
				rows[i].Credit = line.Amount.Neg()
			}
		}

		return model.CreateMany(ctx, rows)
	})
}

// combine adds up postings to the same account, party, and side, with debits first.
func combine(postings []Posting) []Posting {
	type key struct {
		account, customer, vendor int64
		sign                      int
		memo                      string
	}
	value := func(id *int64) int64 {
		if id == nil {
			return 0
		}

		return *id
	}

	var lines []Posting
	index := map[key]int{}
	for _, posting := range postings {
		if posting.Amount.IsZero() {
			continue
		}

		k := key{posting.Account, value(posting.Customer), value(posting.Vendor), posting.Amount.Sign(), posting.Memo}
		if i, ok := index[k]; ok {
			lines[i].Amount = lines[i].Amount.Add(posting.Amount)
			continue
		}
		index[k] = len(lines)
		lines = append(lines, posting)
	}
	slices.SortStableFunc(lines, func(a, b Posting) int { return b.Amount.Sign() - a.Amount.Sign() })

	return lines
}

// booking collects postings by purpose, and remembers the first lookup that failed.
type booking struct {
	ctx      context.Context
	customer *int64
	vendor   *int64
	postings []Posting
	err      error
}

func (b *booking) add(purpose string, category *int64, amount numeric.Decimal) {
	if b.err != nil || amount.IsZero() {
		return
	}

	account, err := Account(b.ctx, purpose, category)
	if err != nil {
		b.err = err

		return
	}
	b.addAccount(account, amount, "")
}

func (b *booking) addAccount(account int64, amount numeric.Decimal, memo string) {
	b.postings = append(b.postings, Posting{Account: account, Customer: b.customer, Vendor: b.vendor, Amount: amount, Memo: memo})
}

func (b *booking) post(doc *models.Document, description string) error {
	if b.err != nil {
		return b.err
	}

	return PostJournal(b.ctx, Journal{
		Document:    doc,
		Date:        doc.DocDate,
		Description: description,
		Key:         fmt.Sprintf("%s:%d:post", doc.Kind, doc.ID),
		Postings:    b.postings,
	})
}
