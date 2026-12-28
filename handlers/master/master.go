package master

import (
	"context"
	"net/http"
	"slices"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/access"
	"app/actions"
	"app/table"
)

const perPage = 25

// Viewable and Manageable check the permission of the resource in the URL.
type (
	Viewable   struct{}
	Manageable struct{}
)

func (Viewable) Handle(r *web.Request, next web.Next) *web.Response {
	return guard(r, next, func(resource *Resource) string { return resource.View })
}

func (Manageable) Handle(r *web.Request, next web.Next) *web.Response {
	return guard(r, next, func(resource *Resource) string { return resource.Manage })
}

func guard(r *web.Request, next web.Next, permission func(*Resource) string) *web.Response {
	resource := Named(r.PathValue("resource"))
	if resource == nil {
		return web.Abort(http.StatusNotFound)
	}
	if !access.From(r).Can(permission(resource)) {
		return web.Abort(http.StatusForbidden)
	}

	return next(r)
}

type filters struct {
	Q      string `json:"q"`
	Status string `json:"status"`
	Page   int    `json:"page"`
}

func Index(r *web.Request) *web.Response {
	resource := Named(r.PathValue("resource"))
	filter, err := r.Query[filters]()
	if err != nil {
		return web.Fail(err)
	}
	filter.Page = max(1, filter.Page)

	fields := resource.fields(r)
	form, err := Form(r, fields)
	if err != nil {
		return web.Fail(err)
	}

	where := ` WHERE record.company_id = ?`
	args := []any{access.From(r).Company.ID}
	if filter.Q != "" && len(resource.Search) > 0 {
		where += ` AND (`
		for i, column := range resource.Search {
			if i > 0 {
				where += ` OR `
			}
			where += column + ` ILIKE ?`
			args = append(args, table.Like(filter.Q))
		}
		where += `)`
	}
	if resource.hasActive() && filter.Status != "all" {
		where += ` AND record.is_active = ?`
		args = append(args, filter.Status != "inactive")
	}

	rows, err := table.Query(r, `
		SELECT listed.*, to_jsonb(record) AS "values", COUNT(*) OVER () AS matches
		FROM (`+resource.List+where+`) AS listed JOIN `+resource.Table+` AS record ON record.id = listed.id
		ORDER BY `+resource.Order+`, listed.id LIMIT ? OFFSET ?
	`, append(args, perPage, (filter.Page-1)*perPage)...)
	if err != nil {
		return web.Fail(err)
	}

	matches := int64(0)
	columns := resource.columns(r)
	for i, row := range rows {
		matches, _ = row["matches"].(int64)
		record, _ := row["values"].(map[string]any)

		// Only send what the user may see...
		visible := table.Row{"id": row["id"]}
		for _, column := range columns {
			visible[column.Key] = row[column.Key]
		}
		values := map[string]any{}
		for _, field := range fields {
			values[field.Name] = record[field.Name]
		}
		visible["values"] = values
		rows[i] = visible
	}

	active := access.From(r)

	return inertia.Render("Master/Index", inertia.Props{
		"resource": inertia.Props{
			"slug": resource.Slug, "name": resource.Name, "singular": resource.Singular, "hint": resource.Hint,
			"hasActive": resource.hasActive(), "searchable": len(resource.Search) > 0, "importable": resource.Importable,
		},
		"table":     table.Table{Columns: columns, Rows: rows},
		"fields":    form,
		"filters":   filter,
		"pages":     (matches + perPage - 1) / perPage,
		"matches":   matches,
		"canManage": active.Can(resource.Manage),
	})
}

func Store(r *web.Request) *web.Response {
	return save(r, 0)
}

func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}

	return save(r, id)
}

func save(r *web.Request, id int64) *web.Response {
	resource := Named(r.PathValue("resource"))
	input, err := r.JSON[map[string]any]()
	if err != nil {
		return web.Fail(err)
	}

	fields := resource.fields(r)
	form, err := Form(r, fields)
	if err != nil {
		return web.Fail(err)
	}
	values, errors := Parse(fields, form, input)

	err = db.Transaction(r, func(ctx context.Context) error {
		var before table.Row
		if id != 0 {
			if before, err = current(ctx, resource.Table, id); err != nil {
				return err
			}
			// A record may keep an option that was deactivated since.
			errors = slices.DeleteFunc(errors, func(failure validation.FieldError) bool {
				index := slices.IndexFunc(fields, func(field Field) bool { return field.Name == failure.Field })
				if fields[index].Type != "select" || before[failure.Field] == nil || text(before[failure.Field]) != text(input[failure.Field]) {
					return false
				}
				values[failure.Field] = before[failure.Field]

				return true
			})
		}
		if len(errors) > 0 {
			return &web.InputError{Fields: errors}
		}

		if id != 0 {
			if err := checkFixed(ctx, fields, id, before, values); err != nil {
				return err
			}
		}
		if resource.Check != nil {
			if err := resource.Check(ctx, id, values); err != nil {
				return err
			}
		}

		saved, err := resource.save(ctx, id, values)
		if err != nil {
			return err
		}

		change := actions.Change{Action: "created", Entity: resource.Slug, ID: saved, New: values}
		if id != 0 {
			old := map[string]any{}
			for name := range values {
				old[name] = before[name]
			}
			change.Action, change.Old = "updated", old
		}

		return actions.Audit(ctx, change)
	})
	if err != nil {
		return failed(resource, err)
	}

	return web.Back().With("status", resource.Singular+" disimpan.")
}

func checkFixed(ctx context.Context, fields []Field, id int64, before table.Row, values Values) error {
	for _, field := range fields {
		if field.Fixed == "" || text(before[field.Name]) == text(values[field.Name]) {
			continue
		}
		used, err := db.SelectOne[bool](ctx, field.Fixed, id)
		if err != nil {
			return err
		}
		if used {
			return problem(field.Name, field.Label+" tidak dapat diubah karena sudah dipakai transaksi.")
		}
	}

	return nil
}

func problem(field, message string) error {
	return &actions.Problem{Field: field, Message: message}
}

func failed(resource *Resource, err error) *web.Response {
	if found, ok := actions.AsProblem(err); ok {
		return web.Invalid(found.Field, found.Message)
	}
	if db.IsUniqueViolation(err) {
		for _, field := range resource.Fields {
			if field.Type == "code" {
				return web.Invalid(field.Name, field.Label+" ini sudah dipakai.")
			}
		}

		return web.Invalid(resource.Fields[0].Name, "Data yang sama sudah ada.")
	}

	return web.Fail(err)
}

func Destroy(r *web.Request) *web.Response {
	resource := Named(r.PathValue("resource"))
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		before, err := current(ctx, resource.Table, id)
		if err != nil {
			return err
		}
		if resource.Keep != nil {
			if err := resource.Keep(ctx, id); err != nil {
				return err
			}
		}
		if err := actions.Audit(ctx, actions.Change{Action: "deleted", Entity: resource.Slug, ID: id, Old: before}); err != nil {
			return err
		}
		_, err = db.Exec(ctx, `DELETE FROM `+resource.Table+` WHERE id = ? AND company_id = ?`, id, access.From(ctx).Company.ID)

		return err
	})
	if actions.IsRecordInUse(err) {
		if resource.hasActive() {
			return web.Invalid("delete", "Data ini sudah dipakai, jadi tidak dapat dihapus. Nonaktifkan saja lewat Ubah.")
		}

		return web.Invalid("delete", "Data ini sudah dipakai, jadi tidak dapat dihapus.")
	}
	if err != nil {
		return failed(resource, err)
	}

	return web.Back().With("status", resource.Singular+" dihapus.")
}
