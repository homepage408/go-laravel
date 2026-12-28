package master

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/access"
	"app/actions"
	"app/models"
	"app/table"
)

var companyFields = []Field{
	input("name", "Nama perusahaan", "text", 255).required(),
	input("address", "Alamat", "textarea", 500),
	input("tax_id", "NPWP", "text", 16).matching(npwp, "NPWP harus 16 angka."),
	input("nitku", "NITKU", "text", 22).matching(nitku, "NITKU harus 22 angka.").hint("Kosongkan untuk memakai NPWP diikuti 000000."),
	input("is_taxable", "Pengusaha Kena Pajak", "bool", 0).hint("Jika mati, dokumen penjualan tidak memungut PPN."),
	input("over_receipt_percent", "Toleransi kelebihan terima %", "percent", 0).required().hint("Barang yang datang boleh melebihi pesanan sebesar ini."),
	input("max_discount_percent", "Diskon tanpa persetujuan %", "percent", 0).required().hint("Diskon di atas ini menahan penawaran dan pesanan."),
	input("price_tolerance_percent", "Toleransi harga tagihan %", "percent", 0).required().hint("Tagihan yang menyimpang lebih dari ini ditahan."),
	input("price_tolerance_amount", "Toleransi harga tagihan (Rp)", "money", 0).required().hint("Batas selisih dalam rupiah untuk satu baris."),
	input("require_two_factor", "Wajibkan verifikasi dua langkah", "bool", 0).hint("Berlaku untuk administrator, keuangan, dan semua peran yang menyetujui."),
}

var newCompanyFields = []Field{
	input("code", "Kode", "code", 50).required(),
	input("name", "Nama perusahaan", "text", 255).required(),
}

func ShowCompany(r *web.Request) *web.Response {
	form, err := Form(r, companyFields)
	if err != nil {
		return web.Fail(err)
	}
	newForm, err := Form(r, newCompanyFields)
	if err != nil {
		return web.Fail(err)
	}
	rows, err := table.Query(r, `SELECT * FROM companies WHERE id = ?`, access.From(r).Company.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Settings/Company", inertia.Props{"fields": form, "values": rows[0], "newFields": newForm})
}

func UpdateCompany(r *web.Request) *web.Response {
	input, err := r.JSON[map[string]any]()
	if err != nil {
		return web.Fail(err)
	}
	form, err := Form(r, companyFields)
	if err != nil {
		return web.Fail(err)
	}
	values, errors := Parse(companyFields, form, input)
	if len(errors) > 0 {
		return web.Fail(&web.InputError{Fields: errors})
	}

	company := access.From(r).Company
	err = db.Transaction(r, func(ctx context.Context) error {
		rows, err := table.Query(ctx, `SELECT * FROM companies WHERE id = ? FOR UPDATE`, company.ID)
		if err != nil {
			return err
		}
		old := map[string]any{}
		changes := db.Values{}
		for name, value := range values {
			old[name] = rows[0][name]
			changes[name] = value
		}
		if _, err := db.Table("companies").WhereEq("id", company.ID).Update(ctx, changes); err != nil {
			return err
		}

		return actions.Audit(ctx, actions.Change{Action: "updated", Entity: "company", ID: company.ID, Old: old, New: values})
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", "Pengaturan perusahaan disimpan.")
}

// StoreCompany adds a company, complete with accounts and rules, and lets its creator manage it.
func StoreCompany(r *web.Request) *web.Response {
	input, err := r.JSON[map[string]any]()
	if err != nil {
		return web.Fail(err)
	}
	form, err := Form(r, newCompanyFields)
	if err != nil {
		return web.Fail(err)
	}
	values, errors := Parse(newCompanyFields, form, input)
	if len(errors) > 0 {
		return web.Fail(&web.InputError{Fields: errors})
	}

	company := models.Company{}
	err = db.Transaction(r, func(ctx context.Context) error {
		company, err = db.SelectOne[models.Company](ctx, `
			INSERT INTO companies (code, name, currency, is_active, created_at, updated_at) VALUES (?, ?, 'IDR', true, NOW(), NOW()) RETURNING *
		`, values["code"], values["name"])
		if err != nil {
			return err
		}
		if err := actions.SetUpCompany(ctx, company); err != nil {
			return err
		}
		if err := actions.GrantRole(ctx, access.From(ctx).User.ID, company.ID, "super-admin"); err != nil {
			return err
		}

		return actions.Audit(ctx, actions.Change{Action: "created", Entity: "company", ID: company.ID, New: values})
	})
	if db.IsUniqueViolation(err) {
		return web.Invalid("code", "Kode ini sudah dipakai.")
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", company.Name+" dibuat. Pilih dari menu perusahaan untuk mulai mengaturnya.")
}
