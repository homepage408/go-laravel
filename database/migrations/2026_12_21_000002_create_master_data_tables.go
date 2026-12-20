package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMasterDataTables(ctx context.Context) error {
	if err := schema.Create(ctx, "uoms", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained().CascadeOnDelete()
		table.String("code")
		table.String("name")
		table.Boolean("is_active").Default(true)
		table.Timestamps()
		table.Unique("company_id", "code")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "product_categories", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained().CascadeOnDelete()
		table.String("code")
		table.String("name")
		table.String("description").Nullable()
		table.Boolean("is_active").Default(true)
		table.Timestamps()
		table.Unique("company_id", "code")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "products", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained().CascadeOnDelete()
		table.ForeignID("product_category_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("uom_id").Constrained().RestrictOnDelete()
		table.String("sku")
		table.String("name")
		table.String("description").Nullable()
		table.Decimal("standard_cost", 18, 2).Default(0)
		table.Decimal("selling_price", 18, 2).Default(0)
		table.Boolean("track_batch").Default(false)
		table.Boolean("is_active").Default(true)
		table.Timestamps()
		table.Unique("company_id", "sku")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "warehouses", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained().CascadeOnDelete()
		table.ForeignID("branch_id").Nullable().Constrained().NullOnDelete()
		table.String("code")
		table.String("name")
		table.String("address").Nullable()
		table.Boolean("is_active").Default(true)
		table.Timestamps()
		table.Unique("company_id", "code")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "customers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained().CascadeOnDelete()
		table.String("code")
		table.String("name")
		table.String("email").Nullable()
		table.String("phone").Nullable()
		table.String("address").Nullable()
		table.Decimal("credit_limit", 18, 2).Default(0)
		table.Boolean("is_active").Default(true)
		table.Timestamps()
		table.Unique("company_id", "code")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "vendors", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained().CascadeOnDelete()
		table.String("code")
		table.String("name")
		table.String("email").Nullable()
		table.String("phone").Nullable()
		table.String("address").Nullable()
		table.Integer("payment_terms_days").Default(30)
		table.Boolean("is_active").Default(true)
		table.Timestamps()
		table.Unique("company_id", "code")
	})
}
