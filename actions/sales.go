package actions

import (
	"context"
	"fmt"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/access"
	"app/models"
)

func salesKinds() []*Kind {
	deliverable := []string{"confirmed", "partial"}
	priced := []string{"product_id", "description", "uom_id", "qty", "unit_price", "discount_percent", "tax_code_id"}

	return []*Kind{
		{
			Slug: "quotation", Name: "Penawaran", Prefix: "QT", Party: "customer",
			Header:  []string{"customer_id", "branch_id", "due_date", "notes"},
			Lines:   priced,
			prepare: prepareSale,
			hold:    overDiscount,
			finalize: func(ctx context.Context, doc *models.Document, _ []models.DocumentLine) error {
				markPosted(ctx, doc, "sent")

				return nil
			},
		},
		{
			Slug: "sales_order", Name: "Pesanan Penjualan", Prefix: "SO", Party: "customer",
			Sources:   []Source{{"quotation", []string{"sent", "accepted"}}},
			Header:    []string{"customer_id", "branch_id", "due_date", "warehouse_id", "reference", "notes"},
			Lines:     priced,
			Overrides: []string{"unit_price", "discount_percent", "tax_code_id"},
			prepare:   prepareSale,
			hold:      holdSalesOrder,
			finalize:  confirmSalesOrder,
		},
		{
			Slug: "delivery_order", Name: "Pengiriman Barang", Prefix: "DO", Party: "customer",
			Sources:  []Source{{"sales_order", deliverable}},
			Header:   []string{"reference", "notes"},
			Lines:    []string{"qty"},
			prepare:  prepareDelivery,
			finalize: postDelivery,
			undo: func(ctx context.Context, _ *models.Document, lines []models.DocumentLine) error {
				return progress(ctx, lines, "delivery_order", "confirmed", "partial", "delivered")
			},
		},
		{
			Slug: "sales_return", Name: "Retur Penjualan", Prefix: "RJ", Party: "customer", Approve: true,
			Sources:  []Source{{"delivery_order", []string{"posted"}}},
			Header:   []string{"warehouse_id", "reference", "notes"},
			Lines:    []string{"qty", "damaged_qty", "description"},
			prepare:  prepareSalesReturn,
			finalize: postSalesReturn,
		},
		{
			Slug: "customer_invoice", Name: "Faktur Penjualan", Prefix: "INV", Party: "customer",
			Sources: []Source{{"delivery_order", []string{"posted"}}}, MultiSource: true,
			Header:   []string{"customer_id", "branch_id", "due_date", "reference", "tax_invoice_no", "notes"},
			Lines:    []string{"product_id", "account_id", "description", "uom_id", "qty", "unit_price", "discount_percent", "tax_code_id"},
			prepare:  prepareInvoice,
			finalize: postInvoice,
		},
	}
}

func prepareSale(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error {
	return orderLines(ctx, doc, lines, access.From(ctx).Company.IsTaxable)
}

func overDiscount(ctx context.Context, _ *models.Document, lines []models.DocumentLine) ([]string, error) {
	limit := access.From(ctx).Company.MaxDiscountPercent
	for _, line := range lines {
		if line.DiscountPercent.Cmp(limit) > 0 {
			return []string{fmt.Sprintf("diskon melebihi batas %s%%", written(limit))}, nil
		}
	}

	return nil, nil
}

func holdSalesOrder(ctx context.Context, doc *models.Document, lines []models.DocumentLine) ([]string, error) {
	reasons, err := overDiscount(ctx, doc, lines)
	if err != nil {
		return nil, err
	}

	// Two orders of one customer are checked one after the other...
	customer, err := model.Query[models.Customer]().WhereEq("id", *doc.CustomerID).LockForNoKeyUpdate().First(ctx)
	if err != nil {
		return nil, err
	}

	exposure, err := db.SelectOne[numeric.Decimal](ctx, `
		SELECT COALESCE((
			SELECT SUM(CASE WHEN kind = 'sales_return' THEN settled - total ELSE total - settled END)
			FROM documents WHERE customer_id = ? AND kind IN ('customer_invoice', 'sales_return')
				AND status NOT IN `+inactive+`
		), 0) + COALESCE((
			SELECT SUM((line.amount + line.tax_amount) * GREATEST(line.base_qty - COALESCE((
				SELECT SUM(invoiced.base_qty) FROM document_lines AS delivered
				JOIN document_lines AS invoiced ON invoiced.source_line_id = delivered.id
				JOIN documents AS invoice ON invoice.id = invoiced.document_id
				WHERE delivered.source_line_id = line.id AND invoice.kind = 'customer_invoice'
					AND invoice.status NOT IN `+inactive+`
			), 0), 0) / line.base_qty)
			FROM document_lines AS line JOIN documents ON documents.id = line.document_id
			WHERE documents.customer_id = ? AND documents.kind = 'sales_order'
				AND documents.status IN ('confirmed', 'partial', 'delivered')
		), 0)
	`, customer.ID, customer.ID)
	if err != nil {
		return nil, err
	}
	if limit := customer.CreditLimit; exposure.Add(doc.Total).Cmp(limit) > 0 {
		reasons = append(reasons, "limit kredit pelanggan terlampaui")
	}

	overdue, err := db.SelectOne[int](ctx, `
		SELECT COUNT(*) FROM documents WHERE customer_id = ? AND kind = 'customer_invoice'
			AND status IN ('posted', 'partial') AND due_date < ?
	`, customer.ID, Today(ctx))
	if overdue > 0 {
		reasons = append(reasons, "ada faktur yang lewat jatuh tempo")
	}

	return reasons, err
}

func confirmSalesOrder(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error {
	markPosted(ctx, doc, "confirmed")
	if doc.SourceID != nil {
		if _, err := db.Exec(ctx, `UPDATE documents SET status = 'accepted' WHERE id = ? AND status = 'sent'`, *doc.SourceID); err != nil {
			return err
		}
	}

	return reserve(ctx, doc, lines)
}

func prepareDelivery(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error {
	for i := range lines {
		line := &lines[i]
		if line.SourceLineID == nil {
			return problem("lines", "Baris %d harus berasal dari pesanan penjualan.", i+1)
		}
		if _, err := goodsLine(ctx, line, i, false); err != nil {
			return err
		}
		if err := needsQty(line, i); err != nil {
			return err
		}
		if err := price(ctx, doc, line, access.From(ctx).Company.IsTaxable); err != nil {
			return err
		}
	}
	sum(doc, lines)

	return withinSource(ctx, lines, "delivery_order", "belum dikirim")
}

func postDelivery(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error {
	movements := make([]StockMovement, len(lines))
	for i, line := range lines {
		freed, err := release(ctx, *line.SourceLineID, line.BaseQty)
		if err != nil {
			return err
		}
		movements[i] = StockMovement{
			Key: lineKey(line), Product: *line.ProductID, Warehouse: *doc.WarehouseID, Qty: line.BaseQty.Neg(), Release: freed,
		}
	}
	values, err := MoveStock(ctx, doc, doc.DocDate, movements)
	if err != nil {
		return err
	}

	book := booking{ctx: ctx}
	for i := range lines {
		lines[i].CostValue = values[i]
		if err := model.Save(ctx, &lines[i]); err != nil {
			return err
		}
		category, err := categoryOf(ctx, *lines[i].ProductID)
		if err != nil {
			return err
		}
		book.add(CostOfSales, category, values[i])
		book.add(Inventory, category, values[i].Neg())
	}
	if err := book.post(doc, "Pengiriman barang "+*doc.Number); err != nil {
		return err
	}

	markPosted(ctx, doc, "posted")
	if err := model.Save(ctx, doc); err != nil {
		return err
	}

	return progress(ctx, lines, "delivery_order", "confirmed", "partial", "delivered")
}

// deliveryUse says how much of each delivery line was invoiced, and returned before and after invoicing.
type deliveryUse struct {
	invoiced, returnedBefore, returnedAfter map[int64]usage
}

func useOfDeliveries(ctx context.Context, ids []int64) (use deliveryUse, err error) {
	if use.invoiced, err = consumed(ctx, ids, "customer_invoice"); err != nil {
		return use, err
	}
	if use.returnedBefore, err = consumedWhere(ctx, ids, " AND lines.target_id IS NULL", "sales_return"); err != nil {
		return use, err
	}
	use.returnedAfter, err = consumedWhere(ctx, ids, " AND lines.target_id IS NOT NULL", "sales_return")

	return use, err
}

func (u deliveryUse) uninvoiced(delivery models.DocumentLine) numeric.Decimal {
	return delivery.BaseQty.Sub(u.invoiced[delivery.ID].Qty).Sub(u.returnedBefore[delivery.ID].Qty)
}

func prepareInvoice(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error {
	deliveries, err := lockSources(ctx, lines)
	if err != nil {
		return err
	}
	use, err := useOfDeliveries(ctx, sourceLineIDs(lines))
	if err != nil {
		return err
	}

	for i := range lines {
		line := &lines[i]
		if line.SourceLineID == nil {
			if err := prepareServiceLine(ctx, line, i); err != nil {
				return err
			}
		} else {
			if _, err := goodsLine(ctx, line, i, false); err != nil {
				return err
			}
			left := use.uninvoiced(deliveries[*line.SourceLineID])
			if line.BaseQty.Cmp(left) > 0 {
				return problem("lines", "Jumlah %s melebihi yang dikirim dan belum difakturkan. Sisanya %s.", nameOf(ctx, *line), written(left.Div(line.Factor, 4)))
			}
		}
		if err := needsQty(line, i); err != nil {
			return err
		}
		if err := price(ctx, doc, line, access.From(ctx).Company.IsTaxable); err != nil {
			return err
		}
	}
	sum(doc, lines)
	if doc.Total.Sign() <= 0 {
		return problem("lines", "Total faktur harus lebih dari nol.")
	}

	return oncePerSource(lines)
}

// prepareServiceLine handles invoice lines without a delivery: a service product, or an amount on an account.
func prepareServiceLine(ctx context.Context, line *models.DocumentLine, index int) error {
	if line.ProductID == nil {
		line.BaseQty = line.Qty
		if line.Description == nil {
			return problem("lines", "Isi keterangan di baris %d.", index+1)
		}

		return freeAccount(ctx, line, index)
	}

	product, err := goodsLine(ctx, line, index, true)
	if err != nil {
		return err
	}
	if product.Type != "service" {
		return problem("lines", "%s adalah barang, jadi fakturnya harus dibuat dari pengiriman.", product.Name)
	}
	line.AccountID = nil

	return nil
}

func postInvoice(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error {
	book := booking{ctx: ctx, customer: doc.CustomerID}
	book.add(Receivable, nil, doc.Total)
	for _, line := range lines {
		if line.AccountID != nil {
			book.addAccount(*line.AccountID, line.Amount.Neg(), "")
		} else {
			category, err := categoryOf(ctx, *line.ProductID)
			if err != nil {
				return err
			}
			book.add(Sales, category, line.Amount.Neg())
		}
		book.add(VATOut, nil, line.TaxAmount.Neg())
	}
	if err := book.post(doc, "Faktur penjualan "+*doc.Number); err != nil {
		return err
	}
	markPosted(ctx, doc, "posted")

	return nil
}

func prepareSalesReturn(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error {
	deliveries, err := lockSources(ctx, lines)
	if err != nil {
		return err
	}
	use, err := useOfDeliveries(ctx, sourceLineIDs(lines))
	if err != nil {
		return err
	}

	for i := range lines {
		line := &lines[i]
		if line.SourceLineID == nil {
			return problem("lines", "Baris %d harus berasal dari pengiriman.", i+1)
		}
		if _, err := goodsLine(ctx, line, i, false); err != nil {
			return err
		}
		if err := needsQty(line, i); err != nil {
			return err
		}

		delivery := deliveries[*line.SourceLineID]
		before, after := use.returnedBefore[delivery.ID], use.returnedAfter[delivery.ID]
		qtyLeft := delivery.BaseQty.Sub(before.Qty).Sub(after.Qty)
		valueLeft := delivery.CostValue.Sub(before.Value).Sub(after.Value)
		if line.BaseQty.Cmp(qtyLeft) > 0 {
			return problem("lines", "Jumlah retur %s melebihi yang dikirim. Sisanya %s.", nameOf(ctx, *line), written(qtyLeft.Div(line.Factor, 4)))
		}
		line.CostValue = share(delivery.CostValue, valueLeft, line.BaseQty, qtyLeft, delivery.BaseQty)
		line.Amount, line.TaxAmount, line.TaxBase, line.TargetID = numeric.Decimal{}, numeric.Decimal{}, numeric.Decimal{}, nil

		uninvoiced := use.uninvoiced(delivery)
		if line.BaseQty.Cmp(uninvoiced) <= 0 {
			continue
		}

		invoiced := use.invoiced[delivery.ID]
		left := invoiced.Qty.Sub(after.Qty)
		if line.BaseQty.Cmp(left) > 0 {
			return problem("lines", "Pisahkan retur %s: %s belum difakturkan dan %s sudah difakturkan.", nameOf(ctx, *line), written(uninvoiced), written(left))
		}
		line.Amount = share(invoiced.Amount, invoiced.Amount.Sub(after.Amount), line.BaseQty, left, invoiced.Qty)
		line.TaxAmount = share(invoiced.Tax, invoiced.Tax.Sub(after.Tax), line.BaseQty, left, invoiced.Qty).Round(0)
		if line.TargetID, err = documentTaking(ctx, delivery.ID, "customer_invoice"); err != nil {
			return err
		}
	}
	sum(doc, lines)

	return oncePerSource(lines)
}

// documentTaking returns the latest document of a kind that took from a line.
func documentTaking(ctx context.Context, lineID int64, kind string) (*int64, error) {
	id, err := db.SelectOne[int64](ctx, `
		SELECT documents.id FROM documents JOIN document_lines ON document_lines.document_id = documents.id
		WHERE document_lines.source_line_id = ? AND documents.kind = ? AND documents.status NOT IN `+inactive+`
		ORDER BY documents.total - documents.settled DESC, documents.id DESC LIMIT 1
	`, lineID, kind)

	return &id, err
}

func postSalesReturn(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error {
	var movements []StockMovement
	stock := booking{ctx: ctx}
	credit := booking{ctx: ctx, customer: doc.CustomerID}

	for _, line := range lines {
		category, err := categoryOf(ctx, *line.ProductID)
		if err != nil {
			return err
		}

		good := line.Qty.Mul(line.Factor).Round(4)
		value := line.CostValue.Mul(good).Div(line.BaseQty, 2)
		movements = append(movements, StockMovement{
			Key: lineKey(line), Product: *line.ProductID, Warehouse: *doc.WarehouseID, Qty: good, Value: value,
		})
		stock.add(Inventory, category, value)
		stock.add(StockVariance, category, line.CostValue.Sub(value))
		stock.add(CostOfSales, category, line.CostValue.Neg())
		credit.add(SalesReturns, category, line.Amount)
		credit.add(VATOut, nil, line.TaxAmount)
	}
	credit.add(Receivable, nil, doc.Total.Neg())
	if credit.err != nil {
		return credit.err
	}
	stock.postings = append(stock.postings, credit.postings...)

	if _, err := MoveStock(ctx, doc, doc.DocDate, movements); err != nil {
		return err
	}
	if err := stock.post(doc, "Retur penjualan "+*doc.Number); err != nil {
		return err
	}
	markPosted(ctx, doc, "posted")

	return applyNote(ctx, doc, lines)
}

func lineKey(line models.DocumentLine) string {
	return strconv.FormatInt(line.ID, 10)
}
