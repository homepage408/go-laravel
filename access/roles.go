package access

import "slices"

// Permissions that aren't tied to one kind of document. Documents use View and Manage.
const (
	MasterView      = "master.view"
	ProductManage   = "product.manage"
	CustomerManage  = "customer.manage"
	CreditManage    = "customer.credit"
	VendorManage    = "vendor.manage"
	VendorBank      = "vendor.approve_bank"
	WarehouseManage = "warehouse.manage"
	StockView       = "stock.view"
	CostView        = "stock.view_cost"
	ReportStock     = "report.stock"
	ReportPurchase  = "report.purchase"
	ReportSales     = "report.sales"
	ReportFinance   = "report.finance"
	FinanceSetup    = "finance.setup"
	PeriodManage    = "period.manage"
	BankReconcile   = "bank.reconcile"
	TaxExport       = "tax.export"
	CompanyManage   = "company.manage"
	ApprovalManage  = "approval.manage"
	UserManage      = "user.manage"
	AuditView       = "audit.view"
)

// Kinds lists every kind of document that has its own permissions.
var Kinds = []string{
	"purchase_request", "purchase_order", "goods_receipt", "purchase_return", "vendor_bill", "expense_bill",
	"vendor_payment", "vendor_advance", "vendor_refund",
	"quotation", "sales_order", "delivery_order", "sales_return", "customer_invoice",
	"customer_receipt", "customer_advance", "customer_refund",
	"stock_adjustment", "stock_transfer", "transfer_receipt", "stock_count",
	"journal", "bank_transfer",
}

func View(kind string) string   { return kind + ".view" }
func Manage(kind string) string { return kind + ".manage" }

type Role struct {
	Slug        string
	Name        string
	Description string
	Permissions []string
	// Approves reports whether approval rules can name this role.
	Approves bool
}

func views(kinds ...string) []string {
	permissions := make([]string, 0, len(kinds))
	for _, kind := range kinds {
		permissions = append(permissions, View(kind))
	}

	return permissions
}

func manages(kinds ...string) []string {
	permissions := views(kinds...)
	for _, kind := range kinds {
		permissions = append(permissions, Manage(kind))
	}

	return permissions
}

var reports = []string{ReportStock, ReportPurchase, ReportSales, ReportFinance}

// Roles holds what every role may do. Approving is separate: approval rules name the role that decides.
var Roles = []Role{
	{
		Slug: "super-admin", Name: "Super Admin",
		Description: "Mengatur perusahaan, cabang, pengguna, dan aturan persetujuan. Tidak memposting transaksi.",
		Permissions: []string{MasterView, WarehouseManage, CompanyManage, ApprovalManage, UserManage, AuditView},
	},
	{
		Slug: "purchasing-staff", Name: "Staf Pembelian",
		Description: "Membuat permintaan dan pesanan pembelian, serta mengelola vendor dan produk.",
		Permissions: slices.Concat(
			[]string{MasterView, ProductManage, VendorManage, StockView, CostView, ReportStock, ReportPurchase},
			manages("purchase_request", "purchase_order", "purchase_return"),
			views("goods_receipt", "vendor_bill"),
		),
	},
	{
		Slug: "purchasing-manager", Name: "Manajer Pembelian", Approves: true,
		Description: "Menyetujui permintaan, pesanan, dan tagihan yang tertahan.",
		Permissions: slices.Concat(
			[]string{MasterView, VendorManage, StockView, CostView, ReportStock, ReportPurchase},
			manages("purchase_request"),
			views("purchase_order", "purchase_return", "goods_receipt", "vendor_bill"),
		),
	},
	{
		Slug: "warehouse", Name: "Staf Gudang",
		Description: "Menerima, mengirim, memindahkan, dan menghitung barang. Tidak melihat harga.",
		Permissions: slices.Concat(
			[]string{MasterView, StockView, ReportStock},
			manages("purchase_request", "goods_receipt", "delivery_order", "purchase_return", "sales_return",
				"stock_transfer", "transfer_receipt", "stock_count", "stock_adjustment"),
		),
	},
	{
		Slug: "sales", Name: "Staf Penjualan",
		Description: "Membuat penawaran dan pesanan penjualan, serta mengelola pelanggan.",
		Permissions: slices.Concat(
			[]string{MasterView, CustomerManage, StockView, ReportSales},
			manages("quotation", "sales_order"),
			views("delivery_order", "customer_invoice", "sales_return"),
		),
	},
	{
		Slug: "sales-manager", Name: "Manajer Penjualan", Approves: true,
		Description: "Mengatur limit kredit serta menyetujui diskon, pesanan tertahan, dan retur.",
		Permissions: slices.Concat(
			[]string{MasterView, CustomerManage, CreditManage, StockView, ReportSales},
			views("quotation", "sales_order", "delivery_order", "customer_invoice", "sales_return"),
		),
	},
	{
		Slug: "finance", Name: "Staf Keuangan",
		Description: "Mencatat tagihan, faktur, pembayaran, dan penerimaan uang.",
		Permissions: slices.Concat(
			[]string{MasterView, StockView, CostView, VendorBank, ReportPurchase, ReportSales, ReportFinance},
			manages("vendor_bill", "expense_bill", "vendor_payment", "vendor_advance", "vendor_refund",
				"customer_invoice", "customer_receipt", "customer_advance", "customer_refund", "bank_transfer", "stock_adjustment"),
			views("purchase_order", "goods_receipt", "purchase_return", "sales_order", "delivery_order", "sales_return"),
		),
	},
	{
		Slug: "accountant", Name: "Akuntan", Approves: true,
		Description: "Mengelola jurnal, pajak, rekonsiliasi, dan tutup buku. Menyetujui pembayaran.",
		Permissions: slices.Concat(
			[]string{MasterView, StockView, CostView, FinanceSetup, PeriodManage, BankReconcile, TaxExport},
			reports, views(Kinds...), []string{Manage("journal")},
		),
	},
	{
		Slug: "executive", Name: "Manajemen", Approves: true,
		Description: "Membaca laporan dan menyetujui transaksi bernilai besar.",
		Permissions: slices.Concat([]string{MasterView, StockView, CostView, VendorBank}, reports, views(Kinds...)),
	},
	{
		Slug: "auditor", Name: "Auditor",
		Description: "Membaca semua dokumen, laporan, dan jejak audit.",
		Permissions: slices.Concat([]string{MasterView, StockView, CostView, AuditView}, reports, views(Kinds...)),
	},
}

func RoleNamed(slug string) (Role, bool) {
	index := slices.IndexFunc(Roles, func(role Role) bool { return role.Slug == slug })
	if index < 0 {
		return Role{}, false
	}

	return Roles[index], true
}

// conflicts pairs roles that one person shouldn't hold together, with the risk of doing so.
var conflicts = []struct{ a, b, risk string }{
	{"purchasing-staff", "accountant", "mengubah vendor sekaligus menyetujui pembayarannya"},
	{"purchasing-manager", "accountant", "mengubah vendor sekaligus menyetujui pembayarannya"},
	{"purchasing-staff", "warehouse", "membuat pesanan pembelian sekaligus menerima barangnya"},
	{"finance", "accountant", "mencatat tagihan sekaligus menyetujui pembayarannya"},
	{"sales", "sales-manager", "mengubah limit kredit sekaligus membuat pesanan penjualan"},
	{"warehouse", "sales-manager", "membuat nota kredit sekaligus menyetujuinya"},
	{"warehouse", "finance", "membuat nota kredit sekaligus mencatat penerimaan uang"},
	{"warehouse", "accountant", "menghitung opname sekaligus menyetujui selisihnya"},
	{"super-admin", "purchasing-manager", "mengatur hak akses sekaligus menyetujui transaksi"},
	{"super-admin", "sales-manager", "mengatur hak akses sekaligus menyetujui transaksi"},
	{"super-admin", "accountant", "mengatur hak akses sekaligus menyetujui transaksi"},
	{"super-admin", "executive", "mengatur hak akses sekaligus menyetujui transaksi"},
}

// Conflicts lists the separation-of-duties rules that holding all of these roles breaks.
func Conflicts(roles []string) []string {
	var broken []string
	for _, conflict := range conflicts {
		if slices.Contains(roles, conflict.a) && slices.Contains(roles, conflict.b) && !slices.Contains(broken, conflict.risk) {
			broken = append(broken, conflict.risk)
		}
	}

	return broken
}
