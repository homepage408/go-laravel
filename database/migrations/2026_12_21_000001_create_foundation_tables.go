package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createFoundationTables(ctx context.Context) error {
	if err := schema.Create(ctx, "companies", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Unique()
		table.String("name")
		table.String("tax_id").Nullable()
		table.String("currency").Default("IDR")
		table.Boolean("is_active").Default(true)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "branches", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Constrained().CascadeOnDelete()
		table.String("code")
		table.String("name")
		table.String("address").Nullable()
		table.Boolean("is_active").Default(true)
		table.Timestamps()
		table.Unique("company_id", "code")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "roles", func(table *schema.Blueprint) {
		table.ID()
		table.String("slug").Unique()
		table.String("name")
		table.String("description").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "permissions", func(table *schema.Blueprint) {
		table.ID()
		table.String("slug").Unique()
		table.String("module")
		table.String("description").Nullable()
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "role_permissions", func(table *schema.Blueprint) {
		table.ForeignID("role_id").Constrained().CascadeOnDelete()
		table.ForeignID("permission_id").Constrained().CascadeOnDelete()
		table.Primary("role_id", "permission_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "user_roles", func(table *schema.Blueprint) {
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("role_id").Constrained().CascadeOnDelete()
		table.ForeignID("company_id").Constrained().CascadeOnDelete()
		table.ForeignID("branch_id").Nullable().Constrained().NullOnDelete()
		table.Primary("user_id", "role_id", "company_id")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "audit_logs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("company_id").Nullable().Constrained().NullOnDelete()
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.String("action")
		table.String("entity_type")
		table.BigInteger("entity_id")
		table.JSON("old_values").Nullable()
		table.JSON("new_values").Nullable()
		table.String("ip_address").Nullable()
		table.Timestamp("created_at")
		table.Index("entity_type", "entity_id")
		table.Index("company_id", "created_at")
	})
}
