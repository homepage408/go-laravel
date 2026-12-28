// Package reports builds every report as a table, for the screen, Excel, and PDF alike.
package reports

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/access"
	"app/actions"
	"app/table"
)

type Params struct {
	From        *date.Date `json:"from"`
	To          *date.Date `json:"to"`
	ProductID   int64      `json:"product_id"`
	WarehouseID int64      `json:"warehouse_id"`
	AccountID   int64      `json:"account_id"`
	Group       string     `json:"group"`
	Days        int        `json:"days"`
}

type Result struct {
	table.Table
	// Notes explain figures that need it, such as a total that must match another report.
	Notes []string `json:"notes"`
}

type Report struct {
	Slug        string
	Name        string
	Section     string
	Description string
	Permission  string
	// Filters lists the inputs: "from", "to", "product_id", "warehouse_id", "account_id", "group", "days".
	Filters []string
	// Groups are the choices of the "group" filter. The first one is the default.
	Groups []table.Row
	// Requires names a filter without a default.
	Requires string
	build    func(ctx context.Context, params Params) (Result, error)
}

func choice(value, label string) table.Row { return table.Row{"value": value, "label": label} }

var All = []*Report{
	{
		Slug: "stock-card", Name: "Kartu stok", Section: "Stok", Permission: access.ReportStock, Filters: []string{"product_id", "warehouse_id", "from", "to"},
		Requires: "product_id", Description: "Semua barang masuk dan keluar satu produk, dengan saldo berjalan.", build: stockCard,
	},
	{
		Slug: "stock-value", Name: "Nilai stok", Section: "Stok", Permission: access.ReportStock, Filters: []string{"warehouse_id", "to"},
		Description: "Jumlah dan nilai stok per tanggal.", build: stockValue,
	},
	{
		Slug: "slow-moving", Name: "Stok lambat bergerak", Section: "Stok", Permission: access.ReportStock, Filters: []string{"warehouse_id", "days"},
		Description: "Barang yang masih ada, tetapi lama tidak keluar.", build: slowMoving,
	},
	{
		Slug: "purchases", Name: "Pembelian", Section: "Transaksi", Permission: access.ReportPurchase, Filters: []string{"from", "to", "group"},
		Groups:      []table.Row{choice("vendor", "Per vendor"), choice("product", "Per produk"), choice("month", "Per bulan")},
		Description: "Tagihan vendor dikurangi retur, sebelum PPN.", build: purchases,
	},
	{
		Slug: "sales", Name: "Penjualan", Section: "Transaksi", Permission: access.ReportSales, Filters: []string{"from", "to", "group"},
		Groups:      []table.Row{choice("customer", "Per pelanggan"), choice("product", "Per produk"), choice("month", "Per bulan")},
		Description: "Faktur penjualan dikurangi retur, sebelum PPN.", build: sales,
	},
	{
		Slug: "receivables", Name: "Umur piutang", Section: "Transaksi", Permission: access.ReportSales, Filters: []string{"to"},
		Description: "Faktur yang belum dibayar, dikelompokkan menurut lama lewat jatuh tempo.", build: receivables,
	},
	{
		Slug: "payables", Name: "Umur utang", Section: "Transaksi", Permission: access.ReportPurchase, Filters: []string{"to"},
		Description: "Tagihan yang belum dibayar, dikelompokkan menurut lama lewat jatuh tempo.", build: payables,
	},
	{
		Slug: "trial-balance", Name: "Neraca saldo", Section: "Keuangan", Permission: access.ReportFinance, Filters: []string{"from", "to"},
		Description: "Saldo awal, mutasi, dan saldo akhir setiap akun.", build: trialBalance,
	},
	{
		Slug: "general-ledger", Name: "Buku besar", Section: "Keuangan", Permission: access.ReportFinance, Filters: []string{"account_id", "from", "to"},
		Requires: "account_id", Description: "Semua jurnal satu akun, dengan tautan ke dokumennya.", build: generalLedger,
	},
	{
		Slug: "balance-sheet", Name: "Neraca", Section: "Keuangan", Permission: access.ReportFinance, Filters: []string{"to"},
		Description: "Aset, kewajiban, dan ekuitas per tanggal.", build: balanceSheet,
	},
	{
		Slug: "profit-loss", Name: "Laba rugi", Section: "Keuangan", Permission: access.ReportFinance, Filters: []string{"from", "to"},
		Description: "Pendapatan dan beban dalam satu rentang tanggal.", build: profitLoss,
	},
	{
		Slug: "cash-flow", Name: "Arus kas", Section: "Keuangan", Permission: access.ReportFinance, Filters: []string{"from", "to"},
		Description: "Uang masuk dan keluar menurut kegiatannya, metode langsung.", build: cashFlow,
	},
	{
		Slug: "vat", Name: "PPN", Section: "Pajak", Permission: access.ReportFinance, Filters: []string{"from", "to"},
		Description: "PPN keluaran dan masukan per dokumen, dengan nomor faktur pajaknya.", build: vat,
	},
	{
		Slug: "withholding", Name: "PPh dipotong", Section: "Pajak", Permission: access.ReportFinance, Filters: []string{"from", "to"},
		Description: "PPh yang dipotong dari vendor dan yang dipotong pelanggan.", build: withholding,
	},
	{
		Slug: "reconciliation", Name: "Rekonsiliasi", Section: "Keuangan", Permission: access.ReportFinance,
		Description: "Mencocokkan buku besar dengan catatan stok, piutang, dan utang.", build: reconciliation,
	},
}

func Named(slug string) *Report {
	index := slices.IndexFunc(All, func(report *Report) bool { return report.Slug == slug })
	if index < 0 {
		return nil
	}

	return All[index]
}

// Defaults fills in the filters that the user left empty: this month, up to today.
func (r *Report) Defaults(ctx context.Context, params Params) Params {
	today := actions.Today(ctx)
	if params.To == nil {
		params.To = &today
	}
	if params.From == nil {
		params.From = new(actions.PeriodStart(*params.To))
	}
	if params.Days <= 0 || params.Days > 3650 {
		params.Days = 90
	}
	if len(r.Groups) > 0 && !slices.ContainsFunc(r.Groups, func(group table.Row) bool { return group["value"] == params.Group }) {
		params.Group = r.Groups[0].Text("value")
	}

	return params
}

// Ready reports whether the required filter is set.
func (r *Report) Ready(params Params) bool {
	return (r.Requires != "product_id" || params.ProductID != 0) && (r.Requires != "account_id" || params.AccountID != 0)
}

func (r *Report) Build(ctx context.Context, params Params) (Result, error) {
	return r.build(ctx, r.Defaults(ctx, params))
}

func company(ctx context.Context) int64 { return access.From(ctx).Company.ID }
func branch(ctx context.Context) *int64 { return access.From(ctx).BranchID() }
func seesCost(ctx context.Context) bool { return access.From(ctx).Can(access.CostView) }

func col(key, label, kind string) table.Column {
	return table.Column{Key: key, Label: label, Type: kind}
}

func extra(key, label, kind string) table.Column {
	return table.Column{Key: key, Label: label, Type: kind, Secondary: true}
}

func heading(key, label string) table.Row { return table.Row{key: label, "strong": true} }

// linkDocuments points rows with a kind and document ID at their document.
func linkDocuments(ctx context.Context, rows []table.Row) {
	for _, row := range rows {
		kind := row.Text("kind")
		if row["document_id"] != nil && kind != "" && access.From(ctx).Can(access.View(kind)) {
			row["href"] = "/documents/" + kind + "/" + text(row["document_id"])
		}
		if named := actions.KindNamed(kind); named != nil {
			row["kind_name"] = named.Name
		}
	}
}

func dayBefore(day date.Date) date.Date {
	return date.Of(time.Date(day.Year, day.Month, day.Day-1, 0, 0, 0, 0, time.UTC))
}

func reconciliation(ctx context.Context, _ Params) (Result, error) {
	checks, err := actions.Reconcile(ctx)
	if err != nil {
		return Result{}, err
	}

	result := Result{Table: table.Table{Columns: []table.Column{
		col("name", "Pemeriksaan", table.Text), extra("records", "Catatan", table.Money), extra("ledger", "Buku besar", table.Money), col("difference", "Selisih", table.Money),
	}}}
	for i, check := range checks {
		result.Rows = append(result.Rows, table.Row{
			"id": i + 1, "name": check.Name, "records": check.Records, "ledger": check.Ledger, "difference": check.Difference, "strong": !check.Difference.IsZero(),
		})
	}
	if count := actions.Differences(checks); count > 0 {
		result.Notes = []string{"Ada selisih. Cari jurnal manual di akun kontrol, atau perubahan pemetaan akun."}
	} else {
		result.Notes = []string{"Semua cocok. Selisih harus selalu nol."}
	}

	return result, nil
}

func amount(value int64) numeric.Decimal { return numeric.FromInt(value) }
