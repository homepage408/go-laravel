package audit

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/access"
	"app/table"
)

const perPage = 50

type filters struct {
	Q    string `json:"q"`
	Page int    `json:"page"`
}

func Index(r *web.Request) *web.Response {
	filter, err := r.Query[filters]()
	if err != nil {
		return web.Fail(err)
	}
	filter.Page = max(1, filter.Page)

	rows, err := table.Query(r, `
		SELECT id, created_at, user_name, action, entity_type, entity_id, reason, old_values, new_values, COUNT(*) OVER () AS matches
		FROM audit_logs WHERE company_id = ? AND (user_name ILIKE ? OR entity_type ILIKE ? OR action ILIKE ? OR reason ILIKE ? OR entity_id::text = ?)
		ORDER BY id DESC LIMIT ? OFFSET ?
	`, access.From(r).Company.ID, table.Like(filter.Q), table.Like(filter.Q), table.Like(filter.Q), table.Like(filter.Q), filter.Q, perPage, (filter.Page-1)*perPage)
	if err != nil {
		return web.Fail(err)
	}
	matches := int64(0)
	for _, row := range rows {
		matches, _ = row["matches"].(int64)
	}

	return inertia.Render("Audit", inertia.Props{"rows": rows, "filters": filter, "pages": (matches + perPage - 1) / perPage, "matches": matches})
}
