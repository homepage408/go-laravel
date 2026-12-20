package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createInventoryTables(ctx context.Context) error {
	if err := schema.Create(ctx, "stock_ledger_entries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained().CascadeOnDelete()
		table.ForeignID("product_id").Constrained().RestrictOnDelete()
		table.ForeignID("warehouse_id").Constrained().RestrictOnDelete()
		table.String("reference_type")
		table.BigInteger("reference_id")
		table.String("idempotency_key").Unique()
		table.Decimal("qty_in", 18, 4).Default(0)
		table.Decimal("qty_out", 18, 4).Default(0)
		table.Decimal("unit_cost", 18, 2).Default(0)
		table.String("batch_no").Nullable()
		table.Timestamp("expiry_date").Nullable()
		table.String("notes").Nullable()
		table.ForeignID("created_by").Nullable().References("users", "id").NullOnDelete()
		table.Timestamp("created_at")
		table.Index("company_id", "product_id", "warehouse_id")
		table.Index("reference_type", "reference_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "stock_balances", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained().CascadeOnDelete()
		table.ForeignID("product_id").Constrained().RestrictOnDelete()
		table.ForeignID("warehouse_id").Constrained().RestrictOnDelete()
		table.Decimal("qty_on_hand", 18, 4).Default(0)
		table.Decimal("avg_cost", 18, 2).Default(0)
		table.Timestamps()
		table.Unique("company_id", "product_id", "warehouse_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "stock_adjustments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained().CascadeOnDelete()
		table.ForeignID("warehouse_id").Constrained().RestrictOnDelete()
		table.String("number")
		table.String("status").Default("draft")
		table.String("reason").Nullable()
		table.ForeignID("created_by").Nullable().References("users", "id").NullOnDelete()
		table.Timestamps()
		table.Unique("company_id", "number")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "stock_transfers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained().CascadeOnDelete()
		table.ForeignID("from_warehouse_id").References("warehouses", "id").RestrictOnDelete()
		table.ForeignID("to_warehouse_id").References("warehouses", "id").RestrictOnDelete()
		table.String("number")
		table.String("status").Default("draft")
		table.String("notes").Nullable()
		table.ForeignID("created_by").Nullable().References("users", "id").NullOnDelete()
		table.Timestamps()
		table.Unique("company_id", "number")
	})
}
