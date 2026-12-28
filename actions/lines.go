package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/access"
	"app/models"
)

// goodsLine checks a line's product and unit, and works out its quantity in the product's own unit.
func goodsLine(ctx context.Context, line *models.DocumentLine, index int, allowService bool) (models.Product, error) {
	if line.ProductID == nil {
		return models.Product{}, problem("lines", "Pilih produk di baris %d.", index+1)
	}

	product, err := model.Query[models.Product]().
		WhereEq("company_id", access.From(ctx).Company.ID).WhereEq("id", *line.ProductID).
		First(ctx)
	if db.IsNotFound(err) {
		return product, problem("lines", "Produk di baris %d tidak valid.", index+1)
	}
	if err != nil {
		return product, err
	}
	if !product.IsActive && line.SourceLineID == nil {
		return product, problem("lines", "%s sudah tidak aktif.", product.Name)
	}
	if product.Type == "service" && !allowService {
		return product, problem("lines", "%s adalah jasa, jadi tidak punya stok. Catat jasa lewat tagihan biaya atau faktur.", product.Name)
	}

	if line.SourceLineID == nil {
		if line.UOMID == nil {
			line.UOMID = &product.UOMID
		}
		line.Factor = numeric.FromInt(1)
		if *line.UOMID != product.UOMID {
			line.Factor, err = db.SelectOne[numeric.Decimal](ctx, `
				SELECT factor FROM uom_conversions WHERE product_id = ? AND uom_id = ?
			`, product.ID, *line.UOMID)
			if db.IsNotFound(err) {
				return product, problem("lines", "%s belum punya konversi untuk satuan di baris %d.", product.Name, index+1)
			}
			if err != nil {
				return product, err
			}
		}
	}

	line.BaseQty = line.Qty.Add(line.DamagedQty).Mul(line.Factor).Round(4)

	return product, nil
}

func needsQty(line *models.DocumentLine, index int) error {
	if line.Qty.Sign() < 0 || line.DamagedQty.Sign() < 0 || line.BaseQty.Sign() <= 0 {
		return problem("lines", "Jumlah di baris %d harus lebih dari nol.", index+1)
	}

	return nil
}

// price works out the net amount and tax of a line.
func price(ctx context.Context, doc *models.Document, line *models.DocumentLine, taxed bool) error {
	line.Amount = line.Qty.Add(line.DamagedQty).Mul(line.UnitPrice).Mul(hundred.Sub(line.DiscountPercent)).Div(hundred, 2)
	line.TaxRate, line.TaxBase, line.TaxAmount = numeric.Decimal{}, numeric.Decimal{}, numeric.Decimal{}
	if !taxed || line.TaxCodeID == nil {
		return nil
	}

	rate, err := rateOn(ctx, *line.TaxCodeID, "vat", doc.DocDate)
	if err != nil {
		return err
	}
	line.TaxRate = rate.Rate
	line.TaxBase, line.TaxAmount = rate.on(line.Amount)

	return nil
}

// sum fills in the totals of the header.
func sum(doc *models.Document, lines []models.DocumentLine) {
	doc.Subtotal, doc.TaxBase, doc.TaxAmount, doc.Withheld = numeric.Decimal{}, numeric.Decimal{}, numeric.Decimal{}, numeric.Decimal{}
	for _, line := range lines {
		doc.Subtotal = doc.Subtotal.Add(line.Amount)
		doc.TaxBase = doc.TaxBase.Add(line.TaxBase)
		doc.TaxAmount = doc.TaxAmount.Add(line.TaxAmount)
		doc.Withheld = doc.Withheld.Add(line.Withheld)
	}
	doc.Total = doc.Subtotal.Add(doc.TaxAmount).Sub(doc.Withheld)
}

// orderLines prepares lines that a user types in: products with a price, discount, and tax.
func orderLines(ctx context.Context, doc *models.Document, lines []models.DocumentLine, taxed bool) error {
	for i := range lines {
		if _, err := goodsLine(ctx, &lines[i], i, false); err != nil {
			return err
		}
		if err := needsQty(&lines[i], i); err != nil {
			return err
		}
		if err := price(ctx, doc, &lines[i], taxed); err != nil {
			return err
		}
	}
	sum(doc, lines)

	return nil
}

func categoryOf(ctx context.Context, productID int64) (*int64, error) {
	product, err := model.Find[models.Product](ctx, productID)

	return product.ProductCategoryID, err
}

func nameOf(ctx context.Context, line models.DocumentLine) string {
	if line.ProductID == nil {
		return "baris ini"
	}
	product, err := model.Find[models.Product](ctx, *line.ProductID)
	if err != nil {
		return "produk ini"
	}

	return product.Name
}
