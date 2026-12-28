package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/access"
	"app/models"
)

func stockKinds() []*Kind {
	return []*Kind{
		{
			Slug: "stock_adjustment", Name: "Penyesuaian Stok", Prefix: "ADJ", Approve: true,
			Header:   []string{"variant", "warehouse_id", "notes"},
			Lines:    []string{"product_id", "description", "uom_id", "qty", "unit_price"},
			prepare:  prepareAdjustment,
			finalize: postAdjustment,
		},
		{
			Slug: "stock_transfer", Name: "Transfer Stok", Prefix: "TRF",
			Header:   []string{"warehouse_id", "to_warehouse_id", "notes"},
			Lines:    []string{"product_id", "description", "uom_id", "qty"},
			prepare:  prepareTransfer,
			finalize: shipTransfer,
		},
		{
			Slug: "transfer_receipt", Name: "Penerimaan Transfer", Prefix: "TRM",
			Sources:  []Source{{"stock_transfer", []string{"shipped", "partial"}}},
			Header:   []string{"notes"},
			Lines:    []string{"qty", "damaged_qty"},
			prepare:  prepareTransferReceipt,
			finalize: postTransferReceipt,
			undo: func(ctx context.Context, _ *models.Document, lines []models.DocumentLine) error {
				return progress(ctx, lines, "transfer_receipt", "shipped", "partial", "received")
			},
		},
		{
			Slug: "stock_count", Name: "Stok Opname", Prefix: "OPN", Approve: true, NeedsNoLines: true,
			Header:  []string{"warehouse_id", "notes"},
			Lines:   []string{"counted_qty"},
			prepare: prepareCount,
			ready: func(lines []models.DocumentLine) error {
				for i, line := range lines {
					if line.CountedQty == nil {
						return problem("document", "Baris %d belum dihitung. Isi 0 jika barangnya tidak ada.", i+1)
					}
				}

				return nil
			},
			finalize: postCount,
		},
	}
}

func averageCost(ctx context.Context, productID, warehouseID int64) (numeric.Decimal, error) {
	costs, err := db.Select[numeric.Decimal](ctx, `
		SELECT avg_cost FROM stock_balances WHERE product_id = ? AND warehouse_id = ?
	`, productID, warehouseID)
	if err != nil || len(costs) == 0 {
		return numeric.Decimal{}, err
	}

	return costs[0], nil
}

func prepareAdjustment(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error {
	if doc.Variant == nil || (*doc.Variant != "opening" && *doc.Variant != "correction") {
		return problem("variant", "Pilih jenis penyesuaian.")
	}
	if doc.Notes == nil {
		return problem("notes", "Alasan wajib diisi.")
	}

	doc.Total = numeric.Decimal{}
	for i := range lines {
		line := &lines[i]
		product, err := goodsLine(ctx, line, i, false)
		if err != nil {
			return err
		}
		if line.BaseQty.IsZero() {
			return problem("lines", "Jumlah di baris %d tidak boleh nol.", i+1)
		}

		unit := line.UnitPrice.Div(line.Factor, 6)
		if line.BaseQty.Sign() < 0 || unit.IsZero() {
			if unit, err = averageCost(ctx, product.ID, *doc.WarehouseID); err != nil {
				return err
			}
		}
		if line.BaseQty.Sign() > 0 && unit.IsZero() {
			unit = product.StandardCost
		}
		line.Amount = line.BaseQty.Abs().Mul(unit).Round(2)
		doc.Total = doc.Total.Add(line.Amount)
	}
	doc.Subtotal = doc.Total

	return nil
}

func postAdjustment(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error {
	purpose := StockVariance
	if *doc.Variant == "opening" {
		purpose = OpeningBalance
	}

	movements := make([]StockMovement, len(lines))
	for i, line := range lines {
		movements[i] = StockMovement{
			Key: lineKey(line), Product: *line.ProductID, Warehouse: *doc.WarehouseID, Qty: line.BaseQty, Value: line.Amount, Notes: *doc.Notes,
		}
	}

	return postDifferences(ctx, doc, lines, movements, purpose, "Penyesuaian stok ")
}

// postDifferences moves stock against one account, such as stock variance.
func postDifferences(ctx context.Context, doc *models.Document, lines []models.DocumentLine, movements []StockMovement, purpose, description string) error {
	values, err := MoveStock(ctx, doc, doc.DocDate, movements)
	if err != nil {
		return err
	}

	book := booking{ctx: ctx}
	for i := range lines {
		value := values[i]
		if movements[i].Qty.Sign() < 0 {
			value = value.Neg()
		}
		lines[i].CostValue = value
		if err := model.Save(ctx, &lines[i]); err != nil {
			return err
		}
		category, err := categoryOf(ctx, *lines[i].ProductID)
		if err != nil {
			return err
		}
		book.add(Inventory, category, value)
		book.add(purpose, category, value.Neg())
	}
	if err := book.post(doc, description+*doc.Number); err != nil {
		return err
	}
	markPosted(ctx, doc, "posted")

	return nil
}

func prepareTransfer(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error {
	if doc.ToWarehouseID == nil || *doc.ToWarehouseID == *doc.WarehouseID {
		return problem("to_warehouse_id", "Pilih gudang tujuan yang berbeda dari gudang asal.")
	}
	for i := range lines {
		if _, err := goodsLine(ctx, &lines[i], i, false); err != nil {
			return err
		}
		if err := needsQty(&lines[i], i); err != nil {
			return err
		}
	}

	return nil
}

func shipTransfer(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error {
	movements := make([]StockMovement, len(lines))
	for i, line := range lines {
		movements[i] = StockMovement{Key: lineKey(line), Product: *line.ProductID, Warehouse: *doc.WarehouseID, Qty: line.BaseQty.Neg()}
	}
	values, err := MoveStock(ctx, doc, doc.DocDate, movements)
	if err != nil {
		return err
	}

	book := booking{ctx: ctx}
	doc.Total = numeric.Decimal{}
	for i := range lines {
		lines[i].CostValue = values[i]
		if err := model.Save(ctx, &lines[i]); err != nil {
			return err
		}
		category, err := categoryOf(ctx, *lines[i].ProductID)
		if err != nil {
			return err
		}
		doc.Total = doc.Total.Add(values[i])
		book.add(Transit, nil, values[i])
		book.add(Inventory, category, values[i].Neg())
	}
	if err := book.post(doc, "Pengiriman transfer "+*doc.Number); err != nil {
		return err
	}
	markPosted(ctx, doc, "shipped")

	return nil
}

func prepareTransferReceipt(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error {
	shipped, err := lockSources(ctx, lines)
	if err != nil {
		return err
	}
	received, err := consumed(ctx, sourceLineIDs(lines), "transfer_receipt")
	if err != nil {
		return err
	}

	doc.Total = numeric.Decimal{}
	for i := range lines {
		line := &lines[i]
		if line.SourceLineID == nil {
			return problem("lines", "Baris %d harus berasal dari transfer.", i+1)
		}
		if _, err := goodsLine(ctx, line, i, false); err != nil {
			return err
		}
		if err := needsQty(line, i); err != nil {
			return err
		}

		source, before := shipped[*line.SourceLineID], received[*line.SourceLineID]
		left := source.BaseQty.Sub(before.Qty)
		if line.BaseQty.Cmp(left) > 0 {
			return problem("lines", "Jumlah %s melebihi yang masih di perjalanan. Sisanya %s.", nameOf(ctx, *line), written(left.Div(line.Factor, 4)))
		}
		line.CostValue = share(source.CostValue, source.CostValue.Sub(before.Value), line.BaseQty, left, source.BaseQty)
		doc.Total = doc.Total.Add(line.CostValue)
	}

	return oncePerSource(lines)
}

func postTransferReceipt(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error {
	var movements []StockMovement
	book := booking{ctx: ctx}

	for _, line := range lines {
		category, err := categoryOf(ctx, *line.ProductID)
		if err != nil {
			return err
		}
		arrived := line.Qty.Mul(line.Factor).Round(4)
		value := line.CostValue.Mul(arrived).Div(line.BaseQty, 2)
		movements = append(movements, StockMovement{
			Key: lineKey(line), Product: *line.ProductID, Warehouse: *doc.ToWarehouseID, Qty: arrived, Value: value,
		})
		book.add(Inventory, category, value)
		book.add(StockVariance, category, line.CostValue.Sub(value))
		book.add(Transit, nil, line.CostValue.Neg())
	}

	if _, err := MoveStock(ctx, doc, doc.DocDate, movements); err != nil {
		return err
	}
	if err := book.post(doc, "Penerimaan transfer "+*doc.Number); err != nil {
		return err
	}
	markPosted(ctx, doc, "posted")
	if err := model.Save(ctx, doc); err != nil {
		return err
	}

	return progress(ctx, lines, "transfer_receipt", "shipped", "partial", "received")
}

// prepareCount freezes the list to count when the draft is new. Later changes only fill in results.
func prepareCount(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error {
	if len(lines) == 0 {
		_, err := db.Exec(ctx, `
			INSERT INTO document_lines (company_id, document_id, position, product_id, uom_id, system_qty, created_at, updated_at)
			SELECT ?, ?, ROW_NUMBER() OVER (ORDER BY products.sku), products.id, products.uom_id, COALESCE(balances.qty_on_hand, 0), NOW(), NOW()
			FROM products
			LEFT JOIN stock_balances AS balances ON balances.product_id = products.id AND balances.warehouse_id = ?
			WHERE products.company_id = ? AND products.type = 'goods' AND (products.is_active OR balances.qty_on_hand > 0)
		`, doc.CompanyID, doc.ID, *doc.WarehouseID, access.From(ctx).Company.ID)

		return err
	}

	doc.Total = numeric.Decimal{}
	for i := range lines {
		line := &lines[i]
		if line.ID == 0 || line.SystemQty == nil {
			return problem("lines", "Daftar hitung sudah dibekukan dan tidak dapat ditambah.")
		}
		line.Qty, line.BaseQty, line.Amount = numeric.Decimal{}, numeric.Decimal{}, numeric.Decimal{}
		if line.CountedQty == nil {
			continue
		}
		if line.CountedQty.Sign() < 0 {
			return problem("lines", "Hasil hitung di baris %d tidak boleh minus.", i+1)
		}

		line.BaseQty = line.CountedQty.Sub(*line.SystemQty)
		line.Qty = line.BaseQty
		cost, err := averageCost(ctx, *line.ProductID, *doc.WarehouseID)
		if err != nil {
			return err
		}
		if cost.IsZero() {
			product, err := model.Find[models.Product](ctx, *line.ProductID)
			if err != nil {
				return err
			}
			cost = product.StandardCost
		}
		line.Amount = line.BaseQty.Abs().Mul(cost).Round(2)
		doc.Total = doc.Total.Add(line.Amount)
	}

	return nil
}

func postCount(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error {
	movements := make([]StockMovement, len(lines))
	for i, line := range lines {
		movements[i] = StockMovement{
			Key: lineKey(line), Product: *line.ProductID, Warehouse: *doc.WarehouseID, Qty: line.BaseQty, Value: line.Amount, Notes: "Stok opname",
		}
	}

	return postDifferences(ctx, doc, lines, movements, StockVariance, "Stok opname ")
}
