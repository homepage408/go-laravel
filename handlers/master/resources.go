package master

import (
	"context"
	"regexp"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/access"
	"app/actions"
	"app/table"
)

var (
	npwp  = regexp.MustCompile(`^\d{16}$`)
	nitku = regexp.MustCompile(`^\d{22}$`)
	email = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
)

func input(name, label, kind string, max int) Field {
	return Field{Field: table.Field{Name: name, Label: label, Type: kind}, Max: max}
}

func (f Field) required() Field               { f.Required = true; return f }
func (f Field) hint(text string) Field        { f.Hint = text; return f }
func (f Field) starts(value any) Field        { f.Default = value; return f }
func (f Field) needs(permission string) Field { f.Needs = permission; return f }
func (f Field) fixed(query string) Field      { f.Fixed = query; return f }
func (f Field) atLeast(value string) Field    { f.Min = numeric.MustParse(value); return f }

func (f Field) matching(pattern *regexp.Regexp, message string) Field {
	f.Pattern, f.Invalid = pattern, message

	return f
}

func choice(name, label string, source func(ctx context.Context) ([]table.Row, error)) Field {
	return Field{Field: table.Field{Name: name, Label: label, Type: "select"}, Source: source}
}

func among(name, label string, options ...table.Row) Field {
	return Field{Field: table.Field{Name: name, Label: label, Type: "select", Options: options}}
}

func option(value, label string) table.Row { return table.Row{"value": value, "label": label} }

func active() Field {
	return Field{Field: table.Field{Name: "is_active", Label: "Aktif", Type: "bool", Default: true}}
}

// from lists active records of the company as options.
func from(source, label, condition string) func(ctx context.Context) ([]table.Row, error) {
	return func(ctx context.Context) ([]table.Row, error) {
		return table.Query(ctx, `
			SELECT id AS value, `+label+` AS label FROM `+source+` WHERE company_id = ? AND `+condition+` ORDER BY 2
		`, access.From(ctx).Company.ID)
	}
}

const codeAndName = "code || ' - ' || name"

func partnerFields() []Field {
	return []Field{
		input("code", "Kode", "code", 50).required(),
		input("name", "Nama", "text", 255).required(),
		input("contact_name", "Nama kontak", "text", 255),
		input("email", "Email", "text", 255).matching(email, "Email tidak valid."),
		input("phone", "Telepon", "text", 30),
		input("address", "Alamat", "textarea", 500),
		input("tax_id", "NPWP", "text", 16).matching(npwp, "NPWP harus 16 angka.").hint("16 angka. Untuk perorangan, pakai NIK."),
		input("nitku", "NITKU", "text", 22).matching(nitku, "NITKU harus 22 angka.").hint("Kosongkan untuk memakai NPWP diikuti 000000."),
		choice("payment_term_id", "Termin pembayaran", from("payment_terms", "name", "is_active")),
	}
}

var statusColumn = table.Column{Key: "is_active", Label: "Aktif", Type: table.Bool, Secondary: true}

const productUsed = `SELECT EXISTS (SELECT 1 FROM document_lines WHERE product_id = ?)`
const accountUsed = `SELECT EXISTS (SELECT 1 FROM journal_lines WHERE account_id = ?)`

var Resources = []*Resource{
	{
		Slug: "products", Name: "Produk", Singular: "Produk", Table: "products", View: access.MasterView, Manage: access.ProductManage, Importable: true,
		Fields: []Field{
			input("sku", "SKU", "code", 50).required(),
			input("name", "Nama", "text", 255).required(),
			input("barcode", "Barcode", "text", 50),
			among("type", "Jenis", option("goods", "Barang"), option("service", "Jasa")).required().starts("goods").fixed(productUsed),
			choice("product_category_id", "Kategori", from("product_categories", codeAndName, "is_active")),
			choice("uom_id", "Satuan dasar", from("uoms", codeAndName, "is_active")).required().fixed(productUsed),
			input("selling_price", "Harga jual", "money", 0).starts("0"),
			input("standard_cost", "Harga beli acuan", "money", 0).starts("0").needs(access.CostView),
			choice("sales_tax_code_id", "Pajak penjualan", from("tax_codes", "name", "kind = 'vat' AND is_active")),
			choice("purchase_tax_code_id", "Pajak pembelian", from("tax_codes", "name", "kind = 'vat' AND is_active")),
			input("description", "Keterangan", "textarea", 255),
			active(),
		},
		Columns: []table.Column{
			{Key: "sku", Label: "SKU", Type: table.Code}, {Key: "name", Label: "Nama", Type: table.Text},
			{Key: "category", Label: "Kategori", Type: table.Text, Secondary: true}, {Key: "uom", Label: "Satuan", Type: table.Text, Secondary: true},
			{Key: "standard_cost", Label: "Harga beli acuan", Type: table.Money, Secondary: true},
			{Key: "selling_price", Label: "Harga jual", Type: table.Money}, statusColumn,
		},
		Needs: map[string]string{"standard_cost": access.CostView},
		List: `SELECT record.id, record.sku, record.name, product_categories.name AS category, uoms.code AS uom,
				record.standard_cost, record.selling_price, record.is_active
			FROM products AS record JOIN uoms ON uoms.id = record.uom_id
			LEFT JOIN product_categories ON product_categories.id = record.product_category_id`,
		Search: []string{"record.sku", "record.name", "record.barcode"}, Order: "listed.name",
	},
	{
		Slug: "categories", Name: "Kategori produk", Singular: "Kategori", Table: "product_categories", View: access.MasterView, Manage: access.ProductManage,
		Fields: []Field{
			input("code", "Kode", "code", 50).required(), input("name", "Nama", "text", 255).required(), input("description", "Keterangan", "textarea", 255), active(),
		},
		Columns: []table.Column{{Key: "code", Label: "Kode", Type: table.Code}, {Key: "name", Label: "Nama", Type: table.Text}, statusColumn},
		List:    `SELECT record.id, record.code, record.name, record.is_active FROM product_categories AS record`,
		Search:  []string{"record.code", "record.name"}, Order: "listed.name",
	},
	{
		Slug: "units", Name: "Satuan", Singular: "Satuan", Table: "uoms", View: access.MasterView, Manage: access.ProductManage,
		Fields: []Field{
			input("code", "Kode", "code", 20).required(), input("name", "Nama", "text", 100).required(),
			input("coretax_code", "Kode Coretax", "code", 10).hint("Dipakai saat mengekspor faktur pajak, misalnya UM.0021 untuk pieces."), active(),
		},
		Columns: []table.Column{
			{Key: "code", Label: "Kode", Type: table.Code}, {Key: "name", Label: "Nama", Type: table.Text},
			{Key: "coretax_code", Label: "Kode Coretax", Type: table.Code, Secondary: true}, statusColumn,
		},
		List:   `SELECT record.id, record.code, record.name, record.coretax_code, record.is_active FROM uoms AS record`,
		Search: []string{"record.code", "record.name"}, Order: "listed.code",
	},
	{
		Slug: "conversions", Name: "Konversi satuan", Singular: "Konversi", Table: "uom_conversions", View: access.MasterView, Manage: access.ProductManage,
		Hint: "Supaya produk dapat dibeli per boks dan dijual per pieces. Isi berapa satuan dasar di dalam satu satuan lain.",
		Fields: []Field{
			choice("product_id", "Produk", from("products", "sku || ' - ' || name", "type = 'goods' AND is_active")).required(),
			choice("uom_id", "Satuan", from("uoms", codeAndName, "is_active")).required(),
			input("factor", "Isi dalam satuan dasar", "qty", 0).required().atLeast("0.0001"),
		},
		Columns: []table.Column{
			{Key: "product", Label: "Produk", Type: table.Text}, {Key: "uom", Label: "1 satuan", Type: table.Code},
			{Key: "factor", Label: "Isi", Type: table.Qty}, {Key: "base", Label: "Satuan dasar", Type: table.Code},
		},
		List: `SELECT record.id, products.name AS product, uoms.code AS uom, record.factor, base.code AS base
			FROM uom_conversions AS record JOIN products ON products.id = record.product_id
			JOIN uoms ON uoms.id = record.uom_id JOIN uoms AS base ON base.id = products.uom_id`,
		Search: []string{"products.name", "products.sku"}, Order: "listed.product",
		Check: func(ctx context.Context, _ int64, values Values) error {
			same, err := db.SelectOne[bool](ctx, `SELECT EXISTS (SELECT 1 FROM products WHERE id = ? AND uom_id = ?)`, values["product_id"], values["uom_id"])
			if err == nil && same {
				return problem("uom_id", "Ini sudah satuan dasar produknya.")
			}

			return err
		},
	},
	{
		Slug: "warehouses", Name: "Gudang", Singular: "Gudang", Table: "warehouses", View: access.MasterView, Manage: access.WarehouseManage,
		Fields: []Field{
			input("code", "Kode", "code", 50).required(), input("name", "Nama", "text", 255).required(),
			choice("branch_id", "Cabang", from("branches", codeAndName, "is_active")), input("address", "Alamat", "textarea", 500), active(),
		},
		Columns: []table.Column{
			{Key: "code", Label: "Kode", Type: table.Code}, {Key: "name", Label: "Nama", Type: table.Text},
			{Key: "branch", Label: "Cabang", Type: table.Text, Secondary: true}, {Key: "address", Label: "Alamat", Type: table.Text, Secondary: true}, statusColumn,
		},
		List: `SELECT record.id, record.code, record.name, branches.name AS branch, record.address, record.is_active
			FROM warehouses AS record LEFT JOIN branches ON branches.id = record.branch_id`,
		Search: []string{"record.code", "record.name"}, Order: "listed.name",
	},
	{
		Slug: "customers", Name: "Pelanggan", Singular: "Pelanggan", Table: "customers", View: access.MasterView, Manage: access.CustomerManage, Importable: true,
		Fields: append(partnerFields(),
			input("credit_limit", "Limit kredit", "money", 0).starts("0").needs(access.CreditManage).
				hint("Pesanan yang membuat piutang melewati limit ini ditahan. Isi 0 untuk menahan semua pesanan."),
			active()),
		Columns: []table.Column{
			{Key: "code", Label: "Kode", Type: table.Code}, {Key: "name", Label: "Nama", Type: table.Text},
			{Key: "phone", Label: "Telepon", Type: table.Text, Secondary: true}, {Key: "term", Label: "Termin", Type: table.Text, Secondary: true},
			{Key: "credit_limit", Label: "Limit kredit", Type: table.Money, Secondary: true}, statusColumn,
		},
		List: `SELECT record.id, record.code, record.name, record.phone, payment_terms.name AS term, record.credit_limit, record.is_active
			FROM customers AS record LEFT JOIN payment_terms ON payment_terms.id = record.payment_term_id`,
		Search: []string{"record.code", "record.name", "record.phone", "record.email"}, Order: "listed.name",
	},
	{
		Slug: "vendors", Name: "Vendor", Singular: "Vendor", Table: "vendors", View: access.MasterView, Manage: access.VendorManage, Importable: true,
		Fields: append(partnerFields(), active()),
		Columns: []table.Column{
			{Key: "code", Label: "Kode", Type: table.Code}, {Key: "name", Label: "Nama", Type: table.Text},
			{Key: "phone", Label: "Telepon", Type: table.Text, Secondary: true}, {Key: "term", Label: "Termin", Type: table.Text, Secondary: true}, statusColumn,
		},
		List: `SELECT record.id, record.code, record.name, record.phone, payment_terms.name AS term, record.is_active
			FROM vendors AS record LEFT JOIN payment_terms ON payment_terms.id = record.payment_term_id`,
		Search: []string{"record.code", "record.name", "record.phone", "record.email"}, Order: "listed.name",
	},
	{
		Slug: "payment-terms", Name: "Termin pembayaran", Singular: "Termin", Table: "payment_terms", View: access.MasterView, Manage: access.FinanceSetup,
		Fields: []Field{
			input("code", "Kode", "code", 30).required(), input("name", "Nama", "text", 255).required(),
			input("days", "Jatuh tempo (hari)", "integer", 365).required(), active(),
		},
		Columns: []table.Column{
			{Key: "code", Label: "Kode", Type: table.Code}, {Key: "name", Label: "Nama", Type: table.Text}, {Key: "days", Label: "Hari", Type: table.Qty}, statusColumn,
		},
		List:  `SELECT record.id, record.code, record.name, record.days, record.is_active FROM payment_terms AS record`,
		Order: "listed.days",
	},
	{
		Slug: "accounts", Name: "Bagan akun", Singular: "Akun", Table: "chart_of_accounts", View: access.MasterView, Manage: access.FinanceSetup,
		Fields: []Field{
			input("code", "Kode", "code", 50).required(), input("name", "Nama", "text", 255).required(),
			among("account_type", "Kelompok", option("asset", "Aset"), option("liability", "Kewajiban"), option("equity", "Ekuitas"),
				option("revenue", "Pendapatan"), option("expense", "Beban")).required().fixed(accountUsed),
			among("cash_flow", "Arus kas", option("operating", "Operasi"), option("investing", "Investasi"), option("financing", "Pendanaan")).
				required().starts("operating").hint("Menentukan bagian di laporan arus kas."),
			input("is_control", "Akun kontrol", "bool", 0).hint("Hanya diisi oleh dokumen, tidak lewat jurnal manual."),
			input("is_cash", "Kas atau bank", "bool", 0).fixed(accountUsed), active(),
		},
		Columns: []table.Column{
			{Key: "code", Label: "Kode", Type: table.Code}, {Key: "name", Label: "Nama", Type: table.Text}, {Key: "type", Label: "Kelompok", Type: table.Text},
			{Key: "is_control", Label: "Kontrol", Type: table.Bool, Secondary: true}, {Key: "is_cash", Label: "Kas", Type: table.Bool, Secondary: true}, statusColumn,
		},
		List: `SELECT record.id, record.code, record.name, CASE record.account_type WHEN 'asset' THEN 'Aset' WHEN 'liability' THEN 'Kewajiban'
				WHEN 'equity' THEN 'Ekuitas' WHEN 'revenue' THEN 'Pendapatan' ELSE 'Beban' END AS type, record.is_control, record.is_cash, record.is_active
			FROM chart_of_accounts AS record`,
		Search: []string{"record.code", "record.name"}, Order: "listed.code",
		Check: func(ctx context.Context, id int64, values Values) error {
			mapped, err := db.SelectOne[bool](ctx, `SELECT EXISTS (SELECT 1 FROM account_mappings WHERE account_id = ?)`, id)
			if err == nil && mapped && values["is_active"] == false {
				return problem("is_active", "Akun ini masih dipakai di Pemetaan Akun.")
			}

			return err
		},
	},
	{
		Slug: "account-mappings", Name: "Pemetaan akun", Singular: "Pemetaan", Table: "account_mappings", View: access.MasterView, Manage: access.FinanceSetup,
		Hint: "Menentukan akun untuk jurnal otomatis. Tambahkan baris dengan kategori jika satu kategori produk memakai akun lain. Mengubah pemetaan tidak memindahkan saldo lama.",
		Fields: []Field{
			{Field: table.Field{Name: "purpose", Label: "Kegunaan", Type: "select", Required: true}, Source: func(context.Context) ([]table.Row, error) {
				rows := make([]table.Row, len(actions.Purposes))
				for i, purpose := range actions.Purposes {
					rows[i] = option(purpose.Slug, purpose.Name)
				}

				return rows, nil
			}},
			choice("product_category_id", "Khusus kategori", from("product_categories", codeAndName, "is_active")).hint("Kosongkan untuk semua kategori."),
			choice("account_id", "Akun", from("chart_of_accounts", codeAndName, "is_active AND NOT is_group")).required(),
		},
		Columns: []table.Column{
			{Key: "purpose_name", Label: "Kegunaan", Type: table.Text}, {Key: "category", Label: "Kategori", Type: table.Text, Secondary: true}, {Key: "account", Label: "Akun", Type: table.Text},
		},
		List: `SELECT record.id, ` + purposeNames() + ` AS purpose_name, product_categories.name AS category, chart_of_accounts.code || ' - ' || chart_of_accounts.name AS account
			FROM account_mappings AS record JOIN chart_of_accounts ON chart_of_accounts.id = record.account_id
			LEFT JOIN product_categories ON product_categories.id = record.product_category_id`,
		Order: "listed.account, listed.purpose_name",
		Check: checkMapping,
		Keep: func(ctx context.Context, id int64) error {
			general, err := db.SelectOne[bool](ctx, `SELECT product_category_id IS NULL FROM account_mappings WHERE id = ?`, id)
			if err == nil && general {
				return problem("delete", "Pemetaan umum wajib ada. Ubah akunnya saja.")
			}

			return err
		},
	},
	{
		Slug: "bank-accounts", Name: "Kas dan bank", Singular: "Rekening", Table: "bank_accounts", View: access.MasterView, Manage: access.FinanceSetup,
		Fields: []Field{
			input("code", "Kode", "code", 30).required(), input("name", "Nama", "text", 255).required(), input("account_number", "Nomor rekening", "text", 50),
			choice("account_id", "Akun", from("chart_of_accounts", codeAndName, "is_cash AND is_active AND NOT is_group")).required().
				hint("Satu akun hanya untuk satu rekening.").fixed(`SELECT EXISTS (SELECT 1 FROM documents WHERE ? IN (bank_account_id, to_bank_account_id))`),
			active(),
		},
		Columns: []table.Column{
			{Key: "code", Label: "Kode", Type: table.Code}, {Key: "name", Label: "Nama", Type: table.Text},
			{Key: "account_number", Label: "Nomor rekening", Type: table.Code, Secondary: true}, {Key: "account", Label: "Akun", Type: table.Text, Secondary: true}, statusColumn,
		},
		List: `SELECT record.id, record.code, record.name, record.account_number, chart_of_accounts.code || ' - ' || chart_of_accounts.name AS account, record.is_active
			FROM bank_accounts AS record JOIN chart_of_accounts ON chart_of_accounts.id = record.account_id`,
		Order: "listed.code",
		Check: func(ctx context.Context, id int64, values Values) error {
			taken, err := db.SelectOne[bool](ctx, `SELECT EXISTS (SELECT 1 FROM bank_accounts WHERE account_id = ? AND id <> ?)`, values["account_id"], id)
			if err == nil && taken {
				return problem("account_id", "Akun ini sudah dipakai rekening lain.")
			}

			return err
		},
	},
	{
		Slug: "tax-codes", Name: "Kode pajak", Singular: "Kode pajak", Table: "tax_codes", View: access.MasterView, Manage: access.FinanceSetup,
		Hint: "Tarifnya diatur di Tarif Pajak, supaya perubahan tarif tidak mengubah dokumen lama.",
		Fields: []Field{
			input("code", "Kode", "code", 30).required(), input("name", "Nama", "text", 255).required(),
			among("kind", "Jenis", option("vat", "PPN"), option("withholding", "PPh dipotong")).required().
				fixed(`SELECT EXISTS (SELECT 1 FROM document_lines WHERE ? IN (tax_code_id, withholding_code_id))`),
			input("coretax_code", "Kode transaksi Coretax", "text", 2).matching(regexp.MustCompile(`^\d{2}$`), "Kode transaksi harus dua angka.").
				hint("Misalnya 04 untuk DPP nilai lain, 01 untuk barang mewah."), active(),
		},
		Columns: []table.Column{
			{Key: "code", Label: "Kode", Type: table.Code}, {Key: "name", Label: "Nama", Type: table.Text},
			{Key: "kind_name", Label: "Jenis", Type: table.Text, Secondary: true}, {Key: "coretax_code", Label: "Kode Coretax", Type: table.Code, Secondary: true}, statusColumn,
		},
		List: `SELECT record.id, record.code, record.name, CASE record.kind WHEN 'vat' THEN 'PPN' ELSE 'PPh dipotong' END AS kind_name, record.coretax_code, record.is_active
			FROM tax_codes AS record`,
		Order: "listed.code",
	},
	{
		Slug: "tax-rates", Name: "Tarif pajak", Singular: "Tarif", Table: "tax_rates", View: access.MasterView, Manage: access.FinanceSetup,
		Hint: "Untuk tarif baru, isi tanggal akhir di tarif lama lalu tambahkan tarif baru. PPN 12% dengan DPP 11/12 berarti pembilang 11 dan penyebut 12.",
		Fields: []Field{
			choice("tax_code_id", "Kode pajak", from("tax_codes", codeAndName, "is_active")).required(),
			input("rate", "Tarif %", "percent", 0).required(),
			input("base_numerator", "Pembilang DPP", "integer", 1000).required().starts(int64(1)).atLeast("1"),
			input("base_denominator", "Penyebut DPP", "integer", 1000).required().starts(int64(1)).atLeast("1"),
			input("starts_on", "Berlaku mulai", "date", 0).required(), input("ends_on", "Berlaku sampai", "date", 0),
		},
		Columns: []table.Column{
			{Key: "code", Label: "Pajak", Type: table.Text}, {Key: "rate", Label: "Tarif %", Type: table.Percent}, {Key: "base", Label: "DPP", Type: table.Text, Secondary: true},
			{Key: "starts_on", Label: "Mulai", Type: table.Date}, {Key: "ends_on", Label: "Sampai", Type: table.Date, Secondary: true},
		},
		List: `SELECT record.id, tax_codes.name AS code, record.rate, record.base_numerator || '/' || record.base_denominator AS base, record.starts_on, record.ends_on
			FROM tax_rates AS record JOIN tax_codes ON tax_codes.id = record.tax_code_id`,
		Order: "listed.code, listed.starts_on DESC",
		Check: checkRate,
	},
	{
		Slug: "branches", Name: "Cabang", Singular: "Cabang", Table: "branches", View: access.MasterView, Manage: access.CompanyManage,
		Fields: []Field{
			input("code", "Kode", "code", 50).required(), input("name", "Nama", "text", 255).required(), input("address", "Alamat", "textarea", 500), active(),
		},
		Columns: []table.Column{
			{Key: "code", Label: "Kode", Type: table.Code}, {Key: "name", Label: "Nama", Type: table.Text}, {Key: "address", Label: "Alamat", Type: table.Text, Secondary: true}, statusColumn,
		},
		List:  `SELECT record.id, record.code, record.name, record.address, record.is_active FROM branches AS record`,
		Order: "listed.name",
	},
	{
		Slug: "approval-rules", Name: "Aturan persetujuan", Singular: "Aturan", Table: "approval_rules", View: access.ApprovalManage, Manage: access.ApprovalManage,
		Hint: "Dokumen melewati setiap tahap yang batas nilainya tercapai. Pembuat dokumen tidak pernah dapat menyetujui dokumennya sendiri.",
		Fields: []Field{
			{Field: table.Field{Name: "kind", Label: "Dokumen", Type: "select", Required: true}, Source: func(context.Context) ([]table.Row, error) {
				var rows []table.Row
				for _, kind := range actions.Kinds() {
					if kind.NeedsApproval() {
						rows = append(rows, option(kind.Slug, kind.Name))
					}
				}

				return rows, nil
			}},
			input("level", "Tahap", "integer", 9).required().starts(int64(1)).atLeast("1"),
			{Field: table.Field{Name: "role", Label: "Disetujui oleh", Type: "select", Required: true}, Source: func(context.Context) ([]table.Row, error) {
				var rows []table.Row
				for _, role := range access.Roles {
					if role.Approves {
						rows = append(rows, option(role.Slug, role.Name))
					}
				}

				return rows, nil
			}},
			input("min_amount", "Mulai dari nilai", "money", 0).starts("0"),
			choice("branch_id", "Khusus cabang", from("branches", codeAndName, "is_active")).hint("Kosongkan untuk semua cabang."), active(),
		},
		Columns: []table.Column{
			{Key: "kind_name", Label: "Dokumen", Type: table.Text}, {Key: "level", Label: "Tahap", Type: table.Qty}, {Key: "role_name", Label: "Disetujui oleh", Type: table.Text},
			{Key: "min_amount", Label: "Mulai dari", Type: table.Money, Secondary: true}, {Key: "branch", Label: "Cabang", Type: table.Text, Secondary: true}, statusColumn,
		},
		List: `SELECT record.id, ` + kindNames() + ` AS kind_name, record.level, roles.name AS role_name, record.min_amount, branches.name AS branch, record.is_active
			FROM approval_rules AS record JOIN roles ON roles.slug = record.role LEFT JOIN branches ON branches.id = record.branch_id`,
		Order: "listed.kind_name, listed.level, listed.min_amount",
	},
	{
		Slug: "delegations", Name: "Delegasi persetujuan", Singular: "Delegasi", Table: "approval_delegations", View: access.ApprovalManage, Manage: access.ApprovalManage,
		Hint: "Pengganti dapat memutuskan atas nama orang yang berhalangan selama rentang tanggal ini. Keputusannya tercatat dengan kedua nama.",
		Fields: []Field{
			choice("from_user_id", "Yang berhalangan", people).required(), choice("to_user_id", "Pengganti", people).required(),
			input("starts_on", "Mulai", "date", 0).required(), input("ends_on", "Sampai", "date", 0).required(),
		},
		Columns: []table.Column{
			{Key: "from_name", Label: "Yang berhalangan", Type: table.Text}, {Key: "to_name", Label: "Pengganti", Type: table.Text},
			{Key: "starts_on", Label: "Mulai", Type: table.Date}, {Key: "ends_on", Label: "Sampai", Type: table.Date},
		},
		List: `SELECT record.id, absent.name AS from_name, stand_in.name AS to_name, record.starts_on, record.ends_on
			FROM approval_delegations AS record JOIN users AS absent ON absent.id = record.from_user_id JOIN users AS stand_in ON stand_in.id = record.to_user_id`,
		Order: "listed.starts_on DESC",
		Check: func(ctx context.Context, _ int64, values Values) error {
			if values.ID("from_user_id") == values.ID("to_user_id") {
				return problem("to_user_id", "Pengganti harus orang lain.")
			}
			if id := access.From(ctx).User.ID; values.ID("to_user_id") == id {
				return problem("to_user_id", "Anda tidak dapat menunjuk diri sendiri.")
			}

			return ordered(values)
		},
	},
}

func people(ctx context.Context) ([]table.Row, error) {
	return table.Query(ctx, `
		SELECT users.id AS value, users.name || ' (' || users.email || ')' AS label FROM users
		WHERE deactivated_at IS NULL AND EXISTS (SELECT 1 FROM user_roles WHERE user_id = users.id AND company_id = ?) ORDER BY 2
	`, access.From(ctx).Company.ID)
}

func purposeNames() string {
	names := "CASE record.purpose"
	for _, purpose := range actions.Purposes {
		names += " WHEN '" + purpose.Slug + "' THEN '" + purpose.Name + "'"
	}

	return names + " ELSE record.purpose END"
}

func kindNames() string {
	names := "CASE record.kind"
	for _, kind := range actions.Kinds() {
		names += " WHEN '" + kind.Slug + "' THEN '" + kind.Name + "'"
	}

	return names + " ELSE record.kind END"
}

func ordered(values Values) error {
	ends, ok := values["ends_on"].(date.Date)
	if starts, _ := values["starts_on"].(date.Date); ok && ends.String() < starts.String() {
		return problem("ends_on", "Tanggal akhir tidak boleh sebelum tanggal mulai.")
	}

	return nil
}

func checkRate(ctx context.Context, id int64, values Values) error {
	if err := ordered(values); err != nil {
		return err
	}
	overlaps, err := db.SelectOne[bool](ctx, `
		SELECT EXISTS (
			SELECT 1 FROM tax_rates WHERE tax_code_id = ? AND id <> ?
				AND daterange(starts_on, ends_on, '[]') && daterange(?::date, ?::date, '[]')
		)
	`, values["tax_code_id"], id, values["starts_on"], values["ends_on"])
	if err == nil && overlaps {
		return problem("starts_on", "Rentang tanggalnya bertabrakan dengan tarif lain. Isi dulu tanggal akhir tarif lama.")
	}

	return err
}

// checkMapping keeps control accounts apart, because reconciliation compares each one with its own records.
func checkMapping(ctx context.Context, id int64, values Values) error {
	taken, err := db.SelectOne[bool](ctx, `
		SELECT EXISTS (
			SELECT 1 FROM account_mappings WHERE account_id = ? AND purpose <> ? AND id <> ? AND company_id = ?
		) AND (SELECT is_control FROM chart_of_accounts WHERE id = ?)
	`, values["account_id"], values["purpose"], id, access.From(ctx).Company.ID, values["account_id"])
	if err == nil && taken {
		return problem("account_id", "Akun kontrol hanya boleh dipakai untuk satu kegunaan.")
	}

	return err
}

// OpeningStockFields describe a row of the opening stock file.
var OpeningStockFields = []Field{
	choice("warehouse_id", "Gudang", from("warehouses", codeAndName, "is_active")).required(),
	choice("product_id", "Produk", from("products", "sku || ' - ' || name", "type = 'goods' AND is_active")).required(),
	input("qty", "Jumlah", "qty", 0).required().atLeast("0.0001"),
	input("unit_price", "Harga satuan", "qty", 0).required(),
}

// Visible returns the fields that the active user may fill in.
func (res *Resource) Visible(ctx context.Context) []Field { return res.fields(ctx) }
