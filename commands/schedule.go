package commands

import (
	"context"
	"log/slog"

	"go.laravel.com/schedule"

	"app/access"
	"app/actions"
	"app/jobs"
	"app/models"

	"go.laravel.com/db"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Call("erp:reconcile", ReconcileCompanies).Daily()
	s.Call("exports:prune", jobs.PruneExports).Hourly()
}

// ReconcileCompanies compares the control accounts of every company with their records, and keeps the result.
func ReconcileCompanies(ctx context.Context) error {
	companies, err := db.Select[models.Company](ctx, `SELECT * FROM companies WHERE is_active ORDER BY id`)
	if err != nil {
		return err
	}
	for _, company := range companies {
		ctx := access.With(ctx, &access.Active{Company: company})
		checks, err := actions.Reconcile(ctx)
		if err != nil {
			return err
		}
		if err := actions.RecordReconciliation(ctx, checks); err != nil {
			return err
		}
		if count := actions.Differences(checks); count > 0 {
			slog.ErrorContext(ctx, "Control accounts don't match their records", "company", company.Code, "differences", count)
		}
	}

	return nil
}
