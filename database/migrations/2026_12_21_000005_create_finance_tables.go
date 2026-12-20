package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createFinanceTables(ctx context.Context) error {
	if err := schema.Create(ctx, "chart_of_accounts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained().CascadeOnDelete()
		table.ForeignID("parent_id").Nullable().References("chart_of_accounts", "id").NullOnDelete()
		table.String("code")
		table.String("name")
		table.String("account_type")
		table.Boolean("is_group").Default(false)
		table.Boolean("is_active").Default(true)
		table.Timestamps()
		table.Unique("company_id", "code")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "journal_entries", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained().CascadeOnDelete()
		table.ForeignID("branch_id").Nullable().Constrained().NullOnDelete()
		table.String("number")
		table.Timestamp("entry_date")
		table.String("reference_type").Nullable()
		table.BigInteger("reference_id").Nullable()
		table.String("idempotency_key").Unique()
		table.String("status").Default("posted")
		table.String("description").Nullable()
		table.ForeignID("created_by").Nullable().References("users", "id").NullOnDelete()
		table.Timestamps()
		table.Unique("company_id", "number")
		table.Index("reference_type", "reference_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "journal_lines", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("journal_entry_id").Constrained().CascadeOnDelete()
		table.ForeignID("account_id").References("chart_of_accounts", "id").RestrictOnDelete()
		table.Decimal("debit", 18, 2).Default(0)
		table.Decimal("credit", 18, 2).Default(0)
		table.String("memo").Nullable()
		table.Timestamps()
		table.Index("account_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "vendor_bills", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained().CascadeOnDelete()
		table.ForeignID("vendor_id").Constrained().RestrictOnDelete()
		table.ForeignID("purchase_order_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("goods_receipt_id").Nullable().Constrained().NullOnDelete()
		table.String("number")
		table.String("status").Default("draft")
		table.Timestamp("bill_date")
		table.Timestamp("due_date")
		table.Decimal("total_amount", 18, 2).Default(0)
		table.Decimal("paid_amount", 18, 2).Default(0)
		table.String("match_status").Default("pending")
		table.Timestamps()
		table.Unique("company_id", "number")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "customer_invoices", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained().CascadeOnDelete()
		table.ForeignID("customer_id").Constrained().RestrictOnDelete()
		table.ForeignID("sales_order_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("delivery_order_id").Nullable().Constrained().NullOnDelete()
		table.String("number")
		table.String("status").Default("draft")
		table.Timestamp("invoice_date")
		table.Timestamp("due_date")
		table.Decimal("total_amount", 18, 2).Default(0)
		table.Decimal("paid_amount", 18, 2).Default(0)
		table.Timestamps()
		table.Unique("company_id", "number")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "payments", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained().CascadeOnDelete()
		table.String("number")
		table.String("payment_type")
		table.String("reference_type")
		table.BigInteger("reference_id")
		table.Timestamp("payment_date")
		table.Decimal("amount", 18, 2)
		table.String("method")
		table.String("idempotency_key").Unique()
		table.String("notes").Nullable()
		table.ForeignID("created_by").Nullable().References("users", "id").NullOnDelete()
		table.Timestamps()
		table.Unique("company_id", "number")
		table.Index("reference_type", "reference_id")
	})
}
