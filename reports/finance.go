package reports

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/actions"
	"app/table"
)

func trialBalance(ctx context.Context, params Params) (Result, error) {
	rows, err := table.Query(ctx, `
		SELECT accounts.id, accounts.code, accounts.name,
			COALESCE(SUM(lines.debit - lines.credit) FILTER (WHERE entries.entry_date < ?), 0) AS opening,
			COALESCE(SUM(lines.debit) FILTER (WHERE entries.entry_date >= ?), 0) AS debit,
			COALESCE(SUM(lines.credit) FILTER (WHERE entries.entry_date >= ?), 0) AS credit,
			COALESCE(SUM(lines.debit - lines.credit), 0) AS closing
		FROM chart_of_accounts AS accounts JOIN journal_lines AS lines ON lines.account_id = accounts.id
		JOIN journal_entries AS entries ON entries.id = lines.journal_entry_id
		WHERE accounts.company_id = ? AND entries.entry_date <= ? AND (?::bigint IS NULL OR entries.branch_id = ?)
		GROUP BY accounts.id ORDER BY accounts.code
	`, params.From, params.From, params.From, company(ctx), params.To, branch(ctx), branch(ctx))
	if err != nil {
		return Result{}, err
	}
	for _, row := range rows {
		row["href"] = ledgerLink(row["id"], params)
	}

	result := Result{
		Table: table.Table{Rows: rows, Columns: []table.Column{
			col("code", "Kode", table.Code), col("name", "Akun", table.Text), extra("opening", "Saldo awal", table.Money),
			extra("debit", "Debit", table.Money), extra("credit", "Kredit", table.Money), col("closing", "Saldo akhir", table.Money),
		}},
		Notes: []string{"Saldo positif berarti debit, negatif berarti kredit. Jumlah saldo akhir harus nol."},
	}
	result.Sum("Total", "opening", "debit", "credit", "closing")

	return result, nil
}

func ledgerLink(account any, params Params) string {
	return "/reports/general-ledger?account_id=" + text(account) + "&from=" + params.From.String() + "&to=" + params.To.String()
}

func generalLedger(ctx context.Context, params Params) (Result, error) {
	rows, err := table.Query(ctx, `
		SELECT id, entry_date, number, description, document_id, kind, party, debit, credit, SUM(debit - credit) OVER (ORDER BY entry_date, id) AS balance
		FROM (
			SELECT 0 AS id, ?::date AS entry_date, 'Saldo awal' AS number, NULL AS description, NULL::bigint AS document_id, NULL AS kind, NULL AS party,
				COALESCE(SUM(lines.debit - lines.credit), 0) AS debit, 0 AS credit
			FROM journal_lines AS lines JOIN journal_entries AS entries ON entries.id = lines.journal_entry_id
			WHERE lines.company_id = ? AND lines.account_id = ? AND entries.entry_date < ? AND (?::bigint IS NULL OR entries.branch_id = ?)
			UNION ALL
			SELECT lines.id, entries.entry_date, entries.number, COALESCE(lines.memo, entries.description), documents.id, documents.kind,
				COALESCE(customers.name, vendors.name), lines.debit, lines.credit
			FROM journal_lines AS lines JOIN journal_entries AS entries ON entries.id = lines.journal_entry_id
			LEFT JOIN documents ON documents.id = entries.document_id
			LEFT JOIN customers ON customers.id = lines.customer_id LEFT JOIN vendors ON vendors.id = lines.vendor_id
			WHERE lines.company_id = ? AND lines.account_id = ? AND entries.entry_date BETWEEN ? AND ? AND (?::bigint IS NULL OR entries.branch_id = ?)
		) AS movements ORDER BY entry_date, id
	`, params.From, company(ctx), params.AccountID, params.From, branch(ctx), branch(ctx),
		company(ctx), params.AccountID, params.From, params.To, branch(ctx), branch(ctx))
	if err != nil {
		return Result{}, err
	}
	rows[0]["debit"], rows[0]["credit"], rows[0]["strong"] = nil, nil, true
	linkDocuments(ctx, rows)

	result := Result{Table: strip([]table.Column{
		col("entry_date", "Tanggal", table.Date), col("number", "Jurnal", table.Code), extra("description", "Keterangan", table.Text), extra("party", "Pihak", table.Text),
		col("debit", "Debit", table.Money), col("credit", "Kredit", table.Money), extra("balance", "Saldo", table.Money),
	}, rows)}
	result.Sum("Mutasi", "debit", "credit")

	return result, nil
}

type accountTotal struct {
	row  table.Row
	kind string
	sum  numeric.Decimal
}

// totals sums accounts of some types. Positive amounts are debits.
func totals(ctx context.Context, from, to *date.Date, closing bool, kinds ...string) ([]accountTotal, error) {
	rows, err := table.Query(ctx, `
		SELECT accounts.id, accounts.code || ' - ' || accounts.name AS name, accounts.account_type, SUM(lines.debit - lines.credit) AS total
		FROM chart_of_accounts AS accounts JOIN journal_lines AS lines ON lines.account_id = accounts.id
		JOIN journal_entries AS entries ON entries.id = lines.journal_entry_id
		WHERE accounts.company_id = ? AND accounts.account_type = ANY(?) AND entries.entry_date <= ? AND (?::date IS NULL OR entries.entry_date >= ?)
			AND (? OR NOT entries.is_closing) AND (?::bigint IS NULL OR entries.branch_id = ?)
		GROUP BY accounts.id HAVING SUM(lines.debit - lines.credit) <> 0 ORDER BY accounts.code
	`, company(ctx), kinds, to, from, from, closing, branch(ctx), branch(ctx))
	if err != nil {
		return nil, err
	}

	found := make([]accountTotal, len(rows))
	for i, row := range rows {
		found[i] = accountTotal{row: row, kind: row.Text("account_type"), sum: row.Decimal("total")}
	}

	return found, nil
}

// statement collects sections of accounts with a total each.
type statement struct {
	rows   []table.Row
	params Params
}

// section adds the accounts of a type. Sign is 1 for accounts that grow with debits, and -1 for the others.
func (s *statement) section(label, kind string, sign int64, accounts []accountTotal, more ...table.Row) numeric.Decimal {
	s.rows = append(s.rows, table.Row{"name": label, "strong": true})
	var total numeric.Decimal
	for _, account := range accounts {
		if account.kind != kind {
			continue
		}
		value := account.sum.Mul(amount(sign))
		total = total.Add(value)
		s.rows = append(s.rows, table.Row{"name": account.row["name"], "amount": value, "level": 1, "href": ledgerLink(account.row["id"], s.params)})
	}
	for _, row := range more {
		total = total.Add(row.Decimal("amount"))
		s.rows = append(s.rows, row)
	}
	s.total("Jumlah "+label, total)

	return total
}

func (s *statement) total(label string, total numeric.Decimal) {
	s.rows = append(s.rows, table.Row{"name": label, "amount": total, "strong": true})
}

func (s *statement) result(notes ...string) Result {
	for i, row := range s.rows {
		row["id"] = i + 1
	}

	return Result{Table: table.Table{Rows: s.rows, Columns: []table.Column{col("name", "Akun", table.Text), col("amount", "Rupiah", table.Money)}}, Notes: notes}
}

func balanceSheet(ctx context.Context, params Params) (Result, error) {
	accounts, err := totals(ctx, nil, params.To, true, "asset", "liability", "equity", "revenue", "expense")
	if err != nil {
		return Result{}, err
	}
	var earnings numeric.Decimal
	for _, account := range accounts {
		if account.kind == "revenue" || account.kind == "expense" {
			earnings = earnings.Sub(account.sum)
		}
	}

	params.From = &date.Date{Year: params.To.Year, Month: time.January, Day: 1}
	s := statement{params: params}
	assets := s.section("Aset", "asset", 1, accounts)
	liabilities := s.section("Kewajiban", "liability", -1, accounts)
	equity := s.section("Ekuitas", "equity", -1, accounts, table.Row{"name": "Laba yang belum ditutup", "amount": earnings, "level": 1})
	s.total("Jumlah Kewajiban dan Ekuitas", liabilities.Add(equity))

	note := "Aset sama dengan kewajiban ditambah ekuitas."
	if !assets.Equal(liabilities.Add(equity)) {
		note = "Neraca tidak seimbang. Buka laporan Rekonsiliasi untuk mencari penyebabnya."
	}

	return s.result(note), nil
}

// Earnings is the profit between two days, before any closing entry.
func Earnings(ctx context.Context, from, to date.Date) (numeric.Decimal, error) {
	accounts, err := totals(ctx, &from, &to, false, "revenue", "expense")
	var earnings numeric.Decimal
	for _, account := range accounts {
		earnings = earnings.Sub(account.sum)
	}

	return earnings, err
}

func profitLoss(ctx context.Context, params Params) (Result, error) {
	accounts, err := totals(ctx, params.From, params.To, false, "revenue", "expense")
	if err != nil {
		return Result{}, err
	}

	s := statement{params: params}
	revenue := s.section("Pendapatan", "revenue", -1, accounts)
	expense := s.section("Beban", "expense", 1, accounts)
	profit := revenue.Sub(expense)
	s.total(map[bool]string{true: "Laba", false: "Rugi"}[profit.Sign() >= 0], profit)

	return s.result("Jurnal penutup akhir tahun tidak ikut dihitung."), nil
}

func cashFlow(ctx context.Context, params Params) (Result, error) {
	// Every entry balances, so the other side of an entry with cash explains where the cash came from.
	rows, err := table.Query(ctx, `
		SELECT accounts.id, accounts.cash_flow, accounts.code || ' - ' || accounts.name AS name, SUM(lines.credit - lines.debit) AS total
		FROM journal_lines AS lines JOIN chart_of_accounts AS accounts ON accounts.id = lines.account_id
		JOIN journal_entries AS entries ON entries.id = lines.journal_entry_id
		WHERE lines.company_id = ? AND NOT accounts.is_cash AND entries.entry_date BETWEEN ? AND ? AND (?::bigint IS NULL OR entries.branch_id = ?)
			AND EXISTS (
				SELECT 1 FROM journal_lines AS cash JOIN chart_of_accounts AS cash_accounts ON cash_accounts.id = cash.account_id
				WHERE cash.journal_entry_id = entries.id AND cash_accounts.is_cash
			)
		GROUP BY accounts.id HAVING SUM(lines.credit - lines.debit) <> 0 ORDER BY accounts.code
	`, company(ctx), params.From, params.To, branch(ctx), branch(ctx))
	if err != nil {
		return Result{}, err
	}
	accounts := make([]accountTotal, len(rows))
	for i, row := range rows {
		accounts[i] = accountTotal{row: row, kind: row.Text("cash_flow"), sum: row.Decimal("total")}
	}

	opening, err := cashOn(ctx, dayBefore(*params.From))
	if err != nil {
		return Result{}, err
	}
	closing, err := cashOn(ctx, *params.To)
	if err != nil {
		return Result{}, err
	}

	s := statement{params: params}
	change := s.section("Kegiatan operasi", "operating", 1, accounts).
		Add(s.section("Kegiatan investasi", "investing", 1, accounts)).
		Add(s.section("Kegiatan pendanaan", "financing", 1, accounts))
	s.total("Perubahan kas", change)
	s.total("Kas awal", opening)
	s.total("Kas akhir", closing)

	return s.result("Kas awal ditambah perubahan sama dengan kas akhir. Bagian setiap akun diatur di Bagan Akun."), nil
}

func cashOn(ctx context.Context, day date.Date) (numeric.Decimal, error) {
	rows, err := table.Query(ctx, `
		SELECT COALESCE(SUM(lines.debit - lines.credit), 0) AS total FROM journal_lines AS lines
		JOIN chart_of_accounts AS accounts ON accounts.id = lines.account_id JOIN journal_entries AS entries ON entries.id = lines.journal_entry_id
		WHERE lines.company_id = ? AND accounts.is_cash AND entries.entry_date <= ? AND (?::bigint IS NULL OR entries.branch_id = ?)
	`, company(ctx), day, branch(ctx), branch(ctx))
	if err != nil {
		return numeric.Decimal{}, err
	}

	return rows[0].Decimal("total"), nil
}

func vat(ctx context.Context, params Params) (Result, error) {
	return taxed(ctx, params, "PPN keluaran", actions.VATOut, "PPN masukan", actions.VATIn, "tax_invoice_no", "Faktur pajak",
		"PPN kurang bayar", "PPN lebih bayar")
}

func withholding(ctx context.Context, params Params) (Result, error) {
	return taxed(ctx, params, "PPh yang kita potong", actions.WithholdingOwed, "PPh yang dipotong pelanggan", actions.WithholdingPaid, "withholding_no", "Bukti potong", "", "")
}

// taxed lists the ledger lines of two tax accounts, so the report always matches the ledger.
func taxed(ctx context.Context, params Params, owedLabel, owed, paidLabel, paid, numberColumn, numberLabel, due, refund string) (Result, error) {
	result := Result{Table: table.Table{Columns: []table.Column{
		col("entry_date", "Tanggal", table.Date), col("number", "Dokumen", table.Code), extra("party", "Pihak", table.Text), extra("tax_id", "NPWP", table.Code),
		extra("tax_number", numberLabel, table.Code), col("amount", "Pajak", table.Money),
	}}}

	sums := map[string]numeric.Decimal{}
	for _, side := range []struct {
		label, purpose string
		sign           int64
	}{{owedLabel, owed, -1}, {paidLabel, paid, 1}} {
		rows, err := table.Query(ctx, `
			SELECT lines.id, entries.entry_date, COALESCE(documents.number, entries.number) AS number, documents.kind, documents.id AS document_id,
				COALESCE(customers.name, vendors.name) AS party, COALESCE(customers.tax_id, vendors.tax_id) AS tax_id,
				documents.`+numberColumn+` AS tax_number, (lines.debit - lines.credit) * ? AS amount
			FROM journal_lines AS lines JOIN journal_entries AS entries ON entries.id = lines.journal_entry_id
			LEFT JOIN documents ON documents.id = entries.document_id
			LEFT JOIN customers ON customers.id = documents.customer_id LEFT JOIN vendors ON vendors.id = documents.vendor_id
			WHERE lines.company_id = ? AND lines.account_id IN (SELECT account_id FROM account_mappings WHERE company_id = ? AND purpose = ?)
				AND entries.entry_date BETWEEN ? AND ? AND (?::bigint IS NULL OR entries.branch_id = ?)
			ORDER BY entries.entry_date, lines.id
		`, side.sign, company(ctx), company(ctx), side.purpose, params.From, params.To, branch(ctx), branch(ctx))
		if err != nil {
			return Result{}, err
		}
		linkDocuments(ctx, rows)

		result.Rows = append(result.Rows, table.Row{"id": -len(result.Rows) - 1, "entry_date": nil, "number": side.label, "strong": true})
		for _, row := range rows {
			sums[side.purpose] = sums[side.purpose].Add(row.Decimal("amount"))
		}
		result.Rows = append(result.Rows, strip(result.Columns, rows).Rows...)
		result.Rows = append(result.Rows, table.Row{"id": -len(result.Rows) - 1, "number": "Jumlah", "amount": sums[side.purpose], "strong": true})
	}

	if due != "" {
		balance := sums[owed].Sub(sums[paid])
		label := due
		if balance.Sign() < 0 {
			label = refund
		}
		result.Rows = append(result.Rows, table.Row{"id": -len(result.Rows) - 1, "number": label, "amount": balance.Abs(), "strong": true})
	}

	return result, nil
}
