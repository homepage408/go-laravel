package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func seedERP(ctx context.Context) error {
	conn := db.From(ctx)

	// 1. Default Company
	if _, err := conn.Exec(ctx, `
		INSERT INTO companies (code, name, currency, is_active, created_at, updated_at)
		VALUES ('DEFAULT', 'PT Contoh Nusantara', 'IDR', true, NOW(), NOW())
		ON CONFLICT (code) DO NOTHING
	`); err != nil {
		return err
	}

	company, err := model.Query[models.Company]().Where("code", "=", "DEFAULT").First(ctx)
	if err != nil {
		return err
	}
	companyID := company.ID

	// 2. Default Branch
	if _, err := conn.Exec(ctx, `
		INSERT INTO branches (company_id, code, name, is_active, created_at, updated_at)
		VALUES ($1, 'HQ', 'Kantor Pusat', true, NOW(), NOW())
		ON CONFLICT (company_id, code) DO NOTHING
	`, companyID); err != nil {
		return err
	}

	// 3. Standard ERP Roles
	roles := []struct{ slug, name, desc string }{
		{"super-admin", "Super Admin", "Full system configuration, RBAC, and audit trail access"},
		{"procurement", "Procurement", "Manage PR, PO, vendors, and purchase approvals"},
		{"warehouse", "Warehouse", "Manage GRN, DO, transfers, adjustments, and stock opname"},
		{"sales", "Sales", "Manage quotations, sales orders, customers, and discounts"},
		{"finance", "Finance & Accounting", "Manage 3-way matching, AP/AR, journals, and closing"},
		{"executive", "Executive", "Read-only analytics, reports, and high-value approvals"},
	}
	for _, r := range roles {
		if _, err := conn.Exec(ctx, `
			INSERT INTO roles (slug, name, description, created_at, updated_at)
			VALUES ($1, $2, $3, NOW(), NOW())
			ON CONFLICT (slug) DO NOTHING
		`, r.slug, r.name, r.desc); err != nil {
			return err
		}
	}

	// 4. Default Units of Measure
	uoms := []struct{ code, name string }{
		{"PCS", "Pieces"},
		{"BOX", "Box"},
		{"KG", "Kilogram"},
		{"LTR", "Liter"},
		{"SET", "Set"},
	}
	for _, u := range uoms {
		if _, err := conn.Exec(ctx, `
			INSERT INTO uoms (company_id, code, name, is_active, created_at, updated_at)
			VALUES ($1, $2, $3, true, NOW(), NOW())
			ON CONFLICT (company_id, code) DO NOTHING
		`, companyID, u.code, u.name); err != nil {
			return err
		}
	}

	// 5. Default Chart of Accounts (SAK)
	accounts := []struct{ code, name, accType string }{
		{"1101", "Kas & Bank", "asset"},
		{"1201", "Piutang Usaha", "asset"},
		{"1301", "Persediaan Barang", "asset"},
		{"2101", "Hutang Usaha", "liability"},
		{"3101", "Modal Disetor", "equity"},
		{"4101", "Pendapatan Penjualan", "revenue"},
		{"5101", "Harga Pokok Penjualan", "expense"},
		{"6101", "Beban Operasional", "expense"},
	}
	for _, a := range accounts {
		if _, err := conn.Exec(ctx, `
			INSERT INTO chart_of_accounts (company_id, code, name, account_type, is_group, is_active, created_at, updated_at)
			VALUES ($1, $2, $3, $4, false, true, NOW(), NOW())
			ON CONFLICT (company_id, code) DO NOTHING
		`, companyID, a.code, a.name, a.accType); err != nil {
			return err
		}
	}

	return nil
}
