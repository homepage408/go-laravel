package actions

import (
	"context"

	"go.laravel.com/db"

	"app/access"
	"app/models"
)

type accountSeed struct {
	code, name, kind string
	control, cash    bool
	flow             string
	purposes         []string
}

var standardAccounts = []accountSeed{
	{code: "1101", name: "Kas", kind: "asset", cash: true},
	{code: "1102", name: "Bank", kind: "asset", cash: true},
	{code: "1201", name: "Piutang Usaha", kind: "asset", control: true, purposes: []string{Receivable}},
	{code: "1202", name: "Piutang Belum Ditagih", kind: "asset", control: true, purposes: []string{UnbilledRevenue}},
	{code: "1301", name: "Persediaan Barang", kind: "asset", control: true, purposes: []string{Inventory}},
	{code: "1302", name: "Persediaan Dalam Perjalanan", kind: "asset", control: true, purposes: []string{Transit}},
	{code: "1401", name: "PPN Masukan", kind: "asset", purposes: []string{VATIn}},
	{code: "1402", name: "PPh Dibayar di Muka", kind: "asset", purposes: []string{WithholdingPaid}},
	{code: "1403", name: "Uang Muka Pembelian", kind: "asset", control: true, purposes: []string{VendorAdvances}},
	{code: "1501", name: "Aset Tetap", kind: "asset", flow: "investing"},
	{code: "1502", name: "Akumulasi Penyusutan", kind: "asset", flow: "investing"},
	{code: "2101", name: "Utang Usaha", kind: "liability", control: true, purposes: []string{Payable}},
	{code: "2102", name: "Barang Diterima Belum Ditagih", kind: "liability", control: true, purposes: []string{GRNI}},
	{code: "2103", name: "Uang Muka Pelanggan", kind: "liability", control: true, purposes: []string{CustomerAdvances}},
	{code: "2201", name: "PPN Keluaran", kind: "liability", purposes: []string{VATOut}},
	{code: "2202", name: "Utang PPh", kind: "liability", purposes: []string{WithholdingOwed}},
	{code: "2301", name: "Pinjaman", kind: "liability", flow: "financing"},
	{code: "3101", name: "Modal Disetor", kind: "equity", flow: "financing"},
	{code: "3201", name: "Laba Ditahan", kind: "equity", flow: "financing", purposes: []string{RetainedEarnings}},
	{code: "3301", name: "Saldo Awal", kind: "equity", flow: "financing", purposes: []string{OpeningBalance}},
	{code: "4101", name: "Pendapatan Penjualan", kind: "revenue", purposes: []string{Sales}},
	{code: "4102", name: "Retur Penjualan", kind: "revenue", purposes: []string{SalesReturns}},
	{code: "4201", name: "Pendapatan Lain-lain", kind: "revenue"},
	{code: "5101", name: "Harga Pokok Penjualan", kind: "expense", purposes: []string{CostOfSales}},
	{code: "5102", name: "Selisih Harga Pembelian", kind: "expense", purposes: []string{PriceVariance}},
	{code: "5103", name: "Selisih Persediaan", kind: "expense", purposes: []string{StockVariance}},
	{code: "6101", name: "Beban Operasional", kind: "expense"},
	{code: "6102", name: "Beban Sewa", kind: "expense"},
	{code: "6103", name: "Beban Jasa Profesional", kind: "expense"},
	{code: "6104", name: "Beban Penyusutan", kind: "expense"},
	{code: "6901", name: "Beban Administrasi Bank", kind: "expense"},
	{code: "6902", name: "Selisih Pembulatan", kind: "expense"},
}

var standardUnits = []struct{ code, name, coretax string }{
	{"PCS", "Pieces", "UM.0021"},
	{"BOX", "Boks", "UM.0022"},
	{"KG", "Kilogram", "UM.0003"},
	{"LTR", "Liter", "UM.0007"},
	{"SET", "Set", "UM.0019"},
}

var standardTaxes = []struct {
	code, name, kind, coretax string
	rate                      string
	numerator, denominator    int
}{
	{"PPN", "PPN 12% dengan DPP 11/12", "vat", "04", "12", 11, 12},
	{"PPN-MEWAH", "PPN 12% barang mewah", "vat", "01", "12", 1, 1},
	{"PPH23-JASA", "PPh 23 jasa dan sewa harta 2%", "withholding", "", "2", 1, 1},
	{"PPH42-SEWA", "PPh final sewa tanah dan bangunan 10%", "withholding", "", "10", 1, 1},
}

var standardApprovals = []struct {
	kind, role string
	level      int
	minimum    int64
}{
	{"purchase_request", "purchasing-manager", 1, 0},
	{"purchase_order", "purchasing-manager", 1, 0},
	{"purchase_order", "executive", 2, 100_000_000},
	{"vendor_bill", "purchasing-manager", 1, 0},
	{"expense_bill", "accountant", 1, 0},
	{"vendor_payment", "accountant", 1, 0},
	{"vendor_payment", "executive", 2, 100_000_000},
	{"customer_refund", "accountant", 1, 0},
	{"quotation", "sales-manager", 1, 0},
	{"sales_order", "sales-manager", 1, 0},
	{"sales_return", "sales-manager", 1, 0},
	{"stock_adjustment", "accountant", 1, 0},
	{"stock_count", "accountant", 1, 0},
	{"journal", "executive", 1, 0},
}

// SyncRoles writes the roles and permissions of the access package to the database.
func SyncRoles(ctx context.Context) error {
	for _, role := range access.Roles {
		roleID, err := db.SelectOne[int64](ctx, `
			INSERT INTO roles (slug, name, description, created_at, updated_at) VALUES (?, ?, ?, NOW(), NOW())
			ON CONFLICT (slug) DO UPDATE SET name = EXCLUDED.name, description = EXCLUDED.description, updated_at = NOW()
			RETURNING id
		`, role.Slug, role.Name, role.Description)
		if err != nil {
			return err
		}
		if _, err := db.Exec(ctx, `DELETE FROM role_permissions WHERE role_id = ?`, roleID); err != nil {
			return err
		}
		for _, permission := range role.Permissions {
			if _, err := db.Exec(ctx, `
				WITH permission AS (
					INSERT INTO permissions (slug, module, created_at, updated_at) VALUES (?, split_part(?, '.', 1), NOW(), NOW())
					ON CONFLICT (slug) DO UPDATE SET updated_at = NOW() RETURNING id
				)
				INSERT INTO role_permissions (role_id, permission_id) SELECT ?, id FROM permission ON CONFLICT DO NOTHING
			`, permission, permission, roleID); err != nil {
				return err
			}
		}
	}

	// The roles from before the access package never granted anything, so only unused ones are removed.
	_, err := db.Exec(ctx, `
		DELETE FROM roles WHERE slug IN ('procurement')
			AND NOT EXISTS (SELECT 1 FROM user_roles WHERE role_id = roles.id)
	`)

	return err
}

// SetUpCompany gives a company what it needs to work: a branch, units, accounts, taxes, terms, and approval rules.
// Running it again only adds what is missing.
func SetUpCompany(ctx context.Context, company models.Company) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		// Another run for the same company waits here...
		if _, err := db.Exec(ctx, `SELECT 1 FROM companies WHERE id = ? FOR UPDATE`, company.ID); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, `
			INSERT INTO branches (company_id, code, name, is_active, created_at, updated_at)
			SELECT ?, 'HQ', 'Kantor Pusat', true, NOW(), NOW()
			WHERE NOT EXISTS (SELECT 1 FROM branches WHERE company_id = ?)
		`, company.ID, company.ID); err != nil {
			return err
		}

		for _, unit := range standardUnits {
			if _, err := db.Exec(ctx, `
				INSERT INTO uoms (company_id, code, name, coretax_code, is_active, created_at, updated_at)
				VALUES (?, ?, ?, ?, true, NOW(), NOW())
				ON CONFLICT (company_id, code) DO UPDATE SET coretax_code = COALESCE(uoms.coretax_code, EXCLUDED.coretax_code)
			`, company.ID, unit.code, unit.name, unit.coretax); err != nil {
				return err
			}
		}
		if err := setUpAccounts(ctx, company); err != nil {
			return err
		}

		for _, tax := range standardTaxes {
			if _, err := db.Exec(ctx, `
				WITH code AS (
					INSERT INTO tax_codes (company_id, code, name, kind, coretax_code, created_at, updated_at)
					VALUES (?, ?, ?, ?, NULLIF(?, ''), NOW(), NOW()) ON CONFLICT DO NOTHING RETURNING id
				)
				INSERT INTO tax_rates (company_id, tax_code_id, rate, base_numerator, base_denominator, starts_on, created_at, updated_at)
				SELECT ?, id, ?::numeric, ?, ?, '2025-01-01', NOW(), NOW() FROM code
			`, company.ID, tax.code, tax.name, tax.kind, tax.coretax, company.ID, tax.rate, tax.numerator, tax.denominator); err != nil {
				return err
			}
		}

		for _, term := range []struct {
			code, name string
			days       int
		}{{"TUNAI", "Tunai", 0}, {"NET14", "14 hari", 14}, {"NET30", "30 hari", 30}, {"NET60", "60 hari", 60}} {
			if _, err := db.Exec(ctx, `
				INSERT INTO payment_terms (company_id, code, name, days, created_at, updated_at)
				VALUES (?, ?, ?, ?, NOW(), NOW()) ON CONFLICT DO NOTHING
			`, company.ID, term.code, term.name, term.days); err != nil {
				return err
			}
		}

		for _, rule := range standardApprovals {
			if _, err := db.Exec(ctx, `
				INSERT INTO approval_rules (company_id, kind, role, level, min_amount, created_at, updated_at)
				SELECT ?, ?, ?, ?, ?, NOW(), NOW()
				WHERE NOT EXISTS (SELECT 1 FROM approval_rules WHERE company_id = ? AND kind = ? AND level = ?)
			`, company.ID, rule.kind, rule.role, rule.level, rule.minimum, company.ID, rule.kind, rule.level); err != nil {
				return err
			}
		}

		return nil
	})
}

func setUpAccounts(ctx context.Context, company models.Company) error {
	for _, account := range standardAccounts {
		if account.flow == "" {
			account.flow = "operating"
		}
		id, err := db.SelectOne[int64](ctx, `
			INSERT INTO chart_of_accounts
				(company_id, code, name, account_type, is_group, is_active, is_control, is_cash, cash_flow, created_at, updated_at)
			VALUES (?, ?, ?, ?, false, true, ?, ?, ?, NOW(), NOW())
			ON CONFLICT (company_id, code) DO UPDATE SET
				name = CASE WHEN chart_of_accounts.name IN ('Kas & Bank', 'Hutang Usaha') THEN EXCLUDED.name ELSE chart_of_accounts.name END,
				is_control = chart_of_accounts.is_control OR EXCLUDED.is_control,
				is_cash = chart_of_accounts.is_cash OR EXCLUDED.is_cash
			RETURNING id
		`, company.ID, account.code, account.name, account.kind, account.control, account.cash, account.flow)
		if err != nil {
			return err
		}

		for _, purpose := range account.purposes {
			if _, err := db.Exec(ctx, `
				INSERT INTO account_mappings (company_id, purpose, account_id, created_at, updated_at)
				VALUES (?, ?, ?, NOW(), NOW()) ON CONFLICT DO NOTHING
			`, company.ID, purpose, id); err != nil {
				return err
			}
		}
		if account.cash {
			if _, err := db.Exec(ctx, `
				INSERT INTO bank_accounts (company_id, account_id, code, name, created_at, updated_at)
				VALUES (?, ?, UPPER(?), ?, NOW(), NOW()) ON CONFLICT DO NOTHING
			`, company.ID, id, account.name, account.name); err != nil {
				return err
			}
		}
	}

	return nil
}
