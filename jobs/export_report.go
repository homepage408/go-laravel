package jobs

import (
	"context"
	"encoding/json"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/access"
	"app/actions"
	"app/models"
	"app/reports"
)

// ExportFilters is what an export needs besides its report.
type ExportFilters struct {
	Params   reports.Params `json:"params"`
	BranchID int64          `json:"branch_id"`
}

// ExportReport writes a report that is too large to make while someone waits.
type ExportReport struct {
	ExportID int64
}

func (j ExportReport) Handle(ctx context.Context) error {
	export, err := model.Find[models.Export](ctx, j.ExportID)
	if err != nil || export.Status != "queued" {
		return err
	}

	path, err := j.write(ctx, export)
	export.Status = "ready"
	if err != nil {
		export.Status = "failed"
	} else {
		export.Path = &path
	}
	if saveErr := model.Save(ctx, &export); saveErr != nil {
		return saveErr
	}

	return err
}

func (j ExportReport) write(ctx context.Context, export models.Export) (string, error) {
	var filters ExportFilters
	if err := json.Unmarshal(export.Filters, &filters); err != nil {
		return "", err
	}
	ctx, err := actions.AsUser(ctx, export.UserID, export.CompanyID, filters.BranchID)
	if err != nil {
		return "", err
	}
	report := reports.Named(export.Report)
	if report == nil || !access.From(ctx).Can(report.Permission) {
		return "", fmt.Errorf("export %d is no longer allowed", export.ID)
	}

	content, err := report.File(ctx, filters.Params, export.Format)
	if err != nil {
		return "", err
	}
	path := fmt.Sprintf("exports/%d.%s", export.ID, export.Format)

	return path, storage.From(ctx).Put(ctx, path, content)
}

// PruneExports deletes files that expired.
func PruneExports(ctx context.Context) error {
	expired, err := model.Query[models.Export]().Where("expires_at", "<", date.Now(ctx).UTC()).Get(ctx)
	if err != nil {
		return err
	}
	for _, export := range expired {
		if export.Path != nil {
			if err := storage.From(ctx).Delete(ctx, *export.Path); err != nil {
				return err
			}
		}
		if err := model.Delete(ctx, &export); err != nil {
			return err
		}
	}

	return nil
}
