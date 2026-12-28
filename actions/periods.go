package actions

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/access"
	"app/models"
)

func PeriodEnd(start date.Date) date.Date {
	return date.Of(time.Date(start.Year, start.Month+1, 0, 0, 0, 0, 0, time.UTC))
}

// Blocker is work that has to be done before a period can be locked.
type Blocker struct {
	Label string `json:"label"`
	Count int64  `json:"count"`
}

// Checklist lists what is unfinished in a period. Only blockers with a count stop the lock.
func Checklist(ctx context.Context, start date.Date) ([]Blocker, error) {
	company := access.From(ctx).Company.ID
	end := PeriodEnd(start)

	pending, err := db.SelectOne[int64](ctx, `
		SELECT COUNT(*) FROM documents WHERE company_id = ? AND doc_date BETWEEN ? AND ? AND status IN ('submitted', 'held')
			AND kind NOT IN ('purchase_request', 'purchase_order', 'quotation', 'sales_order')
	`, company, start, end)
	if err != nil {
		return nil, err
	}
	earlier, err := db.SelectOne[int64](ctx, `
		SELECT COUNT(*) FROM fiscal_periods WHERE company_id = ? AND starts_on < ? AND status <> 'locked'
			AND EXISTS (SELECT 1 FROM journal_entries WHERE fiscal_period_id = fiscal_periods.id)
	`, company, start)
	if err != nil {
		return nil, err
	}
	statement, err := db.SelectOne[int64](ctx, `
		SELECT COUNT(*) FROM bank_statement_lines WHERE company_id = ? AND entry_date <= ? AND journal_line_id IS NULL
	`, company, end)
	if err != nil {
		return nil, err
	}
	checks, err := Reconcile(ctx)
	if err != nil {
		return nil, err
	}

	return []Blocker{
		{"Dokumen bulan ini yang masih menunggu persetujuan", pending},
		{"Bulan sebelumnya yang belum dikunci", earlier},
		{"Baris rekening koran yang belum dicocokkan", statement},
		{"Akun kontrol yang tidak cocok", int64(Differences(checks))},
	}, nil
}

// lockPeriod keeps documents from posting into the period while its status changes.
func lockPeriod(ctx context.Context, start date.Date) (models.FiscalPeriod, error) {
	company := access.From(ctx).Company.ID
	if _, err := db.Exec(ctx, `
		INSERT INTO fiscal_periods (company_id, starts_on, created_at, updated_at) VALUES (?, ?, NOW(), NOW())
		ON CONFLICT (company_id, starts_on) DO NOTHING
	`, company, start); err != nil {
		return models.FiscalPeriod{}, err
	}

	return db.SelectOne[models.FiscalPeriod](ctx, `SELECT * FROM fiscal_periods WHERE company_id = ? AND starts_on = ? FOR UPDATE`, company, start)
}

// SetPeriodStatus moves a period between open, closing, and locked.
func SetPeriodStatus(ctx context.Context, start date.Date, status, reason string) error {
	start = PeriodStart(start)

	return db.Transaction(ctx, func(ctx context.Context) error {
		period, err := lockPeriod(ctx, start)
		if err != nil || period.Status == status {
			return err
		}

		switch {
		case status == "closing" && period.Status == "open":
			if today := Today(ctx); PeriodEnd(start).After(today) {
				return problem("period", "Bulan ini belum selesai.")
			}
		case status == "locked" && period.Status == "closing":
			blockers, err := Checklist(ctx, start)
			if err != nil {
				return err
			}
			for _, blocker := range blockers {
				if blocker.Count > 0 {
					return problem("period", "Belum dapat dikunci. %s: %d.", blocker.Label, blocker.Count)
				}
			}
		case status == "open" || (status == "closing" && period.Status == "locked"):
			if strings.TrimSpace(reason) == "" {
				return problem("reason", "Alasan membuka periode wajib diisi.")
			}
			later, err := db.SelectOne[bool](ctx, `
				SELECT EXISTS (SELECT 1 FROM fiscal_periods WHERE company_id = ? AND starts_on > ? AND status = 'locked')
			`, period.CompanyID, start)
			if err != nil {
				return err
			}
			if later {
				return problem("period", "Buka dulu bulan setelahnya yang sudah dikunci.")
			}
		default:
			return problem("period", "Mulai penutupan bulan ini dulu sebelum menguncinya.")
		}

		if _, err := db.Exec(ctx, `UPDATE fiscal_periods SET status = ?, updated_at = NOW() WHERE id = ?`, status, period.ID); err != nil {
			return err
		}

		return Audit(ctx, Change{
			Action: status, Entity: "period", ID: period.ID, Reason: strings.TrimSpace(reason),
			Old: map[string]any{"status": period.Status}, New: map[string]any{"period": start.Format("2006-01"), "status": status},
		})
	})
}

func inClosing(period models.FiscalPeriod) error {
	if period.Status != "closing" {
		return problem("period", "Mulai penutupan bulan ini dulu.")
	}

	return nil
}

// AccrueUnbilled books revenue for goods that were delivered but not invoiced by the end of the month, and takes it
// back on the first of the next month. Running it again only books the difference.
func AccrueUnbilled(ctx context.Context, start date.Date) (numeric.Decimal, error) {
	start = PeriodStart(start)
	end := PeriodEnd(start)
	next := date.Of(time.Date(start.Year, start.Month+1, 1, 0, 0, 0, 0, time.UTC))

	var accrued numeric.Decimal
	err := db.Transaction(ctx, func(ctx context.Context) error {
		period, err := lockPeriod(ctx, start)
		if err != nil {
			return err
		}
		if err := inClosing(period); err != nil {
			return err
		}
		company := access.From(ctx).Company.ID

		needed, err := db.SelectOne[numeric.Decimal](ctx, `
			SELECT COALESCE(SUM(ROUND(ordered.amount * (delivered.base_qty - COALESCE(taken.qty, 0)) / NULLIF(ordered.base_qty, 0), 2)), 0)
			FROM document_lines AS delivered JOIN documents AS delivery ON delivery.id = delivered.document_id
			JOIN document_lines AS ordered ON ordered.id = delivered.source_line_id
			LEFT JOIN LATERAL (
				SELECT SUM(lines.base_qty) AS qty FROM document_lines AS lines JOIN documents ON documents.id = lines.document_id
				WHERE lines.source_line_id = delivered.id AND documents.doc_date <= ? AND documents.status NOT IN `+inactive+`
					AND (documents.kind = 'customer_invoice' OR (documents.kind = 'sales_return' AND lines.target_id IS NULL))
			) AS taken ON true
			WHERE delivery.company_id = ? AND delivery.kind = 'delivery_order' AND delivery.doc_date <= ? AND delivery.status NOT IN `+inactive,
			end, company, end)
		if err != nil {
			return err
		}

		account, err := Account(ctx, UnbilledRevenue, nil)
		if err != nil {
			return err
		}
		booked, err := db.SelectOne[struct {
			Amount  numeric.Decimal
			Entries int64
		}](ctx, `
			SELECT COALESCE(SUM(lines.debit - lines.credit), 0) AS amount,
				COUNT(DISTINCT entries.id) FILTER (WHERE entries.idempotency_key LIKE ?) AS entries
			FROM journal_lines AS lines JOIN journal_entries AS entries ON entries.id = lines.journal_entry_id
			WHERE lines.account_id = ? AND entries.entry_date <= ?
		`, fmt.Sprintf("accrual:%d:%s:%%", company, start), account, end)
		if err != nil {
			return err
		}

		accrued = needed
		difference := needed.Sub(booked.Amount)
		if difference.IsZero() {
			return nil
		}
		for i, step := range []struct {
			day    date.Date
			amount numeric.Decimal
			label  string
		}{{end, difference, "Pendapatan belum difakturkan "}, {next, difference.Neg(), "Pembalikan pendapatan belum difakturkan "}} {
			book := booking{ctx: ctx}
			book.add(UnbilledRevenue, nil, step.amount)
			book.add(Sales, nil, step.amount.Neg())
			if book.err != nil {
				return book.err
			}
			if err := PostJournal(ctx, Journal{
				Date: step.day, Description: step.label + start.Format("01/2006"), Postings: book.postings,
				Key: fmt.Sprintf("accrual:%d:%s:%d:%d", company, start, booked.Entries, i),
			}); err != nil {
				return err
			}
		}

		return Audit(ctx, Change{Action: "accrued", Entity: "period", ID: period.ID, New: map[string]any{"amount": needed}})
	})

	return accrued, err
}

// CloseYear moves the year's profit to retained earnings. Running it again only moves what was posted since.
func CloseYear(ctx context.Context, year int) error {
	december := date.Of(time.Date(year, 12, 1, 0, 0, 0, 0, time.UTC))
	end := PeriodEnd(december)

	return db.Transaction(ctx, func(ctx context.Context) error {
		period, err := lockPeriod(ctx, december)
		if err != nil {
			return err
		}
		if err := inClosing(period); err != nil {
			return err
		}
		company := access.From(ctx).Company.ID

		balances, err := db.Select[struct {
			AccountID int64
			BranchID  *int64
			Amount    numeric.Decimal
		}](ctx, `
			SELECT lines.account_id, entries.branch_id, SUM(lines.debit - lines.credit) AS amount
			FROM journal_lines AS lines JOIN journal_entries AS entries ON entries.id = lines.journal_entry_id
			JOIN chart_of_accounts AS accounts ON accounts.id = lines.account_id
			WHERE lines.company_id = ? AND accounts.account_type IN ('revenue', 'expense') AND entries.entry_date <= ?
			GROUP BY lines.account_id, entries.branch_id HAVING SUM(lines.debit - lines.credit) <> 0
			ORDER BY entries.branch_id NULLS FIRST, lines.account_id
		`, company, end)
		if err != nil {
			return err
		}
		if len(balances) == 0 {
			return problem("period", "Tidak ada laba atau rugi yang belum ditutup di tahun %d.", year)
		}
		retained, err := Account(ctx, RetainedEarnings, nil)
		if err != nil {
			return err
		}
		round, err := db.SelectOne[int64](ctx, `
			SELECT COUNT(*) FROM journal_entries WHERE company_id = ? AND is_closing AND entry_date = ?
		`, company, end)
		if err != nil {
			return err
		}

		// One entry per branch keeps every branch's own balance sheet in balance.
		for from := 0; from < len(balances); {
			branch := balances[from].BranchID
			var postings []Posting
			var profit numeric.Decimal
			to := from
			for ; to < len(balances) && sameID(balances[to].BranchID, branch); to++ {
				postings = append(postings, Posting{Account: balances[to].AccountID, Amount: balances[to].Amount.Neg()})
				profit = profit.Add(balances[to].Amount)
			}
			postings = append(postings, Posting{Account: retained, Amount: profit})
			if err := PostJournal(ctx, Journal{
				Branch: branch, Date: end, Description: fmt.Sprintf("Penutupan tahun buku %d", year), Closing: true, Postings: postings,
				Key: fmt.Sprintf("closing:%d:%d:%d:%d", company, year, round, from),
			}); err != nil {
				return err
			}
			from = to
		}

		return Audit(ctx, Change{Action: "year-closed", Entity: "period", ID: period.ID, New: map[string]any{"year": year}})
	})
}
