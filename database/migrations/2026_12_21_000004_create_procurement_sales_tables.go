package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProcurementSalesTables(ctx context.Context) error {
	// Procurement
	if err := schema.Create(ctx, "purchase_orders", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained().CascadeOnDelete()
		table.ForeignID("branch_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("vendor_id").Constrained().RestrictOnDelete()
		table.String("number")
		table.String("status").Default("draft")
		table.Timestamp("order_date")
		table.Timestamp("expected_date").Nullable()
		table.Decimal("total_amount", 18, 2).Default(0)
		table.String("notes").Nullable()
		table.ForeignID("created_by").Nullable().References("users", "id").NullOnDelete()
		table.Timestamps()
		table.Unique("company_id", "number")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "purchase_order_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("purchase_order_id").Constrained().CascadeOnDelete()
		table.ForeignID("product_id").Constrained().RestrictOnDelete()
		table.Decimal("qty_ordered", 18, 4)
		table.Decimal("qty_received", 18, 4).Default(0)
		table.Decimal("unit_price", 18, 2)
		table.Decimal("subtotal", 18, 2)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "goods_receipts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained().CascadeOnDelete()
		table.ForeignID("purchase_order_id").Constrained().RestrictOnDelete()
		table.ForeignID("warehouse_id").Constrained().RestrictOnDelete()
		table.String("number")
		table.String("status").Default("draft")
		table.Timestamp("received_at").Nullable()
		table.String("notes").Nullable()
		table.ForeignID("created_by").Nullable().References("users", "id").NullOnDelete()
		table.Timestamps()
		table.Unique("company_id", "number")
	}); err != nil {
		return err
	}

	// Sales
	if err := schema.Create(ctx, "sales_orders", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained().CascadeOnDelete()
		table.ForeignID("branch_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("customer_id").Constrained().RestrictOnDelete()
		table.String("number")
		table.String("status").Default("draft")
		table.Timestamp("order_date")
		table.Decimal("total_amount", 18, 2).Default(0)
		table.String("notes").Nullable()
		table.ForeignID("created_by").Nullable().References("users", "id").NullOnDelete()
		table.Timestamps()
		table.Unique("company_id", "number")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "sales_order_items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sales_order_id").Constrained().CascadeOnDelete()
		table.ForeignID("product_id").Constrained().RestrictOnDelete()
		table.Decimal("qty_ordered", 18, 4)
		table.Decimal("qty_delivered", 18, 4).Default(0)
		table.Decimal("unit_price", 18, 2)
		table.Decimal("subtotal", 18, 2)
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "delivery_orders", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained().CascadeOnDelete()
		table.ForeignID("sales_order_id").Constrained().RestrictOnDelete()
		table.ForeignID("warehouse_id").Constrained().RestrictOnDelete()
		table.String("number")
		table.String("status").Default("draft")
		table.Timestamp("delivered_at").Nullable()
		table.String("notes").Nullable()
		table.ForeignID("created_by").Nullable().References("users", "id").NullOnDelete()
		table.Timestamps()
		table.Unique("company_id", "number")
	})
}
