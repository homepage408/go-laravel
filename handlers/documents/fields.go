package documents

import (
	"context"
	"slices"

	"go.laravel.com/db"

	"app/access"
	"app/actions"
	"app/table"
)

type Field = table.Field

var labels = map[string]Field{
	"doc_date":               {Label: "Tanggal", Type: "date", Required: true},
	"due_date":               {Label: "Jatuh tempo", Type: "date", Hint: "Kosongkan untuk mengikuti termin."},
	"branch_id":              {Label: "Cabang", Type: "select"},
	"customer_id":            {Label: "Pelanggan", Type: "select", Required: true},
	"vendor_id":              {Label: "Vendor", Type: "select", Required: true},
	"warehouse_id":           {Label: "Gudang", Type: "select", Required: true},
	"to_warehouse_id":        {Label: "Gudang tujuan", Type: "select", Required: true},
	"bank_account_id":        {Label: "Kas atau bank", Type: "select", Required: true},
	"to_bank_account_id":     {Label: "Rekening tujuan", Type: "select", Required: true},
	"vendor_bank_account_id": {Label: "Rekening vendor", Type: "select", Hint: "Hanya rekening yang sudah disetujui."},
	"advance_tax_code_id":    {Label: "PPN uang muka", Type: "select", Hint: "Dipakai jika uangnya melebihi alokasi dan ada faktur pajak uang muka."},
	"reference":              {Label: "Nomor referensi", Type: "text"},
	"tax_invoice_no":         {Label: "Nomor faktur pajak", Type: "text"},
	"withholding_no":         {Label: "Nomor bukti potong", Type: "text"},
	"variant":                {Label: "Jenis", Type: "select", Required: true},
	"total":                  {Label: "Jumlah uang", Type: "money", Hint: "Kosongkan untuk mengikuti alokasi. Kelebihannya menjadi uang muka."},
	"notes":                  {Label: "Catatan", Type: "textarea"},

	"product_id":          {Label: "Produk", Type: "select", Required: true},
	"account_id":          {Label: "Akun", Type: "select", Required: true},
	"description":         {Label: "Keterangan", Type: "text"},
	"uom_id":              {Label: "Satuan", Type: "select"},
	"qty":                 {Label: "Jumlah", Type: "qty", Required: true},
	"damaged_qty":         {Label: "Rusak", Type: "qty"},
	"counted_qty":         {Label: "Hasil hitung", Type: "qty", Required: true},
	"unit_price":          {Label: "Harga", Type: "money"},
	"discount_percent":    {Label: "Diskon %", Type: "percent"},
	"tax_code_id":         {Label: "Pajak", Type: "select"},
	"withholding_code_id": {Label: "PPh dipotong", Type: "select"},
	"amount":              {Label: "Alokasi", Type: "money"},
	"withheld":            {Label: "Dipotong PPh", Type: "money"},
	"debit":               {Label: "Debit", Type: "money"},
	"credit":              {Label: "Kredit", Type: "money"},
}

// adjustments holds what a kind calls a field differently.
var adjustments = map[string]map[string]Field{
	"purchase_request": {
		"due_date":   {Label: "Dibutuhkan tanggal", Type: "date"},
		"unit_price": {Label: "Perkiraan harga", Type: "money"},
	},
	"purchase_order": {"due_date": {Label: "Perkiraan tiba", Type: "date"}},
	"sales_order":    {"due_date": {Label: "Dikirim paling lambat", Type: "date"}, "reference": {Label: "Nomor PO pelanggan", Type: "text"}},
	"quotation":      {"due_date": {Label: "Berlaku sampai", Type: "date"}},
	"vendor_bill":    {"reference": {Label: "Nomor tagihan vendor", Type: "text", Required: true}},
	"expense_bill":   {"reference": {Label: "Nomor tagihan vendor", Type: "text", Required: true}},
	"goods_receipt":  {"reference": {Label: "Nomor surat jalan vendor", Type: "text"}},
	"stock_transfer": {"warehouse_id": {Label: "Gudang asal", Type: "select", Required: true}},
	"transfer_receipt": {
		"qty":         {Label: "Diterima baik", Type: "qty"},
		"damaged_qty": {Label: "Hilang atau rusak", Type: "qty"},
	},
	"sales_return": {"qty": {Label: "Kembali baik", Type: "qty"}},
	"stock_adjustment": {
		"qty":        {Label: "Jumlah (+/-)", Type: "qty", Required: true},
		"unit_price": {Label: "Harga satuan masuk", Type: "money"},
		"notes":      {Label: "Alasan", Type: "textarea", Required: true},
	},
	"bank_transfer": {
		"bank_account_id": {Label: "Rekening asal", Type: "select", Required: true},
		"total":           {Label: "Jumlah", Type: "money", Required: true},
	},
	"customer_invoice": {"account_id": {Label: "Atau akun", Type: "select"}, "product_id": {Label: "Jasa", Type: "select"}},
	"journal":          {"notes": {Label: "Keterangan", Type: "textarea", Required: true}},
}

func fieldOf(kind, name string) Field {
	field := labels[name]
	if adjusted, ok := adjustments[kind][name]; ok {
		field = adjusted
	}
	field.Name = name

	return field
}

func headerFields(ctx context.Context, kind *actions.Kind, vendorID *int64) ([]Field, error) {
	names := append([]string{"doc_date"}, kind.Header...)
	if !slices.Contains(names, "notes") {
		names = append(names, "notes")
	}

	var fields []Field
	for _, name := range names {
		// Settlements pick their party first, because the open bills depend on it.
		if (name == "vendor_id" || name == "customer_id") && len(kind.Targets) > 0 {
			continue
		}
		if name == "branch_id" && access.From(ctx).Branch != nil {
			continue
		}

		field := fieldOf(kind.Slug, name)
		if field.Type == "select" {
			var err error
			if field.Options, err = options(ctx, name, kind.Slug, vendorID); err != nil {
				return nil, err
			}
		}
		fields = append(fields, field)
	}

	return fields, nil
}

func lineFields(ctx context.Context, kind *actions.Kind) ([]Field, error) {
	hidden := actions.HidesCost(ctx, kind.Slug)

	fields := []Field{}
	for _, name := range kind.Lines {
		if name == "target_id" || (hidden && name == "unit_price") {
			continue
		}
		field := fieldOf(kind.Slug, name)
		if field.Type == "select" {
			var err error
			if field.Options, err = options(ctx, name, kind.Slug, nil); err != nil {
				return nil, err
			}
		}
		fields = append(fields, field)
	}

	return fields, nil
}

func options(ctx context.Context, name, kind string, vendorID *int64) ([]table.Row, error) {
	company := access.From(ctx).Company.ID
	named := func(source string) ([]table.Row, error) {
		return table.Query(ctx, `SELECT id AS value, code || ' - ' || name AS label FROM `+source+` WHERE company_id = ? AND is_active ORDER BY name`, company)
	}

	switch name {
	case "branch_id":
		return named("branches")
	case "customer_id":
		return named("customers")
	case "vendor_id":
		return named("vendors")
	case "warehouse_id", "to_warehouse_id":
		return named("warehouses")
	case "bank_account_id", "to_bank_account_id":
		return named("bank_accounts")
	case "variant":
		return []table.Row{{"value": "correction", "label": "Koreksi"}, {"value": "opening", "label": "Saldo awal"}}, nil
	case "vendor_bank_account_id":
		return table.Query(ctx, `
			SELECT id AS value, bank_name || ' ' || account_number || ' - ' || account_name AS label FROM vendor_bank_accounts
			WHERE company_id = ? AND vendor_id = ? AND status = 'active'
		`, company, vendorID)
	case "account_id":
		return table.Query(ctx, `
			SELECT id AS value, code || ' - ' || name AS label FROM chart_of_accounts
			WHERE company_id = ? AND is_active AND NOT is_group AND NOT is_control ORDER BY code
		`, company)
	case "tax_code_id", "advance_tax_code_id", "withholding_code_id":
		taxKind := "vat"
		if name == "withholding_code_id" {
			taxKind = "withholding"
		}

		return table.Query(ctx, `
			SELECT id AS value, name AS label FROM tax_codes WHERE company_id = ? AND kind = ? AND is_active ORDER BY code
		`, company, taxKind)
	case "uom_id":
		return table.Query(ctx, `SELECT id AS value, code AS label FROM uoms WHERE company_id = ? ORDER BY code`, company)
	case "product_id":
		return productOptions(ctx, kind)
	}

	return nil, nil
}

// productOptions also carries what a line starts with: units, price, and tax.
func productOptions(ctx context.Context, kind string) ([]table.Row, error) {
	price, tax := "NULL::text", "purchase_tax_code_id"
	switch kind {
	case "quotation", "sales_order", "customer_invoice":
		price, tax = "selling_price::text", "sales_tax_code_id"
	case "purchase_request", "purchase_order", "stock_adjustment":
		if access.From(ctx).Can(access.CostView) {
			price = "standard_cost::text"
		}
	}
	productType := "goods"
	if kind == "customer_invoice" {
		productType = "service"
	}

	return table.Query(ctx, `
		SELECT id AS value, sku || ' - ' || name AS label, barcode, uom_id, `+price+` AS unit_price, `+tax+` AS tax_code_id,
			ARRAY(SELECT uom_id FROM uom_conversions WHERE product_id = products.id) AS other_uoms
		FROM products WHERE company_id = ? AND type = ? AND is_active ORDER BY name
	`, access.From(ctx).Company.ID, productType)
}

// names looks up the label of every ID that a set of documents mentions.
func names(ctx context.Context, source, column string, ids []*int64) (map[int64]string, error) {
	found := map[int64]string{}
	var wanted []int64
	for _, id := range ids {
		if id != nil {
			wanted = append(wanted, *id)
		}
	}
	if len(wanted) == 0 {
		return found, nil
	}

	rows, err := db.Select[struct {
		ID    int64
		Label string
	}](ctx, `SELECT id, `+column+` AS label FROM `+source+` WHERE id IN (?)`, db.In(wanted))
	for _, row := range rows {
		found[row.ID] = row.Label
	}

	return found, err
}
