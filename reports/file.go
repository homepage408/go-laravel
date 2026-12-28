package reports

import (
	"context"

	"go.laravel.com/db"

	"app/access"
	"app/table"
)

// File writes the report as "xlsx" or "pdf".
func (r *Report) File(ctx context.Context, params Params, format string) ([]byte, error) {
	result, err := r.Build(ctx, params)
	if err != nil {
		return nil, err
	}

	return r.Render(ctx, params, result, format)
}

// Render writes a result that was already built.
func (r *Report) Render(ctx context.Context, params Params, result Result, format string) ([]byte, error) {
	if format == "xlsx" {
		return result.Excel(r.Name)
	}
	details, err := r.Describe(ctx, params)
	if err != nil {
		return nil, err
	}

	return result.PDF(r.Name, access.From(ctx).Company.Name, details)
}

// Describe says in words which filters the report uses.
func (r *Report) Describe(ctx context.Context, params Params) ([]string, error) {
	params = r.Defaults(ctx, params)
	has := func(filter string) bool {
		for _, name := range r.Filters {
			if name == filter {
				return true
			}
		}

		return false
	}

	var details []string
	switch {
	case has("from"):
		details = append(details, table.Format(table.Date, params.From.String())+" sampai "+table.Format(table.Date, params.To.String()))
	case has("to"):
		details = append(details, "Per "+table.Format(table.Date, params.To.String()))
	}
	for _, record := range []struct {
		filter, label, source, name string
		id                          int64
	}{
		{"product_id", "Produk", "products", "sku || ' - ' || name", params.ProductID},
		{"warehouse_id", "Gudang", "warehouses", "code || ' - ' || name", params.WarehouseID},
		{"account_id", "Akun", "chart_of_accounts", "code || ' - ' || name", params.AccountID},
	} {
		if !has(record.filter) || record.id == 0 {
			continue
		}
		names, err := db.Select[string](ctx, `SELECT `+record.name+` FROM `+record.source+` WHERE id = ? AND company_id = ?`, record.id, company(ctx))
		if err != nil {
			return nil, err
		}
		for _, name := range names {
			details = append(details, record.label+": "+name)
		}
	}
	for _, group := range r.Groups {
		if group["value"] == params.Group {
			details = append(details, group.Text("label"))
		}
	}
	if active := access.From(ctx); active.Branch != nil {
		details = append(details, "Cabang: "+active.Branch.Name)
	}

	return details, nil
}
