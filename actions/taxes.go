package actions

import (
	"context"
	"database/sql"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/access"
)

var hundred = numeric.FromInt(100)

type taxRate struct {
	Rate            numeric.Decimal
	BaseNumerator   int64
	BaseDenominator int64
}

// rateOn returns the rate of a tax code on a day. Each line stores it, so old documents keep their rate.
func rateOn(ctx context.Context, codeID int64, kind string, day date.Date) (taxRate, error) {
	rate, err := db.SelectOne[taxRate](ctx, `
		SELECT rate, base_numerator, base_denominator FROM tax_rates
		JOIN tax_codes ON tax_codes.id = tax_rates.tax_code_id
		WHERE tax_codes.id = ? AND tax_codes.company_id = ? AND tax_codes.kind = ?
			AND starts_on <= ? AND (ends_on IS NULL OR ends_on >= ?)
		ORDER BY starts_on DESC LIMIT 1
	`, codeID, access.From(ctx).Company.ID, kind, day, day)
	if errors.Is(err, sql.ErrNoRows) {
		return rate, problem("lines", "Pajak yang dipilih tidak punya tarif yang berlaku pada %s.", day.Format("02/01/2006"))
	}

	return rate, err
}

// on returns the tax base and the tax of an amount, both in whole rupiah.
func (t taxRate) on(amount numeric.Decimal) (base, tax numeric.Decimal) {
	base = amount.Mul(numeric.FromInt(t.BaseNumerator)).Div(numeric.FromInt(t.BaseDenominator), 0)
	tax = amount.Mul(numeric.FromInt(t.BaseNumerator)).Mul(t.Rate).Div(numeric.FromInt(t.BaseDenominator).Mul(hundred), 0)

	return base, tax
}

// within splits an amount that already includes the tax.
func (t taxRate) within(gross numeric.Decimal) (tax numeric.Decimal) {
	whole := numeric.FromInt(t.BaseDenominator).Mul(hundred)
	part := numeric.FromInt(t.BaseNumerator).Mul(t.Rate)

	return gross.Mul(part).Div(whole.Add(part), 0)
}

// share returns the part of a value that belongs to qty out of total, giving the last part whatever is left.
func share(value, left, qty, qtyLeft, total numeric.Decimal) numeric.Decimal {
	if qty.Cmp(qtyLeft) >= 0 {
		return left
	}

	return value.Mul(qty).Div(total, 2)
}
