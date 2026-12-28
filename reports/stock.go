package reports

import (
	"context"
	"fmt"

	"app/table"
)

func text(value any) string { return fmt.Sprint(value) }

func stockCard(ctx context.Context, params Params) (Result, error) {
	// The opening balance is a row of its own, so the running balance starts right.
	rows, err := table.Query(ctx, `
		SELECT id, entry_date, number, kind, document_id, warehouse, qty_in, qty_out, value,
			SUM(qty_in - qty_out) OVER ordered AS balance, SUM(value) OVER ordered AS balance_value
		FROM (
			SELECT 0 AS id, ?::date AS entry_date, 'Saldo awal' AS number, NULL AS kind, NULL::bigint AS document_id, NULL AS warehouse,
				COALESCE(SUM(qty_in - qty_out), 0) AS qty_in, 0 AS qty_out, COALESCE(SUM(value), 0) AS value
			FROM stock_ledger_entries WHERE company_id = ? AND product_id = ? AND (? = 0 OR warehouse_id = ?) AND entry_date < ?
			UNION ALL
			SELECT entries.id, entries.entry_date, documents.number, documents.kind, documents.id, warehouses.code, entries.qty_in, entries.qty_out, entries.value
			FROM stock_ledger_entries AS entries JOIN warehouses ON warehouses.id = entries.warehouse_id
			LEFT JOIN documents ON documents.id = entries.document_id
			WHERE entries.company_id = ? AND entries.product_id = ? AND (? = 0 OR entries.warehouse_id = ?) AND entries.entry_date BETWEEN ? AND ?
		) AS movements
		WINDOW ordered AS (ORDER BY entry_date, id)
		ORDER BY entry_date, id
	`, params.From, company(ctx), params.ProductID, params.WarehouseID, params.WarehouseID, params.From,
		company(ctx), params.ProductID, params.WarehouseID, params.WarehouseID, params.From, params.To)
	if err != nil {
		return Result{}, err
	}
	if len(rows) > 0 {
		rows[0]["qty_in"], rows[0]["value"], rows[0]["strong"] = nil, nil, true
	}
	linkDocuments(ctx, rows)

	columns := []table.Column{
		col("entry_date", "Tanggal", table.Date), col("number", "Dokumen", table.Code), extra("kind_name", "Jenis", table.Text), extra("warehouse", "Gudang", table.Code),
		col("qty_in", "Masuk", table.Qty), col("qty_out", "Keluar", table.Qty), col("balance", "Saldo", table.Qty),
	}
	if seesCost(ctx) {
		columns = append(columns, extra("value", "Nilai", table.Money), extra("balance_value", "Saldo nilai", table.Money))
	}

	return Result{Table: strip(columns, rows)}, nil
}

// strip removes values without a column, so hidden costs never reach the browser.
func strip(columns []table.Column, rows []table.Row) table.Table {
	for i, row := range rows {
		kept := table.Row{}
		for _, key := range []string{"id", "href", "strong", "level"} {
			if value, ok := row[key]; ok {
				kept[key] = value
			}
		}
		for _, column := range columns {
			kept[column.Key] = row[column.Key]
		}
		rows[i] = kept
	}

	return table.Table{Columns: columns, Rows: rows}
}

func stockValue(ctx context.Context, params Params) (Result, error) {
	rows, err := table.Query(ctx, `
		SELECT MIN(entries.id) AS id, products.sku, products.name, warehouses.code AS warehouse, uoms.code AS uom,
			SUM(qty_in - qty_out) AS qty, SUM(value) AS value, ROUND(SUM(value) / NULLIF(SUM(qty_in - qty_out), 0), 2) AS average
		FROM stock_ledger_entries AS entries JOIN products ON products.id = entries.product_id JOIN uoms ON uoms.id = products.uom_id
		JOIN warehouses ON warehouses.id = entries.warehouse_id
		WHERE entries.company_id = ? AND entries.entry_date <= ? AND (? = 0 OR entries.warehouse_id = ?)
			AND (?::bigint IS NULL OR warehouses.branch_id IS NULL OR warehouses.branch_id = ?)
		GROUP BY products.id, warehouses.id, uoms.id
		HAVING SUM(qty_in - qty_out) <> 0 OR SUM(value) <> 0
		ORDER BY products.name, warehouses.code
	`, company(ctx), params.To, params.WarehouseID, params.WarehouseID, branch(ctx), branch(ctx))
	if err != nil {
		return Result{}, err
	}

	columns := []table.Column{
		col("sku", "SKU", table.Code), col("name", "Produk", table.Text), extra("warehouse", "Gudang", table.Code), col("qty", "Jumlah", table.Qty), extra("uom", "Satuan", table.Code),
	}
	if !seesCost(ctx) {
		return Result{Table: strip(columns, rows)}, nil
	}

	result := Result{Table: strip(append(columns, extra("average", "Harga rata-rata", table.Money), col("value", "Nilai", table.Money)), rows)}
	result.Sum("Total", "value")
	result.Notes = []string{"Jika semua gudang dipilih, totalnya sama dengan akun Persediaan di neraca."}

	return result, nil
}

func slowMoving(ctx context.Context, params Params) (Result, error) {
	rows, err := table.Query(ctx, `
		SELECT balances.id, products.sku, products.name, warehouses.code AS warehouse, balances.qty_on_hand, balances.total_value, moved.last_out,
			(NOW() AT TIME ZONE 'Asia/Jakarta')::date - COALESCE(moved.last_out, moved.first_in) AS days
		FROM stock_balances AS balances JOIN products ON products.id = balances.product_id JOIN warehouses ON warehouses.id = balances.warehouse_id
		JOIN LATERAL (
			SELECT MAX(entry_date) FILTER (WHERE qty_out > 0) AS last_out, MIN(entry_date) AS first_in
			FROM stock_ledger_entries WHERE product_id = balances.product_id AND warehouse_id = balances.warehouse_id
		) AS moved ON true
		WHERE balances.company_id = ? AND balances.qty_on_hand > 0 AND (? = 0 OR balances.warehouse_id = ?)
			AND (?::bigint IS NULL OR warehouses.branch_id IS NULL OR warehouses.branch_id = ?)
			AND (NOW() AT TIME ZONE 'Asia/Jakarta')::date - COALESCE(moved.last_out, moved.first_in) >= ?
		ORDER BY days DESC, products.name
	`, company(ctx), params.WarehouseID, params.WarehouseID, branch(ctx), branch(ctx), params.Days)
	if err != nil {
		return Result{}, err
	}

	columns := []table.Column{
		col("sku", "SKU", table.Code), col("name", "Produk", table.Text), extra("warehouse", "Gudang", table.Code), col("qty_on_hand", "Jumlah", table.Qty),
		extra("last_out", "Terakhir keluar", table.Date), col("days", "Hari diam", table.Qty),
	}
	if !seesCost(ctx) {
		return Result{Table: strip(columns, rows)}, nil
	}
	result := Result{Table: strip(append(columns, extra("total_value", "Nilai", table.Money)), rows)}
	result.Sum("Total", "total_value")

	return result, nil
}
