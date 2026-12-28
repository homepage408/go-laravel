// Package navigation tells the pages which menu and company belong to the active user.
package navigation

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/access"
	"app/actions"
	"app/handlers/master"
	"app/reports"
)

// Share runs after access.InCompany, because the menu depends on the company.
type Share struct{}

func (Share) Handle(r *web.Request, next web.Next) *web.Response {
	active := access.From(r)
	inertia.Share(r, "navigation", menu(active))
	inertia.Share(r, "workplace", workplace(active))

	return next(r)
}

type menuItem struct {
	Label string `json:"label"`
	Href  string `json:"href"`
}

type menuSection struct {
	Label string     `json:"label"`
	Items []menuItem `json:"items"`
}

// menu lists the pages that the active user may open.
func menu(active *access.Active) []menuSection {
	documents := func(kinds ...string) []menuItem {
		var items []menuItem
		for _, kind := range kinds {
			if active.Can(access.View(kind)) {
				items = append(items, menuItem{actions.KindNamed(kind).Name, "/documents/" + kind})
			}
		}

		return items
	}
	records := func(slugs ...string) []menuItem {
		var items []menuItem
		for _, slug := range slugs {
			if resource := master.Named(slug); active.Can(resource.View) {
				items = append(items, menuItem{resource.Name, "/master/" + slug})
			}
		}

		return items
	}
	page := func(label, href string, permissions ...string) []menuItem {
		if !active.Can(permissions...) {
			return nil
		}

		return []menuItem{{label, href}}
	}
	join := func(groups ...[]menuItem) []menuItem {
		items := []menuItem{}
		for _, group := range groups {
			items = append(items, group...)
		}

		return items
	}
	var reportPermissions []string
	for _, report := range reports.All {
		reportPermissions = append(reportPermissions, report.Permission)
	}

	sections := []menuSection{
		{"", join([]menuItem{{"Dasbor", "/dashboard"}, {"Persetujuan", "/approvals"}}, page("Laporan", "/reports", reportPermissions...))},
		{"Pembelian", documents("purchase_request", "purchase_order", "goods_receipt", "purchase_return", "vendor_bill", "expense_bill", "vendor_payment", "vendor_advance", "vendor_refund")},
		{"Penjualan", documents("quotation", "sales_order", "delivery_order", "customer_invoice", "sales_return", "customer_receipt", "customer_advance", "customer_refund")},
		{"Stok", join(page("Stok gudang", "/stock", access.StockView), documents("stock_transfer", "transfer_receipt", "stock_count", "stock_adjustment"))},
		{"Keuangan", join(documents("journal", "bank_transfer"), page("Rekonsiliasi bank", "/bank", access.BankReconcile),
			page("Faktur pajak", "/coretax", access.TaxExport), page("Tutup buku", "/periods", access.PeriodManage))},
		{"Data", join(records("products", "categories", "units", "conversions", "warehouses", "customers", "vendors"),
			page("Rekening vendor", "/vendor-banks", access.VendorManage, access.VendorBank))},
		{"Pengaturan", join(
			page("Perusahaan", "/settings/company", access.CompanyManage), page("Pengguna", "/users", access.UserManage),
			records("branches", "approval-rules", "delegations"), setupRecords(active), page("Jejak audit", "/audit", access.AuditView),
		)},
	}

	shown := []menuSection{}
	for _, section := range sections {
		if len(section.Items) > 0 {
			shown = append(shown, section)
		}
	}

	return shown
}

// setupRecords are only in the menu of people who can change them, to keep other menus short.
func setupRecords(active *access.Active) []menuItem {
	var items []menuItem
	for _, slug := range []string{"accounts", "account-mappings", "bank-accounts", "tax-codes", "tax-rates", "payment-terms"} {
		if resource := master.Named(slug); active.Can(resource.Manage, access.AuditView) {
			items = append(items, menuItem{resource.Name, "/master/" + slug})
		}
	}

	return items
}

func workplace(active *access.Active) inertia.Props {
	companies := make([]inertia.Props, len(active.Companies))
	for i, company := range active.Companies {
		companies[i] = inertia.Props{"id": company.ID, "name": company.Name}
	}
	branches := make([]inertia.Props, len(active.Branches))
	for i, branch := range active.Branches {
		branches[i] = inertia.Props{"id": branch.ID, "name": branch.Name}
	}

	return inertia.Props{
		"company": active.Company.ID, "companyName": active.Company.Name, "companies": companies,
		"branch": active.BranchID(), "branches": branches, "allBranches": active.AllBranches,
	}
}
