package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/access"
	"app/actions"
	"app/handlers/documents"
	"app/table"
)

// figure is a number worth seeing first. Attention marks one that needs someone to act.
type figure struct {
	Label     string `json:"label"`
	Value     any    `json:"value"`
	Type      string `json:"type"`
	Href      string `json:"href"`
	Attention bool   `json:"attention"`
}

// Show gives each role the numbers and tasks it can act on.
func Show(r *web.Request) *web.Response {
	active := access.From(r)
	waiting, err := documents.Waiting(r)
	if err != nil {
		return web.Fail(err)
	}

	figures := []figure{}
	add := func(permission, label, kind, href string, attention bool, query string, args ...any) error {
		if !active.Can(permission) {
			return nil
		}
		rows, err := table.Query(r, query, args...)
		if err != nil {
			return err
		}
		value := rows[0].Decimal("value")
		figures = append(figures, figure{Label: label, Value: value, Type: kind, Href: href, Attention: attention && value.Sign() > 0})

		return nil
	}

	company, branch, today := active.Company.ID, active.BranchID(), actions.Today(r)
	for _, step := range []func() error{
		func() error {
			return add(access.ReportFinance, "Kas dan bank", table.Money, "/reports/cash-flow", false, `
				SELECT COALESCE(SUM(lines.debit - lines.credit), 0) AS value FROM journal_lines AS lines
				JOIN chart_of_accounts AS accounts ON accounts.id = lines.account_id JOIN journal_entries AS entries ON entries.id = lines.journal_entry_id
				WHERE lines.company_id = ? AND accounts.is_cash AND (?::bigint IS NULL OR entries.branch_id = ?)`, company, branch, branch)
		},
		func() error {
			return add(access.ReportSales, "Penjualan bulan ini", table.Money, "/reports/sales", false, `
				SELECT COALESCE(SUM(CASE kind WHEN 'sales_return' THEN -subtotal ELSE subtotal END), 0) AS value FROM documents
				WHERE company_id = ? AND kind IN ('customer_invoice', 'sales_return') AND status IN ('posted', 'partial', 'paid')
					AND doc_date >= ? AND (?::bigint IS NULL OR branch_id = ?)`, company, actions.PeriodStart(today), branch, branch)
		},
		func() error {
			return add(access.ReportSales, "Piutang lewat jatuh tempo", table.Money, "/reports/receivables", true, `
				SELECT COALESCE(SUM(total - settled), 0) AS value FROM documents
				WHERE company_id = ? AND kind = 'customer_invoice' AND status IN ('posted', 'partial') AND due_date < ? AND (?::bigint IS NULL OR branch_id = ?)`, company, today, branch, branch)
		},
		func() error {
			return add(access.ReportPurchase, "Utang jatuh tempo 7 hari lagi", table.Money, "/reports/payables", true, `
				SELECT COALESCE(SUM(total - settled), 0) AS value FROM documents
				WHERE company_id = ? AND kind IN ('vendor_bill', 'expense_bill') AND status IN ('posted', 'partial') AND due_date <= ?::date + 7
					AND (?::bigint IS NULL OR branch_id = ?)`, company, today, branch, branch)
		},
		func() error {
			return add(access.CostView, "Nilai stok", table.Money, "/stock", false, `SELECT COALESCE(SUM(total_value), 0) AS value FROM stock_balances WHERE company_id = ?`, company)
		},
		func() error {
			return add(access.Manage("goods_receipt"), "Pesanan menunggu barang datang", table.Qty, "/documents/goods_receipt/create", false, `
				SELECT COUNT(*) AS value FROM documents WHERE company_id = ? AND kind = 'purchase_order' AND status IN ('approved', 'partial') AND (?::bigint IS NULL OR branch_id IS NULL OR branch_id = ?)`, company, branch, branch)
		},
		func() error {
			return add(access.Manage("delivery_order"), "Pesanan menunggu dikirim", table.Qty, "/documents/delivery_order/create", true, `
				SELECT COUNT(*) AS value FROM documents WHERE company_id = ? AND kind = 'sales_order' AND status IN ('confirmed', 'partial') AND (?::bigint IS NULL OR branch_id IS NULL OR branch_id = ?)`, company, branch, branch)
		},
		func() error {
			return add(access.Manage("customer_invoice"), "Pengiriman belum difakturkan", table.Qty, "/documents/customer_invoice/sources", true, `
				SELECT COUNT(*) AS value FROM documents WHERE company_id = ? AND kind = 'delivery_order' AND status = 'posted' AND (?::bigint IS NULL OR branch_id = ?) AND EXISTS (
					SELECT 1 FROM document_lines AS line WHERE line.document_id = documents.id AND line.base_qty > COALESCE((
						SELECT SUM(taken.base_qty) FROM document_lines AS taken JOIN documents AS taker ON taker.id = taken.document_id
						WHERE taken.source_line_id = line.id AND taker.status IN ('posted', 'partial', 'paid')
							AND (taker.kind = 'customer_invoice' OR (taker.kind = 'sales_return' AND taken.target_id IS NULL))), 0))`, company, branch, branch)
		},
		func() error {
			return add(access.UserManage, "Pengguna aktif", table.Qty, "/users", false, `
				SELECT COUNT(DISTINCT users.id) AS value FROM users JOIN user_roles ON user_roles.user_id = users.id WHERE company_id = ? AND deactivated_at IS NULL`, company)
		},
	} {
		if err := step(); err != nil {
			return web.Fail(err)
		}
	}

	var outOfStock, trend []table.Row
	if active.Can(access.StockView) {
		if outOfStock, err = table.Query(r, `
			SELECT id, sku, name FROM products WHERE company_id = ? AND is_active AND type = 'goods'
				AND NOT EXISTS (SELECT 1 FROM stock_balances WHERE product_id = products.id AND qty_on_hand > 0) ORDER BY name LIMIT 9
		`, company); err != nil {
			return web.Fail(err)
		}
	}
	if active.Can(access.ReportSales) {
		if trend, err = table.Query(r, `
			SELECT to_char(months.day, 'YYYY-MM') AS month, COALESCE(SUM(CASE documents.kind WHEN 'sales_return' THEN -subtotal ELSE subtotal END), 0) AS amount
			FROM generate_series(date_trunc('month', ?::date) - interval '5 months', date_trunc('month', ?::date), interval '1 month') AS months (day)
			LEFT JOIN documents ON documents.company_id = ? AND documents.kind IN ('customer_invoice', 'sales_return') AND documents.status IN ('posted', 'partial', 'paid')
				AND date_trunc('month', documents.doc_date) = months.day AND (?::bigint IS NULL OR documents.branch_id = ?)
			GROUP BY months.day ORDER BY months.day
		`, today, today, company, branch, branch); err != nil {
			return web.Fail(err)
		}
	}
	setup, err := setupSteps(r, active)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard", inertia.Props{
		"figures": figures, "waiting": waiting, "outOfStock": outOfStock, "trend": trend, "setup": setup,
	})
}

type setupStep struct {
	Label string `json:"label"`
	Href  string `json:"href"`
	Done  bool   `json:"done"`
}

// setupSteps guides a new company until its first transaction.
func setupSteps(r *web.Request, active *access.Active) ([]setupStep, error) {
	rows, err := table.Query(r, `
		SELECT EXISTS (SELECT 1 FROM journal_entries WHERE company_id = ?) AS trading,
			(SELECT tax_id IS NOT NULL FROM companies WHERE id = ?) AS company,
			EXISTS (SELECT 1 FROM products WHERE company_id = ?) AS products, EXISTS (SELECT 1 FROM warehouses WHERE company_id = ?) AS warehouses,
			EXISTS (SELECT 1 FROM customers WHERE company_id = ?) AND EXISTS (SELECT 1 FROM vendors WHERE company_id = ?) AS partners
	`, active.Company.ID, active.Company.ID, active.Company.ID, active.Company.ID, active.Company.ID, active.Company.ID)
	if err != nil || rows[0]["trading"] == true {
		return nil, err
	}

	steps := []setupStep{}
	for _, step := range []struct {
		permission, label, href, key string
	}{
		{access.CompanyManage, "Isi data perusahaan", "/settings/company", "company"},
		{access.WarehouseManage, "Tambah gudang", "/master/warehouses", "warehouses"},
		{access.ProductManage, "Tambah atau impor produk", "/master/products", "products"},
		{access.VendorManage, "Tambah vendor", "/master/vendors", "partners"},
		{access.CustomerManage, "Tambah pelanggan", "/master/customers", "partners"},
		{access.Manage("stock_adjustment"), "Catat stok awal", "/documents/stock_adjustment", "trading"},
	} {
		if active.Can(step.permission) {
			steps = append(steps, setupStep{Label: step.label, Href: step.href, Done: rows[0][step.key] == true})
		}
	}

	return steps, nil
}
