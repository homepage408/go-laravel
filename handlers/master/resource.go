// Package master serves the records that documents refer to: products, partners, accounts, taxes, and rules.
package master

import (
	"context"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/access"
	"app/table"
)

type Field struct {
	table.Field
	Max     int
	Pattern *regexp.Regexp
	Invalid string
	// Min is the lowest number allowed. Numbers can't be negative unless it says so.
	Min numeric.Decimal
	// Needs hides the field from people without this permission.
	Needs string
	// Fixed names a query that finds out whether the value may no longer change. It takes the record's ID.
	Fixed string
	// Source lists the options.
	Source func(ctx context.Context) ([]table.Row, error)
}

type Resource struct {
	Slug     string
	Name     string
	Singular string
	Hint     string
	Table    string
	View     string
	Manage   string
	Fields   []Field
	Columns  []table.Column
	// Needs hides columns from people without a permission.
	Needs map[string]string
	// List selects the columns from the table, which it must call "record".
	List   string
	Search []string
	Order  string
	// Importable resources can be filled from a spreadsheet.
	Importable bool
	// Check runs before a record is saved. ID is 0 for a new one.
	Check func(ctx context.Context, id int64, values Values) error
	// Keep refuses to delete some records.
	Keep func(ctx context.Context, id int64) error
}

// Values holds typed input by field name. A missing optional value is nil.
type Values map[string]any

func (v Values) ID(name string) int64 {
	id, _ := v[name].(int64)

	return id
}

func (v Values) Text(name string) string {
	text, _ := v[name].(string)

	return text
}

func Named(slug string) *Resource {
	index := slices.IndexFunc(Resources, func(resource *Resource) bool { return resource.Slug == slug })
	if index < 0 {
		return nil
	}

	return Resources[index]
}

func (res *Resource) hasActive() bool {
	return slices.ContainsFunc(res.Fields, func(field Field) bool { return field.Name == "is_active" })
}

func (res *Resource) fields(ctx context.Context) []Field {
	return slices.DeleteFunc(slices.Clone(res.Fields), func(field Field) bool {
		return field.Needs != "" && !access.From(ctx).Can(field.Needs)
	})
}

func (res *Resource) columns(ctx context.Context) []table.Column {
	return slices.DeleteFunc(slices.Clone(res.Columns), func(column table.Column) bool {
		return res.Needs[column.Key] != "" && !access.From(ctx).Can(res.Needs[column.Key])
	})
}

// Form returns the fields with their options, ready for the page.
func Form(ctx context.Context, fields []Field) ([]table.Field, error) {
	form := make([]table.Field, len(fields))
	for i, field := range fields {
		if field.Source != nil {
			options, err := field.Source(ctx)
			if err != nil {
				return nil, err
			}
			field.Options = options
		}
		form[i] = field.Field
	}

	return form, nil
}

// Parse checks raw input against the fields. The messages name the field that is wrong.
func Parse(fields []Field, form []table.Field, input map[string]any) (Values, validation.Errors) {
	values := Values{}
	var errors validation.Errors

	for i, field := range fields {
		raw := strings.TrimSpace(text(input[field.Name]))
		reject := func(message string) {
			errors = append(errors, validation.FieldError{Field: field.Name, Messages: []string{message}})
		}
		if field.Type == "bool" {
			values[field.Name] = raw == "true" || raw == "1"
			continue
		}
		if raw == "" {
			values[field.Name] = nil
			if field.Required {
				reject(field.Label + " wajib diisi.")
			}
			if field.Default != nil && !field.Required {
				raw = text(field.Default)
			} else {
				continue
			}
		}

		switch field.Type {
		case "select":
			index := slices.IndexFunc(form[i].Options, func(option table.Row) bool { return text(option["value"]) == raw })
			if index < 0 {
				reject("Pilihan " + strings.ToLower(field.Label) + " tidak ada.")
				continue
			}
			values[field.Name] = form[i].Options[index]["value"]
		case "money", "qty", "percent", "integer":
			number, err := numeric.Parse(raw)
			places := map[string]int{"money": 2, "qty": 4, "percent": 4}[field.Type]
			switch {
			case err != nil:
				reject(field.Label + " harus berupa angka.")
			case !number.Round(places).Equal(number):
				reject(field.Label + " punya terlalu banyak desimal.")
			case number.Cmp(field.Min) < 0:
				reject(field.Label + " minimal " + field.Min.String() + ".")
			case field.Type == "percent" && number.Cmp(numeric.FromInt(100)) > 0:
				reject(field.Label + " maksimal 100.")
			case field.Max > 0 && number.Cmp(numeric.FromInt(int64(field.Max))) > 0, number.Cmp(numeric.FromInt(1_000_000_000_000)) > 0:
				reject(field.Label + " terlalu besar.")
			case field.Type == "integer":
				values[field.Name] = int64(number.Float64())
			default:
				values[field.Name] = number
			}
		case "date":
			day, err := date.Parse(raw)
			if err != nil {
				reject(field.Label + " harus berupa tanggal.")
				continue
			}
			values[field.Name] = day
		default:
			if field.Type == "code" {
				raw = strings.ToUpper(raw)
			}
			if utf8.RuneCountInString(raw) > field.Max {
				reject(field.Label + " terlalu panjang.")
				continue
			}
			if field.Pattern != nil && !field.Pattern.MatchString(raw) {
				reject(field.Invalid)
				continue
			}
			values[field.Name] = raw
		}
	}

	return values, errors
}

func text(value any) string {
	switch value := value.(type) {
	case nil:
		return ""
	case string:
		return value
	case bool:
		if value {
			return "true"
		}

		return "false"
	case float64:
		return numeric.MustParse(formatFloat(value)).String()
	}

	return toString(value)
}

// save writes the values and returns the record's ID.
func (res *Resource) save(ctx context.Context, id int64, values Values) (int64, error) {
	return Write(ctx, res.Table, id, values)
}

// Write inserts a record for the active company, or updates one that belongs to it.
func Write(ctx context.Context, tableName string, id int64, values Values) (int64, error) {
	columns := make([]string, 0, len(values))
	for name := range values {
		columns = append(columns, name)
	}
	slices.Sort(columns)
	args := make([]any, len(columns))
	for i, name := range columns {
		args[i] = values[name]
	}
	company := access.From(ctx).Company.ID

	if id == 0 {
		return db.SelectOne[int64](ctx, `
			INSERT INTO `+tableName+` (`+strings.Join(columns, ", ")+`, company_id, created_at, updated_at)
			VALUES (`+strings.Repeat("?, ", len(columns))+`?, NOW(), NOW()) RETURNING id
		`, append(args, company)...)
	}

	return db.SelectOne[int64](ctx, `
		UPDATE `+tableName+` SET `+strings.Join(columns, " = ?, ")+` = ?, updated_at = NOW()
		WHERE id = ? AND company_id = ? RETURNING id
	`, append(args, id, company)...)
}

// current loads a record of the active company with the columns of its fields.
func current(ctx context.Context, tableName string, id int64) (table.Row, error) {
	rows, err := table.Query(ctx, `SELECT * FROM `+tableName+` WHERE id = ? AND company_id = ?`, id, access.From(ctx).Company.ID)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, &web.Error{Status: http.StatusNotFound}
	}

	return rows[0], nil
}
