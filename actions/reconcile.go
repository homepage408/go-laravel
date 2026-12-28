package actions

import (
	"context"
	"encoding/json"

	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/access"
)

// Check compares a control account with the records it stands for.
type Check struct {
	Name       string          `json:"name"`
	Records    numeric.Decimal `json:"records"`
	Ledger     numeric.Decimal `json:"ledger"`
	Difference numeric.Decimal `json:"difference"`
}

const openDocuments = `
	SELECT COALESCE(SUM(CASE WHEN kind = ANY(?) THEN total - settled ELSE settled - total END), 0)
	FROM documents WHERE company_id = ? AND kind = ANY(?) AND status NOT IN ` + inactive

// Reconcile checks every control account of the active company against its subledger.
func Reconcile(ctx context.Context) ([]Check, error) {
	company := access.From(ctx).Company.ID

	checks := []struct {
		name    string
		purpose string
		credit  bool
		query   string
		args    []any
	}{
		{"Kartu stok terhadap saldo stok", "", false, `
			SELECT COALESCE(SUM(ABS(COALESCE(ledger.qty, 0) - balances.qty_on_hand) + ABS(COALESCE(ledger.value, 0) - balances.total_value)), 0)
			FROM stock_balances AS balances
			LEFT JOIN (
				SELECT product_id, warehouse_id, SUM(qty_in - qty_out) AS qty, SUM(value) AS value
				FROM stock_ledger_entries WHERE company_id = ? GROUP BY product_id, warehouse_id
			) AS ledger USING (product_id, warehouse_id)
			WHERE balances.company_id = ?
		`, []any{company, company}},
		{"Nilai stok terhadap akun Persediaan", Inventory, false,
			`SELECT COALESCE(SUM(total_value), 0) FROM stock_balances WHERE company_id = ?`, []any{company}},
		{"Barang di perjalanan terhadap akun transit", Transit, false, `
			SELECT COALESCE(SUM(CASE documents.kind WHEN 'stock_transfer' THEN cost_value ELSE -cost_value END), 0)
			FROM document_lines JOIN documents ON documents.id = document_lines.document_id
			WHERE documents.company_id = ? AND documents.kind IN ('stock_transfer', 'transfer_receipt') AND documents.status NOT IN ` + inactive,
			[]any{company}},
		{"Penerimaan belum ditagih terhadap akun GRNI", GRNI, true, `
			SELECT COALESCE(SUM(CASE documents.kind WHEN 'goods_receipt' THEN cost_value ELSE -cost_value END), 0)
			FROM document_lines JOIN documents ON documents.id = document_lines.document_id
			WHERE documents.company_id = ? AND documents.kind IN ('goods_receipt', 'vendor_bill', 'purchase_return')
				AND documents.status NOT IN ` + inactive, []any{company}},
		{"Tagihan terbuka terhadap akun Utang Usaha", Payable, true, openDocuments,
			[]any{[]string{"vendor_bill", "expense_bill"}, company, []string{"vendor_bill", "expense_bill", "purchase_return"}}},
		{"Faktur terbuka terhadap akun Piutang Usaha", Receivable, false, openDocuments,
			[]any{[]string{"customer_invoice"}, company, []string{"customer_invoice", "sales_return"}}},
		{"Uang muka vendor terhadap akunnya", VendorAdvances, false, advancesOf, []any{"vendor_advance", company, "vendor_payment"}},
		{"Uang muka pelanggan terhadap akunnya", CustomerAdvances, true, advancesOf, []any{"customer_advance", company, "customer_receipt"}},
		{"Total debit terhadap total kredit", "", false, `
			SELECT COALESCE(SUM(ABS(difference)), 0) FROM (
				SELECT SUM(debit - credit) AS difference FROM journal_lines WHERE company_id = ? GROUP BY journal_entry_id
			) AS entries
		`, []any{company}},
	}

	results := make([]Check, len(checks))
	for i, check := range checks {
		records, err := db.SelectOne[numeric.Decimal](ctx, check.query, check.args...)
		if err != nil {
			return nil, err
		}

		var ledger numeric.Decimal
		if check.purpose != "" {
			ledger, err = db.SelectOne[numeric.Decimal](ctx, `
				SELECT COALESCE(SUM(debit - credit), 0) FROM journal_lines
				WHERE company_id = ? AND account_id IN (
					SELECT account_id FROM account_mappings WHERE company_id = ? AND purpose = ?
				)
			`, company, company, check.purpose)
			if err != nil {
				return nil, err
			}
			if check.credit {
				ledger = ledger.Neg()
			}
		}

		results[i] = Check{Name: check.name, Records: records, Ledger: ledger, Difference: records.Sub(ledger)}
	}

	return results, nil
}

const advancesOf = `
	SELECT COALESCE(SUM(payments.total - payments.settled - payments.tax_amount + COALESCE((
		SELECT SUM(used.tax_amount) FROM documents AS used
		WHERE used.source_id = payments.id AND used.kind = ? AND used.status NOT IN ` + inactive + `
	), 0)), 0)
	FROM documents AS payments WHERE company_id = ? AND kind = ? AND status NOT IN ` + inactive

// Differences counts the checks that don't match.
func Differences(checks []Check) int {
	count := 0
	for _, check := range checks {
		if !check.Difference.IsZero() {
			count++
		}
	}

	return count
}

// RecordReconciliation keeps the result of a run, so a difference can be traced to the day it appeared.
func RecordReconciliation(ctx context.Context, checks []Check) error {
	results, err := json.Marshal(checks)
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `
		INSERT INTO reconciliation_runs (company_id, differences, results, created_at) VALUES (?, ?, ?::jsonb, NOW())
	`, access.From(ctx).Company.ID, Differences(checks), string(results))

	return err
}
