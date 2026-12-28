package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

func seedERP(ctx context.Context) error {
	if err := actions.SyncRoles(ctx); err != nil {
		return err
	}

	if _, err := db.Exec(ctx, `
		INSERT INTO companies (code, name, currency, is_active, created_at, updated_at)
		VALUES ('DEFAULT', 'PT Contoh Nusantara', 'IDR', true, NOW(), NOW())
		ON CONFLICT (code) DO NOTHING
	`); err != nil {
		return err
	}
	company, err := model.Query[models.Company]().WhereEq("code", "DEFAULT").First(ctx)
	if err != nil {
		return err
	}

	return actions.SetUpCompany(ctx, company)
}
