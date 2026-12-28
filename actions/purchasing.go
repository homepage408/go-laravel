package actions

import (
	"context"
	"slices"

	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/access"
	"app/models"
)

func purchasingKinds() []*Kind {
	orderable := []string{"approved", "partial"}

	return []*Kind{
		{
			Slug: "purchase_request", Name: "Permintaan Pembelian", Prefix: "PR", Approve: true,
			Header: []string{"branch_id", "due_date", "warehouse_id", "notes"},
			Lines:  []string{"product_id", "description", "uom_id", "qty", "unit_price"},
			prepare: func(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error {
				return orderLines(ctx, doc, lines, false)
			},
			finalize: func(ctx context.Context, doc *models.Document, _ []models.DocumentLine) error {
				markPosted(ctx, doc, "approved")

				return nil
			},
		},
		{
			Slug: "purchase_order", Name: "Pesanan Pembelian", Prefix: "PO", Party: "vendor", Approve: true,
			Sources:   []Source{{"purchase_request", orderable}},
			Header:    []string{"vendor_id", "branch_id", "due_date", "warehouse_id", "reference", "notes"},
			Lines:     []string{"product_id", "description", "uom_id", "qty", "unit_price", "discount_percent", "tax_code_id"},
			Overrides: []string{"unit_price", "discount_percent", "tax_code_id"},
			prepare:   preparePurchaseOrder,
			finalize: func(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error {
				markPosted(ctx, doc, "approved")
				if err := model.Save(ctx, doc); err != nil {
					return err
				}
				if err := progress(ctx, lines, "purchase_order", "approved", "partial", "ordered"); err != nil {
					return err
				}
				if doc.Revision == 0 {
					return nil
				}

				return refreshOrder(ctx, doc, "goods_receipt", "approved", "partial", "received")
			},
		},
		{
			Slug: "goods_receipt", Name: "Penerimaan Barang", Prefix: "GRN", Party: "vendor",
			Sources:  []Source{{"purchase_order", orderable}},
			Header:   []string{"warehouse_id", "reference", "notes"},
			Lines:    []string{"qty"},
			prepare:  prepareGoodsReceipt,
			finalize: postGoodsReceipt,
			undo: func(ctx context.Context, _ *models.Document, lines []models.DocumentLine) error {
				return progress(ctx, lines, "goods_receipt", "approved", "partial", "received")
			},
		},
		{
			Slug: "purchase_return", Name: "Retur Pembelian", Prefix: "RB", Party: "vendor",
			Sources:  []Source{{"goods_receipt", []string{"posted"}}},
			Header:   []string{"reference", "notes"},
			Lines:    []string{"qty", "description"},
			prepare:  preparePurchaseReturn,
			finalize: postPurchaseReturn,
		},
		{
			Slug: "vendor_bill", Name: "Tagihan Vendor", Prefix: "TV", Party: "vendor",
			Sources: []Source{{"goods_receipt", []string{"posted"}}}, MultiSource: true,
			Header:    []string{"reference", "due_date", "tax_invoice_no", "notes"},
			Lines:     []string{"qty", "unit_price"},
			Overrides: []string{"unit_price"},
			prepare:   prepareVendorBill,
			hold:      matchVendorBill,
			finalize:  postVendorBill,
		},
		{
			Slug: "expense_bill", Name: "Tagihan Biaya", Prefix: "TB", Party: "vendor", Approve: true,
			Header:   []string{"vendor_id", "reference", "branch_id", "due_date", "tax_invoice_no", "notes"},
			Lines:    []string{"account_id", "description", "qty", "unit_price", "tax_code_id", "withholding_code_id"},
			prepare:  prepareExpenseBill,
			finalize: postExpenseBill,
		},
	}
}

func preparePurchaseOrder(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error {
	if err := orderLines(ctx, doc, lines, true); err != nil {
		return err
	}
	if err := withinSource(ctx, lines, "purchase_order", "diminta"); err != nil {
		return err
	}

	received, err := consumed(ctx, lineIDs(lines), "goods_receipt")
	if err != nil {
		return err
	}
	for i, line := range lines {
		if line.BaseQty.Cmp(received[line.ID].Qty) < 0 {
			return problem("lines", "Jumlah di baris %d tidak boleh kurang dari yang sudah diterima (%s).", i+1, written(received[line.ID].Qty))
		}
	}

	return nil
}

// withinSource checks that lines don't take more than their source still has.
func withinSource(ctx context.Context, lines []models.DocumentLine, kind, verb string) error {
	sources, err := lockSources(ctx, lines)
	if err != nil {
		return err
	}
	used, err := consumed(ctx, sourceLineIDs(lines), kind)
	if err != nil {
		return err
	}

	for i, line := range lines {
		if line.SourceLineID == nil {
			continue
		}
		left := sources[*line.SourceLineID].BaseQty.Sub(used[*line.SourceLineID].Qty)
		if line.BaseQty.Cmp(left) > 0 {
			return problem("lines", "Jumlah di baris %d melebihi sisa yang %s. Sisanya %s.", i+1, verb, written(left.Div(line.Factor, 4)))
		}
	}

	return oncePerSource(lines)
}

func oncePerSource(lines []models.DocumentLine) error {
	ids := sourceLineIDs(lines)
	slices.Sort(ids)
	if len(slices.Compact(slices.Clone(ids))) != len(ids) {
		return problem("lines", "Satu baris asal hanya boleh dipakai sekali per dokumen.")
	}

	return nil
}

func refreshOrder(ctx context.Context, doc *models.Document, child, none, some, all string) error {
	lines, err := LinesOf(ctx, doc.ID)
	if err != nil {
		return err
	}
	pretend := make([]models.DocumentLine, len(lines))
	for i := range lines {
		pretend[i].SourceLineID = &lines[i].ID
	}
	if err := progress(ctx, pretend, child, none, some, all); err != nil {
		return err
	}

	return model.Refresh(ctx, doc)
}

func prepareGoodsReceipt(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error {
	company := access.From(ctx).Company

	sources, err := lockSources(ctx, lines)
	if err != nil {
		return err
	}
	received, err := consumed(ctx, sourceLineIDs(lines), "goods_receipt")
	if err != nil {
		return err
	}

	for i := range lines {
		line := &lines[i]
		if line.SourceLineID == nil {
			return problem("lines", "Baris %d harus berasal dari pesanan pembelian.", i+1)
		}
		if _, err := goodsLine(ctx, line, i, false); err != nil {
			return err
		}
		if err := needsQty(line, i); err != nil {
			return err
		}

		ordered := sources[*line.SourceLineID]
		before := received[*line.SourceLineID]
		limit := ordered.BaseQty.Mul(hundred.Add(company.OverReceiptPercent)).Div(hundred, 4)
		if left := limit.Sub(before.Qty); line.BaseQty.Cmp(left) > 0 {
			return problem("lines", "Jumlah %s melebihi pesanan. Yang masih bisa diterima %s.", nameOf(ctx, *line), written(left.Div(line.Factor, 4)))
		}
		if err := price(ctx, doc, line, true); err != nil {
			return err
		}

		// A company that can't reclaim VAT pays it as part of the goods...
		full := ordered.Amount
		if !company.IsTaxable {
			full = full.Add(ordered.TaxAmount)
		}
		line.CostValue = full.Mul(line.BaseQty).Div(ordered.BaseQty, 2)
		if line.BaseQty.Equal(ordered.BaseQty.Sub(before.Qty)) {
			line.CostValue = full.Sub(before.Value)
		}
	}
	if err := oncePerSource(lines); err != nil {
		return err
	}

	sum(doc, lines)
	doc.Total = numeric.Decimal{}
	for _, line := range lines {
		doc.Total = doc.Total.Add(line.CostValue)
	}

	return nil
}

func postGoodsReceipt(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error {
	movements := make([]StockMovement, len(lines))
	book := booking{ctx: ctx, vendor: doc.VendorID}

	for i, line := range lines {
		movements[i] = StockMovement{
			Key: lineKey(line), Product: *line.ProductID, Warehouse: *doc.WarehouseID, Qty: line.BaseQty, Value: line.CostValue,
		}
		category, err := categoryOf(ctx, *line.ProductID)
		if err != nil {
			return err
		}
		book.add(Inventory, category, line.CostValue)
		book.add(GRNI, nil, line.CostValue.Neg())
	}

	if _, err := MoveStock(ctx, doc, doc.DocDate, movements); err != nil {
		return err
	}
	if err := book.post(doc, "Penerimaan barang "+*doc.Number); err != nil {
		return err
	}

	markPosted(ctx, doc, "posted")
	if err := model.Save(ctx, doc); err != nil {
		return err
	}

	return progress(ctx, lines, "goods_receipt", "approved", "partial", "received")
}

// receiptUse says how much of each receipt line was billed, and returned before and after billing.
type receiptUse struct {
	billed, returnedBefore, returnedAfter map[int64]usage
}

func useOfReceipts(ctx context.Context, ids []int64) (use receiptUse, err error) {
	if use.billed, err = consumed(ctx, ids, "vendor_bill"); err != nil {
		return use, err
	}
	if use.returnedBefore, err = consumedWhere(ctx, ids, " AND lines.target_id IS NULL", "purchase_return"); err != nil {
		return use, err
	}
	use.returnedAfter, err = consumedWhere(ctx, ids, " AND lines.target_id IS NOT NULL", "purchase_return")

	return use, err
}

// unbilled returns the quantity and value of a receipt line that is still in GRNI.
func (u receiptUse) unbilled(receipt models.DocumentLine) (qty, value numeric.Decimal) {
	qty = receipt.BaseQty.Sub(u.billed[receipt.ID].Qty).Sub(u.returnedBefore[receipt.ID].Qty)
	value = receipt.CostValue.Sub(u.billed[receipt.ID].Value).Sub(u.returnedBefore[receipt.ID].Value)

	return qty, value
}

func prepareVendorBill(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error {
	if doc.Reference == nil {
		return problem("reference", "Nomor tagihan dari vendor wajib diisi.")
	}

	receipts, err := lockSources(ctx, lines)
	if err != nil {
		return err
	}
	use, err := useOfReceipts(ctx, sourceLineIDs(lines))
	if err != nil {
		return err
	}

	for i := range lines {
		line := &lines[i]
		if line.SourceLineID == nil {
			return problem("lines", "Baris %d harus berasal dari penerimaan barang.", i+1)
		}
		if _, err := goodsLine(ctx, line, i, false); err != nil {
			return err
		}
		if err := needsQty(line, i); err != nil {
			return err
		}

		receipt := receipts[*line.SourceLineID]
		qty, value := use.unbilled(receipt)
		if line.BaseQty.Cmp(qty) > 0 {
			return problem("lines", "Jumlah %s melebihi barang yang diterima dan belum ditagih. Sisanya %s.", nameOf(ctx, *line), written(qty.Div(line.Factor, 4)))
		}
		line.CostValue = share(receipt.CostValue, value, line.BaseQty, qty, receipt.BaseQty)
		if err := price(ctx, doc, line, true); err != nil {
			return err
		}
	}
	sum(doc, lines)

	return oncePerSource(lines)
}

// matchVendorBill compares the billed price with the ordered price that the receipt carries.
func matchVendorBill(ctx context.Context, _ *models.Document, lines []models.DocumentLine) ([]string, error) {
	company := access.From(ctx).Company

	var reasons []string
	for _, line := range lines {
		ordered := line.CostValue
		difference := billedCost(company, line).Sub(ordered).Abs()
		percent := ordered.Mul(company.PriceTolerancePercent).Div(hundred, 2)
		if difference.Cmp(percent) > 0 || difference.Cmp(company.PriceToleranceAmount) > 0 {
			reasons = append(reasons, "harga "+nameOf(ctx, line)+" berbeda dari pesanan melebihi toleransi")
		}
	}

	return reasons, nil
}

func billedCost(company models.Company, line models.DocumentLine) numeric.Decimal {
	if company.IsTaxable {
		return line.Amount
	}

	return line.Amount.Add(line.TaxAmount)
}

func postVendorBill(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error {
	company := access.From(ctx).Company
	book := booking{ctx: ctx, vendor: doc.VendorID}

	for _, line := range lines {
		category, err := categoryOf(ctx, *line.ProductID)
		if err != nil {
			return err
		}
		book.add(GRNI, nil, line.CostValue)
		book.add(PriceVariance, category, billedCost(company, line).Sub(line.CostValue))
		if company.IsTaxable {
			book.add(VATIn, nil, line.TaxAmount)
		}
	}
	book.add(Payable, nil, doc.Total.Neg())

	if err := book.post(doc, "Tagihan vendor "+*doc.Reference); err != nil {
		return err
	}
	markPosted(ctx, doc, "posted")

	return nil
}

func preparePurchaseReturn(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error {
	receipts, err := lockSources(ctx, lines)
	if err != nil {
		return err
	}
	use, err := useOfReceipts(ctx, sourceLineIDs(lines))
	if err != nil {
		return err
	}

	for i := range lines {
		line := &lines[i]
		if line.SourceLineID == nil {
			return problem("lines", "Baris %d harus berasal dari penerimaan barang.", i+1)
		}
		if _, err := goodsLine(ctx, line, i, false); err != nil {
			return err
		}
		if err := needsQty(line, i); err != nil {
			return err
		}

		receipt := receipts[*line.SourceLineID]
		unbilled, value := use.unbilled(receipt)
		line.Amount, line.TaxAmount, line.TaxBase, line.CostValue = numeric.Decimal{}, numeric.Decimal{}, numeric.Decimal{}, numeric.Decimal{}
		line.TargetID = nil

		if line.BaseQty.Cmp(unbilled) <= 0 {
			line.CostValue = share(receipt.CostValue, value, line.BaseQty, unbilled, receipt.BaseQty)
			continue
		}

		// The rest was billed, so the vendor owes a credit at the billed price...
		billed := use.billed[receipt.ID]
		returned := use.returnedAfter[receipt.ID]
		left := billed.Qty.Sub(returned.Qty)
		if line.BaseQty.Cmp(left) > 0 {
			if unbilled.Sign() > 0 && left.Sign() > 0 {
				return problem("lines", "Pisahkan retur %s: %s belum ditagih dan %s sudah ditagih.", nameOf(ctx, *line), written(unbilled), written(left))
			}

			return problem("lines", "Jumlah retur %s melebihi yang diterima. Sisanya %s.", nameOf(ctx, *line), written(largest(unbilled, left).Div(line.Factor, 4)))
		}
		line.Amount = share(billed.Amount, billed.Amount.Sub(returned.Amount), line.BaseQty, left, billed.Qty)
		line.TaxAmount = share(billed.Tax, billed.Tax.Sub(returned.Tax), line.BaseQty, left, billed.Qty).Round(0)
		if line.TargetID, err = documentTaking(ctx, receipt.ID, "vendor_bill"); err != nil {
			return err
		}
	}
	sum(doc, lines)

	return oncePerSource(lines)
}

func largest(a, b numeric.Decimal) numeric.Decimal {
	if a.Cmp(b) > 0 {
		return a
	}

	return b
}

func postPurchaseReturn(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error {
	company := access.From(ctx).Company
	receipt, err := model.Find[models.Document](ctx, *doc.SourceID)
	if err != nil {
		return err
	}

	movements := make([]StockMovement, len(lines))
	for i, line := range lines {
		movements[i] = StockMovement{Key: lineKey(line), Product: *line.ProductID, Warehouse: *receipt.WarehouseID, Qty: line.BaseQty.Neg()}
	}
	values, err := MoveStock(ctx, doc, doc.DocDate, movements)
	if err != nil {
		return err
	}

	book := booking{ctx: ctx, vendor: doc.VendorID}
	for i, line := range lines {
		category, err := categoryOf(ctx, *line.ProductID)
		if err != nil {
			return err
		}
		credited := line.CostValue
		if line.TargetID != nil {
			credited = billedCost(company, line)
			if company.IsTaxable {
				book.add(VATIn, nil, line.TaxAmount.Neg())
			}
		}
		book.add(GRNI, nil, line.CostValue)
		book.add(Inventory, category, values[i].Neg())
		book.add(PriceVariance, category, values[i].Sub(credited))
	}
	book.add(Payable, nil, doc.Total)
	if err := book.post(doc, "Retur pembelian "+*doc.Number); err != nil {
		return err
	}

	markPosted(ctx, doc, "posted")

	return applyNote(ctx, doc, lines)
}

func prepareExpenseBill(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error {
	if doc.Reference == nil {
		return problem("reference", "Nomor tagihan dari vendor wajib diisi.")
	}

	for i := range lines {
		line := &lines[i]
		if err := freeAccount(ctx, line, i); err != nil {
			return err
		}
		if line.Qty.IsZero() {
			line.Qty = numeric.FromInt(1)
		}
		line.BaseQty = line.Qty
		if line.Qty.Sign() < 0 || line.UnitPrice.Sign() <= 0 {
			return problem("lines", "Isi jumlah dan harga di baris %d.", i+1)
		}
		if err := price(ctx, doc, line, true); err != nil {
			return err
		}
		line.Withheld = numeric.Decimal{}
		if line.WithholdingCodeID != nil {
			rate, err := rateOn(ctx, *line.WithholdingCodeID, "withholding", doc.DocDate)
			if err != nil {
				return err
			}
			_, line.Withheld = rate.on(line.Amount)
		}
	}
	sum(doc, lines)

	return nil
}

func postExpenseBill(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error {
	company := access.From(ctx).Company
	book := booking{ctx: ctx, vendor: doc.VendorID}

	for _, line := range lines {
		book.addAccount(*line.AccountID, billedCost(company, line), "")
		if company.IsTaxable {
			book.add(VATIn, nil, line.TaxAmount)
		}
		book.add(WithholdingOwed, nil, line.Withheld.Neg())
	}
	book.add(Payable, nil, doc.Total.Neg())

	if err := book.post(doc, "Tagihan biaya "+*doc.Reference); err != nil {
		return err
	}
	markPosted(ctx, doc, "posted")

	return nil
}
