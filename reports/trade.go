package reports

import (
	"context"

	"app/access"
	"app/table"
)

// counted leaves out documents that never took effect, or were reversed.
const counted = `('draft', 'submitted', 'held', 'rejected', 'cancelled', 'reversed')`

func purchases(ctx context.Context, params Params) (Result, error) {
	return trade(ctx, params, "vendor", `documents.kind IN ('vendor_bill', 'expense_bill', 'purchase_return')`, "purchase_return")
}

func sales(ctx context.Context, params Params) (Result, error) {
	return trade(ctx, params, "customer", `documents.kind IN ('customer_invoice', 'sales_return')`, "sales_return")
}

func trade(ctx context.Context, params Params, party, kinds, returns string) (Result, error) {
	name, label, joins := "party.name", map[string]string{"vendor": "Vendor", "customer": "Pelanggan"}[party], ""
	switch params.Group {
	case "product":
		label = "Produk"
		name = "COALESCE(products.sku || ' - ' || products.name, 'Lainnya')"
		joins = `LEFT JOIN products ON products.id = lines.product_id`
	case "month":
		label = "Bulan"
		name = "to_char(documents.doc_date, 'YYYY-MM')"
	}

	// A return only counts for the part that was credited. Lines that settle a bill aren't sales or purchases.
	rows, err := table.Query(ctx, `
		SELECT ROW_NUMBER() OVER (ORDER BY SUM(sign * lines.amount) DESC) AS id, `+name+` AS name, COUNT(DISTINCT documents.id) AS documents,
			SUM(sign * lines.base_qty) FILTER (WHERE lines.amount <> 0) AS qty, SUM(sign * lines.amount) AS amount, SUM(sign * lines.tax_amount) AS tax
		FROM documents JOIN document_lines AS lines ON lines.document_id = documents.id
		CROSS JOIN LATERAL (SELECT CASE WHEN documents.kind = ? THEN -1 ELSE 1 END AS sign) AS direction
		JOIN `+party+`s AS party ON party.id = documents.`+party+`_id `+joins+`
		WHERE documents.company_id = ? AND `+kinds+` AND documents.status NOT IN `+counted+`
			AND (lines.product_id IS NOT NULL OR lines.account_id IS NOT NULL)
			AND documents.doc_date BETWEEN ? AND ? AND (?::bigint IS NULL OR documents.branch_id = ?)
		GROUP BY 2 HAVING SUM(sign * lines.amount) <> 0 OR SUM(sign * lines.tax_amount) <> 0
		ORDER BY amount DESC
	`, returns, company(ctx), params.From, params.To, branch(ctx), branch(ctx))
	if err != nil {
		return Result{}, err
	}

	columns := []table.Column{col("name", label, table.Text), extra("documents", "Dokumen", table.Qty)}
	if params.Group == "product" {
		columns = append(columns, col("qty", "Jumlah", table.Qty))
	}
	result := Result{Table: strip(append(columns, col("amount", "Nilai", table.Money), extra("tax", "PPN", table.Money)), rows)}
	result.Sum("Total", "amount", "tax")

	return result, nil
}

func receivables(ctx context.Context, params Params) (Result, error) {
	return aging(ctx, params, "customer", "Pelanggan", "'customer_invoice'", "'sales_return'", "Piutang Usaha")
}

func payables(ctx context.Context, params Params) (Result, error) {
	return aging(ctx, params, "vendor", "Vendor", "'vendor_bill', 'expense_bill'", "'purchase_return'", "Utang Usaha")
}

// aging works out what was open on the day from the documents dated until then, not from today's balances.
func aging(ctx context.Context, params Params, party, label, bills, notes, account string) (Result, error) {
	rows, err := table.Query(ctx, `
		WITH posted AS (
			SELECT * FROM documents
			WHERE company_id = ? AND doc_date <= ? AND status NOT IN ('draft', 'submitted', 'held', 'rejected', 'cancelled')
				AND (?::bigint IS NULL OR branch_id = ?)
				AND NOT EXISTS (
					SELECT 1 FROM journal_entries WHERE document_id = documents.id AND reversal_of IS NOT NULL AND entry_date <= ?
				)
		), settled AS (
			SELECT settlement.id, SUM(settlement.amount) AS amount FROM (
				SELECT lines.target_id AS id, lines.amount FROM document_lines AS lines JOIN posted ON posted.id = lines.document_id
				WHERE lines.target_id IS NOT NULL AND lines.source_line_id IS NULL
				UNION ALL
				SELECT posted.id, lines.amount FROM document_lines AS lines JOIN posted ON posted.id = lines.document_id
				WHERE lines.target_id IS NOT NULL AND lines.source_line_id IS NULL AND posted.kind IN (`+notes+`)
			) AS settlement GROUP BY settlement.id
		), balances AS (
			SELECT documents.id, documents.kind, documents.number, documents.reference, documents.doc_date, documents.due_date, documents.`+party+`_id AS party_id,
				(CASE WHEN documents.kind IN (`+notes+`) THEN -1 ELSE 1 END) * (COALESCE(posted.total, 0) - COALESCE(settled.amount, 0)) AS open,
				CASE WHEN documents.kind IN (`+notes+`) THEN 0 ELSE ?::date - COALESCE(documents.due_date, documents.doc_date) END AS late
			FROM documents LEFT JOIN posted ON posted.id = documents.id LEFT JOIN settled ON settled.id = documents.id
			WHERE documents.company_id = ? AND documents.kind IN (`+bills+`, `+notes+`) AND (posted.id IS NOT NULL OR settled.id IS NOT NULL)
		)
		SELECT balances.id, party.name AS party, balances.kind, balances.id AS document_id, balances.number, balances.reference, balances.due_date,
			CASE WHEN late <= 0 THEN open END AS current, CASE WHEN late BETWEEN 1 AND 30 THEN open END AS late30, CASE WHEN late BETWEEN 31 AND 60 THEN open END AS late60,
			CASE WHEN late BETWEEN 61 AND 90 THEN open END AS late90, CASE WHEN late > 90 THEN open END AS older, open
		FROM balances JOIN `+party+`s AS party ON party.id = balances.party_id WHERE open <> 0
		ORDER BY party.name, balances.due_date, balances.id
	`, company(ctx), params.To, branch(ctx), branch(ctx), params.To, params.To, company(ctx))
	if err != nil {
		return Result{}, err
	}
	linkDocuments(ctx, rows)

	result := Result{Table: strip([]table.Column{
		col("party", label, table.Text), col("number", "Dokumen", table.Code), extra("reference", "Referensi", table.Text), extra("due_date", "Jatuh tempo", table.Date),
		extra("current", "Belum jatuh tempo", table.Money), extra("late30", "1-30 hari", table.Money), extra("late60", "31-60 hari", table.Money),
		extra("late90", "61-90 hari", table.Money), extra("older", "Lebih dari 90", table.Money), col("open", "Sisa", table.Money),
	}, rows)}
	result.Sum("Total", "current", "late30", "late60", "late90", "older", "open")
	if access.From(ctx).Can(access.ReportFinance) {
		result.Notes = []string{"Totalnya sama dengan saldo akun " + account + " pada tanggal yang sama."}
	}

	return result, nil
}
