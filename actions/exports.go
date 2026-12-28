package actions

import (
	"context"

	"go.laravel.com/db"

	"app/access"
	"app/models"
)

// AsUser runs work in the background with the access that a user has right now.
func AsUser(ctx context.Context, userID, companyID, branchID int64) (context.Context, error) {
	user, err := db.SelectOne[models.User](ctx, `SELECT * FROM users WHERE id = ? AND deactivated_at IS NULL`, userID)
	if err != nil {
		return nil, err
	}
	active, err := access.Load(ctx, &user, companyID, branchID)
	if err != nil {
		return nil, err
	}
	if active == nil || active.Company.ID != companyID {
		return nil, problem("company", "Pengguna ini tidak punya akses ke perusahaan itu.")
	}

	return access.With(ctx, active), nil
}
