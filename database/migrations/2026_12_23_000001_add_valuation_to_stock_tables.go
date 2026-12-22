package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func addValuationToStockTables(ctx context.Context) error {
	if err := schema.Alter(ctx, "stock_ledger_entries", func(table *schema.Blueprint) {
		table.Decimal("unit_cost", 18, 6).Default(0).Change()
	}); err != nil {
		return err
	}

	if err := schema.Alter(ctx, "stock_balances", func(table *schema.Blueprint) {
		table.Decimal("avg_cost", 18, 6).Default(0).Change()
		table.Decimal("total_value", 24, 2).Default(0)
	}); err != nil {
		return err
	}

	if _, err := db.Exec(ctx, "UPDATE stock_balances SET total_value = ROUND(qty_on_hand * avg_cost, 2)"); err != nil {
		return err
	}

	return schema.Alter(ctx, "stock_balances", func(table *schema.Blueprint) {
		table.Check("stock_balances_qty_on_hand_check", "qty_on_hand >= 0")
	})
}
