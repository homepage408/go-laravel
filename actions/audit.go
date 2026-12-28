package actions

import (
	"context"
	"encoding/json"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/access"
	"app/models"
)

// Change describes one entry of the audit log.
type Change struct {
	Action string
	Entity string
	ID     int64
	Old    any
	New    any
	Reason string
}

// Audit records who changed what. Call it in the transaction that makes the change.
func Audit(ctx context.Context, change Change) error {
	active := access.From(ctx)

	entry := models.AuditLog{
		CompanyID:  &active.Company.ID,
		UserID:     &active.User.ID,
		UserName:   &active.User.Name,
		Action:     change.Action,
		EntityType: change.Entity,
		EntityID:   change.ID,
		CreatedAt:  date.Now(ctx).UTC(),
	}
	if change.Reason != "" {
		entry.Reason = &change.Reason
	}

	for _, side := range []struct {
		value any
		into  **json.RawMessage
	}{{change.Old, &entry.OldValues}, {change.New, &entry.NewValues}} {
		if side.value == nil {
			continue
		}

		encoded, err := json.Marshal(side.value)
		if err != nil {
			return err
		}
		*side.into = new(json.RawMessage(encoded))
	}

	return model.Create(ctx, &entry)
}
