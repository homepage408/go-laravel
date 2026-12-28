package stock

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/access"
	"app/table"
)

const perPage = 50

type filters struct {
	Q         string `json:"q"`
	Warehouse int64  `json:"warehouse"`
	Page      int    `json:"page"`
}

// Index shows what is on hand, what is promised, and what is still on its way.
func Index(r *web.Request) *web.Response {
	filter, err := r.Query[filters]()
	if err != nil {
		return web.Fail(err)
	}
	filter.Page = max(1, filter.Page)
	active := access.From(r)

	rows, err := table.Query(r, `
		SELECT balances.id, products.sku, products.name, warehouses.code AS warehouse, uoms.code AS uom, balances.product_id, balances.warehouse_id,
			balances.qty_on_hand, balances.qty_reserved, balances.qty_on_hand - balances.qty_reserved AS available,
			balances.avg_cost, balances.total_value, COUNT(*) OVER () AS matches, SUM(balances.total_value) OVER () AS value
		FROM stock_balances AS balances
		JOIN products ON products.id = balances.product_id JOIN uoms ON uoms.id = products.uom_id
		JOIN warehouses ON warehouses.id = balances.warehouse_id
		WHERE balances.company_id = ? AND (products.sku ILIKE ? OR products.name ILIKE ? OR products.barcode = ?)
			AND (? = 0 OR balances.warehouse_id = ?)
			AND (?::bigint IS NULL OR warehouses.branch_id IS NULL OR warehouses.branch_id = ?)
		ORDER BY products.name, warehouses.code LIMIT ? OFFSET ?
	`, active.Company.ID, table.Like(filter.Q), table.Like(filter.Q), filter.Q, filter.Warehouse, filter.Warehouse,
		active.BranchID(), active.BranchID(), perPage, (filter.Page-1)*perPage)
	if err != nil {
		return web.Fail(err)
	}

	columns := []table.Column{
		{Key: "sku", Label: "SKU", Type: table.Code}, {Key: "name", Label: "Produk", Type: table.Text}, {Key: "warehouse", Label: "Gudang", Type: table.Code},
		{Key: "qty_on_hand", Label: "Di gudang", Type: table.Qty}, {Key: "qty_reserved", Label: "Dipesan", Type: table.Qty, Secondary: true},
		{Key: "available", Label: "Tersedia", Type: table.Qty}, {Key: "uom", Label: "Satuan", Type: table.Code, Secondary: true},
	}
	seesCost := active.Can(access.CostView)
	if seesCost {
		columns = append(columns, table.Column{Key: "avg_cost", Label: "Harga rata-rata", Type: table.Money, Secondary: true},
			table.Column{Key: "total_value", Label: "Nilai", Type: table.Money, Secondary: true})
	}

	matches := int64(0)
	var value any
	for _, row := range rows {
		matches, _ = row["matches"].(int64)
		if seesCost {
			value = row["value"]
		} else {
			delete(row, "avg_cost")
			delete(row, "total_value")
		}
		delete(row, "value")
		if active.Can(access.ReportStock) {
			row["href"] = "/reports/stock-card?product_id=" + number(row["product_id"]) + "&warehouse_id=" + number(row["warehouse_id"])
		}
	}

	warehouses, err := table.Query(r, `SELECT id AS value, code || ' - ' || name AS label FROM warehouses WHERE company_id = ? AND is_active ORDER BY name`, active.Company.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Stock", inertia.Props{
		"table": table.Table{Columns: columns, Rows: rows}, "filters": filter, "warehouses": warehouses, "value": value,
		"pages": (matches + perPage - 1) / perPage, "matches": matches,
	})
}
