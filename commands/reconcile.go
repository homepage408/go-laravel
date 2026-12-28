package commands

import (
	"context"

	"go.laravel.com/console"
	"go.laravel.com/db"
)

// Reconcile runs the daily check now.
type Reconcile struct{}

func (*Reconcile) Name() string        { return "erp:reconcile" }
func (*Reconcile) Description() string { return "Compare the control accounts with their records" }

func (*Reconcile) Run(ctx context.Context, c *console.Console) error {
	if err := ReconcileCompanies(ctx); err != nil {
		return err
	}
	results, err := db.Select[struct {
		Name        string
		Differences int
	}](ctx, `
		SELECT DISTINCT ON (companies.id) companies.name, runs.differences FROM reconciliation_runs AS runs
		JOIN companies ON companies.id = runs.company_id ORDER BY companies.id, runs.id DESC
	`)
	if err != nil {
		return err
	}

	failed := false
	for _, result := range results {
		if result.Differences > 0 {
			failed = true
			c.Errorf("%s: %d accounts don't match. Open the Rekonsiliasi report.", result.Name, result.Differences)
			continue
		}
		c.Successf("%s: everything matches.", result.Name)
	}
	if failed {
		return console.Exit(1)
	}

	return nil
}
