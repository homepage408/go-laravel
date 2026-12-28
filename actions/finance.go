package actions

import (
	"context"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/access"
	"app/models"
)

func financeKinds() []*Kind {
	payable := []string{"vendor_bill", "expense_bill"}

	return []*Kind{
		{
			Slug: "vendor_payment", Name: "Pembayaran Vendor", Prefix: "BKK", Party: "vendor", Approve: true, NeedsNoLines: true,
			Targets: payable, Notes: []string{"purchase_return"},
			Header:   []string{"vendor_id", "bank_account_id", "vendor_bank_account_id", "total", "advance_tax_code_id", "reference", "notes"},
			Lines:    []string{"target_id", "amount"},
			prepare:  prepareSettlement,
			finalize: postSettlement,
			undo:     undoSettlement,
		},
		{
			Slug: "vendor_advance", Name: "Alokasi Uang Muka Vendor", Prefix: "AUV", Party: "vendor",
			Sources: []Source{{"vendor_payment", []string{"posted"}}}, Targets: payable,
			Header:   []string{"notes"},
			Lines:    []string{"target_id", "amount"},
			prepare:  prepareAdvance,
			finalize: postAdvance,
			undo:     undoAdvance,
		},
		{
			Slug: "vendor_refund", Name: "Pengembalian dari Vendor", Prefix: "BKV", Party: "vendor",
			Targets:  []string{"purchase_return"},
			Header:   []string{"vendor_id", "bank_account_id", "reference", "notes"},
			Lines:    []string{"target_id", "amount"},
			prepare:  prepareSettlement,
			finalize: postSettlement,
			undo:     undoSettlement,
		},
		{
			Slug: "customer_receipt", Name: "Penerimaan Pelanggan", Prefix: "BKM", Party: "customer", NeedsNoLines: true,
			Targets: []string{"customer_invoice"}, Notes: []string{"sales_return"},
			Header:   []string{"customer_id", "bank_account_id", "total", "advance_tax_code_id", "withholding_no", "reference", "notes"},
			Lines:    []string{"target_id", "amount", "withheld"},
			prepare:  prepareSettlement,
			finalize: postSettlement,
			undo:     undoSettlement,
		},
		{
			Slug: "customer_advance", Name: "Alokasi Uang Muka Pelanggan", Prefix: "AUP", Party: "customer",
			Sources: []Source{{"customer_receipt", []string{"posted"}}}, Targets: []string{"customer_invoice"},
			Header:   []string{"notes"},
			Lines:    []string{"target_id", "amount"},
			prepare:  prepareAdvance,
			finalize: postAdvance,
			undo:     undoAdvance,
		},
		{
			Slug: "customer_refund", Name: "Pengembalian ke Pelanggan", Prefix: "BKP", Party: "customer", Approve: true,
			Targets:  []string{"sales_return"},
			Header:   []string{"customer_id", "bank_account_id", "reference", "notes"},
			Lines:    []string{"target_id", "amount"},
			prepare:  prepareSettlement,
			finalize: postSettlement,
			undo:     undoSettlement,
		},
		{
			Slug: "bank_transfer", Name: "Transfer Antar Rekening", Prefix: "TBK", NeedsNoLines: true,
			Header: []string{"bank_account_id", "to_bank_account_id", "total", "reference", "notes"},
			prepare: func(_ context.Context, doc *models.Document, _ []models.DocumentLine) error {
				if doc.ToBankAccountID == nil || *doc.ToBankAccountID == *doc.BankAccountID {
					return problem("to_bank_account_id", "Pilih rekening tujuan yang berbeda.")
				}
				if doc.Total.Sign() <= 0 {
					return problem("total", "Jumlah harus lebih dari nol.")
				}

				return nil
			},
			finalize: postBankTransfer,
		},
		{
			Slug: "journal", Name: "Jurnal Umum", Prefix: "JV", Approve: true,
			Header:  []string{"branch_id", "reference", "notes"},
			Lines:   []string{"account_id", "description", "debit", "credit"},
			prepare: prepareManualJournal,
			finalize: func(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error {
				book := booking{ctx: ctx}
				for _, line := range lines {
					memo := ""
					if line.Description != nil {
						memo = *line.Description
					}
					book.addAccount(*line.AccountID, line.Debit.Sub(line.Credit), memo)
				}
				if err := book.post(doc, *doc.Notes); err != nil {
					return err
				}
				markPosted(ctx, doc, "posted")

				return nil
			},
		},
	}
}

// freeAccount checks that a line names an account that people may post to directly.
func freeAccount(ctx context.Context, line *models.DocumentLine, index int) error {
	if line.AccountID == nil {
		return problem("lines", "Pilih akun di baris %d.", index+1)
	}

	account, err := model.Query[models.ChartOfAccount]().
		WhereEq("company_id", access.From(ctx).Company.ID).WhereEq("id", *line.AccountID).
		First(ctx)
	if db.IsNotFound(err) {
		return problem("lines", "Akun di baris %d tidak valid.", index+1)
	}
	if err != nil {
		return err
	}
	if account.IsControl || account.IsGroup || !account.IsActive {
		return problem("lines", "Akun %s %s tidak dapat dijurnal langsung.", account.Code, account.Name)
	}

	return nil
}

func prepareManualJournal(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error {
	if doc.Notes == nil {
		return problem("notes", "Keterangan jurnal wajib diisi.")
	}

	var debit, credit numeric.Decimal
	for i := range lines {
		line := &lines[i]
		if err := freeAccount(ctx, line, i); err != nil {
			return err
		}
		if line.Debit.Sign() < 0 || line.Credit.Sign() < 0 || line.Debit.IsZero() == line.Credit.IsZero() {
			return problem("lines", "Isi debit atau kredit di baris %d, salah satu saja.", i+1)
		}
		debit = debit.Add(line.Debit)
		credit = credit.Add(line.Credit)
	}
	if !debit.Equal(credit) {
		return problem("lines", "Debit dan kredit belum sama. Selisihnya %s.", written(debit.Sub(credit).Abs()))
	}
	doc.Subtotal, doc.Total = debit, debit

	return nil
}

func bankLedger(ctx context.Context, bankAccountID int64) (int64, error) {
	account, err := model.Find[models.BankAccount](ctx, bankAccountID)

	return account.AccountID, err
}

func postBankTransfer(ctx context.Context, doc *models.Document, _ []models.DocumentLine) error {
	from, err := bankLedger(ctx, *doc.BankAccountID)
	if err != nil {
		return err
	}
	to, err := bankLedger(ctx, *doc.ToBankAccountID)
	if err != nil {
		return err
	}

	book := booking{ctx: ctx}
	book.addAccount(to, doc.Total, "")
	book.addAccount(from, doc.Total.Neg(), "")
	if err := book.post(doc, "Transfer antar rekening "+*doc.Number); err != nil {
		return err
	}
	markPosted(ctx, doc, "posted")

	return nil
}

// targetsOf locks the documents that lines settle, and checks that the lines may settle them.
func targetsOf(ctx context.Context, doc *models.Document, lines []models.DocumentLine) (map[int64]*models.Document, error) {
	kind := KindNamed(doc.Kind)

	ids := make([]int64, 0, len(lines))
	for i, line := range lines {
		if line.TargetID == nil {
			return nil, problem("lines", "Pilih tagihan di baris %d.", i+1)
		}
		if slices.Contains(ids, *line.TargetID) {
			return nil, problem("lines", "Satu tagihan hanya boleh dipakai sekali per dokumen.")
		}
		ids = append(ids, *line.TargetID)
	}
	slices.Sort(ids)

	targets := map[int64]*models.Document{}
	for _, id := range ids {
		target, err := LockDocument(ctx, "", id)
		if db.IsNotFound(err) {
			return nil, problem("lines", "Tagihan yang dipilih tidak ditemukan.")
		}
		if err != nil {
			return nil, err
		}
		if !slices.Contains(kind.Targets, target.Kind) && !slices.Contains(kind.Notes, target.Kind) ||
			!sameID(target.VendorID, doc.VendorID) || !sameID(target.CustomerID, doc.CustomerID) {
			return nil, problem("lines", "%s tidak dapat dipakai di dokumen ini.", NumberOf(*target))
		}
		targets[id] = target
	}

	for i, line := range lines {
		target := targets[*line.TargetID]
		if line.Amount.Sign() <= 0 || line.Amount.Cmp(target.Open()) > 0 || (target.Status != "posted" && target.Status != "partial") {
			return nil, problem("lines", "Jumlah untuk %s harus antara 0 dan sisanya, %s.", NumberOf(*target), written(target.Open()))
		}
		if line.Withheld.Sign() < 0 || line.Withheld.Cmp(line.Amount) > 0 {
			return nil, problem("lines", "Potongan PPh di baris %d melebihi jumlahnya.", i+1)
		}
	}

	return targets, nil
}

func prepareSettlement(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error {
	kind := KindNamed(doc.Kind)
	targets, err := targetsOf(ctx, doc, lines)
	if err != nil {
		return err
	}
	if doc.VendorBankAccountID != nil {
		valid, err := model.Query[models.VendorBankAccount]().
			WhereEq("id", *doc.VendorBankAccountID).WhereEq("vendor_id", *doc.VendorID).WhereEq("status", "active").
			Exists(ctx)
		if err != nil {
			return err
		}
		if !valid {
			return problem("vendor_bank_account_id", "Rekening vendor ini belum disetujui atau bukan milik vendor yang dipilih.")
		}
	}

	doc.Subtotal, doc.Withheld, doc.TaxAmount = numeric.Decimal{}, numeric.Decimal{}, numeric.Decimal{}
	for _, line := range lines {
		if slices.Contains(kind.Notes, targets[*line.TargetID].Kind) {
			doc.Subtotal = doc.Subtotal.Sub(line.Amount)
			continue
		}
		doc.Subtotal = doc.Subtotal.Add(line.Amount).Sub(line.Withheld)
		doc.Withheld = doc.Withheld.Add(line.Withheld)
	}
	if doc.Subtotal.Sign() < 0 {
		return problem("lines", "Nilai retur melebihi tagihan yang dipilih.")
	}

	if !slices.Contains(kind.Header, "total") || (doc.Total.IsZero() && len(lines) > 0) {
		doc.Total = doc.Subtotal
	}
	advance := doc.Total.Sub(doc.Subtotal)
	switch {
	case doc.Total.IsZero() && len(lines) == 0:
		return problem("total", "Isi jumlah uang, atau pilih tagihan yang dibayar.")
	case advance.Sign() < 0:
		return problem("total", "Jumlah uang kurang dari yang dialokasikan (%s).", written(doc.Subtotal))
	case advance.Sign() > 0 && doc.AdvanceTaxCodeID != nil && access.From(ctx).Company.IsTaxable:
		rate, err := rateOn(ctx, *doc.AdvanceTaxCodeID, "vat", doc.DocDate)
		if err != nil {
			return err
		}
		doc.TaxAmount = rate.within(advance)
	}

	return nil
}

// settle adds an amount to what a document has settled. Negative amounts undo an earlier settlement.
func settle(ctx context.Context, target *models.Document, amount numeric.Decimal) error {
	target.Settled = target.Settled.Add(amount)
	if target.Settled.Sign() < 0 || target.Settled.Cmp(target.Total) > 0 {
		return problem("document", "Jumlah yang dialokasikan ke %s melebihi sisanya.", NumberOf(*target))
	}

	if target.Kind != "vendor_payment" && target.Kind != "customer_receipt" {
		switch {
		case target.Settled.IsZero():
			target.Status = "posted"
		case target.Open().IsZero():
			target.Status = "paid"
		default:
			target.Status = "partial"
		}
	}

	return model.Save(ctx, target)
}

// allocations leaves out the item lines of a return, which name a target without settling it.
func allocations(lines []models.DocumentLine) []models.DocumentLine {
	return slices.DeleteFunc(slices.Clone(lines), func(line models.DocumentLine) bool {
		return line.TargetID == nil || line.SourceLineID != nil
	})
}

func postSettlement(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error {
	kind := KindNamed(doc.Kind)
	targets, err := targetsOf(ctx, doc, lines)
	if err != nil {
		return err
	}
	bank, err := bankLedger(ctx, *doc.BankAccountID)
	if err != nil {
		return err
	}

	control, advances, vat := Payable, VendorAdvances, VATIn
	if kind.Party == "customer" {
		control, advances, vat = Receivable, CustomerAdvances, VATOut
	}
	// Written for money going out. Receipts flip every sign.
	out := numeric.FromInt(1)
	if kind.Slug == "customer_receipt" || kind.Slug == "vendor_refund" {
		out = out.Neg()
	}

	book := booking{ctx: ctx, vendor: doc.VendorID, customer: doc.CustomerID}
	for _, line := range lines {
		target := targets[*line.TargetID]
		if err := settle(ctx, target, line.Amount); err != nil {
			return err
		}
		amount := line.Amount.Mul(out)
		if slices.Contains(kind.Notes, target.Kind) {
			amount = amount.Neg()
		}
		book.add(control, nil, amount)
		book.add(WithholdingPaid, nil, line.Withheld)
	}
	advance := doc.Total.Sub(doc.Subtotal)
	book.add(advances, nil, advance.Sub(doc.TaxAmount).Mul(out))
	book.add(vat, nil, doc.TaxAmount.Mul(out))
	book.addAccount(bank, doc.Total.Mul(out).Neg(), "")

	if err := book.post(doc, kind.Name+" "+*doc.Number); err != nil {
		return err
	}
	doc.Settled = doc.Subtotal
	markPosted(ctx, doc, "posted")

	return nil
}

func undoSettlement(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error {
	for _, line := range allocations(lines) {
		target, err := LockDocument(ctx, "", *line.TargetID)
		if err != nil {
			return err
		}
		if err := settle(ctx, target, line.Amount.Neg()); err != nil {
			return err
		}
	}

	return nil
}

func prepareAdvance(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error {
	source, err := LockDocument(ctx, "", *doc.SourceID)
	if err != nil {
		return err
	}
	if _, err := targetsOf(ctx, doc, lines); err != nil {
		return err
	}

	doc.Total = numeric.Decimal{}
	for _, line := range lines {
		doc.Total = doc.Total.Add(line.Amount)
	}
	doc.Subtotal = doc.Total
	if doc.Total.Cmp(source.Open()) > 0 {
		return problem("lines", "Sisa uang muka %s hanya %s.", NumberOf(*source), written(source.Open()))
	}

	// The invoice already carries the full VAT, so the VAT of the advance comes back proportionally...
	used, err := db.SelectOne[struct{ Total, Tax numeric.Decimal }](ctx, `
		SELECT COALESCE(SUM(total), 0) AS total, COALESCE(SUM(tax_amount), 0) AS tax FROM documents
		WHERE source_id = ? AND kind = ? AND status NOT IN `+inactive, source.ID, doc.Kind)
	if err != nil {
		return err
	}
	doc.TaxAmount = share(source.TaxAmount, source.TaxAmount.Sub(used.Tax), doc.Total, source.Open(), source.Open().Add(used.Total))

	return nil
}

func postAdvance(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error {
	kind := KindNamed(doc.Kind)
	source, err := LockDocument(ctx, "", *doc.SourceID)
	if err != nil {
		return err
	}
	if err := settle(ctx, source, doc.Total); err != nil {
		return err
	}
	targets, err := targetsOf(ctx, doc, lines)
	if err != nil {
		return err
	}
	for _, line := range lines {
		if err := settle(ctx, targets[*line.TargetID], line.Amount); err != nil {
			return err
		}
	}

	book := booking{ctx: ctx, vendor: doc.VendorID, customer: doc.CustomerID}
	if kind.Party == "vendor" {
		book.add(Payable, nil, doc.Total)
		book.add(VendorAdvances, nil, doc.Total.Sub(doc.TaxAmount).Neg())
		book.add(VATIn, nil, doc.TaxAmount.Neg())
	} else {
		book.add(CustomerAdvances, nil, doc.Total.Sub(doc.TaxAmount))
		book.add(VATOut, nil, doc.TaxAmount)
		book.add(Receivable, nil, doc.Total.Neg())
	}
	if err := book.post(doc, kind.Name+" "+*doc.Number); err != nil {
		return err
	}
	markPosted(ctx, doc, "posted")

	return nil
}

func undoAdvance(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error {
	source, err := LockDocument(ctx, "", *doc.SourceID)
	if err != nil {
		return err
	}
	if err := settle(ctx, source, doc.Total.Neg()); err != nil {
		return err
	}

	return undoSettlement(ctx, doc, lines)
}

// applyNote settles the bills or invoices that a return credits. What they no longer owe stays open on the return.
func applyNote(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error {
	credits := map[int64]numeric.Decimal{}
	var ids []int64
	for _, line := range lines {
		if line.TargetID == nil {
			continue
		}
		if _, ok := credits[*line.TargetID]; !ok {
			ids = append(ids, *line.TargetID)
		}
		credits[*line.TargetID] = credits[*line.TargetID].Add(line.Amount).Add(line.TaxAmount)
	}
	slices.Sort(ids)

	for i, id := range ids {
		target, err := LockDocument(ctx, "", id)
		if err != nil {
			return err
		}
		amount := smallest(credits[id], target.Open())
		if amount.Sign() <= 0 {
			continue
		}
		if err := settle(ctx, target, amount); err != nil {
			return err
		}
		if err := model.Create(ctx, &models.DocumentLine{
			CompanyID: doc.CompanyID, DocumentID: doc.ID, Position: len(lines) + i + 1,
			Factor: numeric.FromInt(1), Amount: amount, TargetID: &target.ID,
		}); err != nil {
			return err
		}
		doc.Settled = doc.Settled.Add(amount)
	}

	switch {
	case doc.Settled.IsZero():
	case doc.Open().IsZero():
		doc.Status = "paid"
	default:
		doc.Status = "partial"
	}

	return nil
}
