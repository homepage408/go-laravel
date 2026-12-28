// Package vendorbanks guards vendors' bank details, because changing them is how payments get diverted.
package vendorbanks

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/actions"
	"app/handlers/documents"
	"app/models"
	"app/table"
)

func Index(r *web.Request) *web.Response {
	active := access.From(r)
	rows, err := table.Query(r, `
		SELECT accounts.id, vendors.name AS vendor, accounts.bank_name, accounts.account_number, accounts.account_name, accounts.status,
			requester.name AS requested_by, decider.name AS decided_by, accounts.requested_by = ? AS own, accounts.created_at
		FROM vendor_bank_accounts AS accounts JOIN vendors ON vendors.id = accounts.vendor_id
		JOIN users AS requester ON requester.id = accounts.requested_by LEFT JOIN users AS decider ON decider.id = accounts.decided_by
		WHERE accounts.company_id = ? AND accounts.status IN ('pending', 'active')
		ORDER BY accounts.status DESC, vendors.name
	`, active.User.ID, active.Company.ID)
	if err != nil {
		return web.Fail(err)
	}
	vendors, err := table.Query(r, `
		SELECT id AS value, code || ' - ' || name AS label FROM vendors WHERE company_id = ? AND is_active ORDER BY name
	`, active.Company.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("VendorBanks", inertia.Props{
		"rows": rows, "vendors": vendors, "canRequest": active.Can(access.VendorManage), "canDecide": active.Can(access.VendorBank),
	})
}

type Form struct {
	VendorID      int64  `json:"vendor_id"`
	BankName      string `json:"bank_name"`
	AccountNumber string `json:"account_number"`
	AccountName   string `json:"account_name"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.VendorID, rule.Required),
		rule.Field(&f.BankName, rule.Required, rule.Max(100)),
		rule.Field(&f.AccountNumber, rule.Required, rule.Max(50)),
		rule.Field(&f.AccountName, rule.Required, rule.Max(255)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	active := access.From(r)
	known, err := model.Query[models.Vendor]().WhereEq("id", form.VendorID).WhereEq("company_id", active.Company.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if !known {
		return web.Invalid("vendor_id", "Pilih vendor.")
	}

	account := models.VendorBankAccount{
		CompanyID: active.Company.ID, VendorID: form.VendorID, BankName: form.BankName, AccountNumber: form.AccountNumber,
		AccountName: form.AccountName, Status: "pending", RequestedBy: active.User.ID,
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &account); err != nil {
			return err
		}

		return actions.Audit(ctx, actions.Change{Action: "requested", Entity: "vendor_bank_account", ID: account.ID, New: account})
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Back().With("status", "Rekening diajukan. Orang lain harus menyetujuinya sebelum dapat dipakai.")
}

type Decision struct {
	Approve bool `json:"approve"`
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[Decision]()
	if err != nil {
		return web.Fail(err)
	}
	active := access.From(r)

	err = db.Transaction(r, func(ctx context.Context) error {
		account, err := model.Query[models.VendorBankAccount]().WhereEq("id", id).WhereEq("company_id", active.Company.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if account.Status != "pending" {
			return &actions.Problem{Field: "decision", Message: "Rekening ini sudah diputuskan."}
		}
		if account.RequestedBy == active.User.ID {
			return &actions.Problem{Field: "decision", Message: "Pengaju tidak boleh menyetujui rekeningnya sendiri."}
		}

		account.DecidedBy = &active.User.ID
		account.Status = "rejected"
		if form.Approve {
			if _, err := db.Exec(ctx, `UPDATE vendor_bank_accounts SET status = 'replaced', updated_at = NOW() WHERE vendor_id = ? AND status = 'active'`, account.VendorID); err != nil {
				return err
			}
			account.Status = "active"
		}
		if err := model.Save(ctx, &account); err != nil {
			return err
		}

		return actions.Audit(ctx, actions.Change{Action: account.Status, Entity: "vendor_bank_account", ID: account.ID, New: account})
	})
	if err != nil {
		return documents.Failed(err)
	}

	return web.Back().With("status", map[bool]string{true: "Rekening aktif dan dapat dipakai untuk membayar.", false: "Rekening ditolak."}[form.Approve])
}
