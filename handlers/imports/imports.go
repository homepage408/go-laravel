// Package imports fills master data and opening stock from spreadsheets, after showing what will happen.
package imports

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/actions"
	"app/handlers/bank"
	"app/handlers/documents"
	"app/handlers/master"
	"app/models"
	"app/table"
)

const openingStock = "opening-stock"

// importer is something that rows can become.
type importer struct {
	slug, name, permission, back string
	fields                       []master.Field
	resource                     *master.Resource
}

func named(slug string) *importer {
	if slug == openingStock {
		return &importer{slug: slug, name: "Stok awal", permission: access.Manage("stock_adjustment"), back: "/documents/stock_adjustment", fields: master.OpeningStockFields}
	}
	resource := master.Named(slug)
	if resource == nil || !resource.Importable {
		return nil
	}

	return &importer{slug: slug, name: resource.Name, permission: resource.Manage, back: "/master/" + slug, resource: resource}
}

// Allowed checks the permission of the kind in the URL.
type Allowed struct{}

func (Allowed) Handle(r *web.Request, next web.Next) *web.Response {
	kind := named(r.PathValue("import"))
	if kind == nil {
		return web.Abort(http.StatusNotFound)
	}
	// Opening stock sets costs, so it also needs the permission to see them.
	if !access.From(r).Can(kind.permission) || (kind.slug == openingStock && !access.From(r).Can(access.CostView)) {
		return web.Abort(http.StatusForbidden)
	}

	return next(r)
}

func (i *importer) form(ctx context.Context) ([]master.Field, []table.Field, error) {
	fields := i.fields
	if i.resource != nil {
		fields = i.resource.Visible(ctx)
	}
	form, err := master.Form(ctx, fields)

	return fields, form, err
}

func Create(r *web.Request) *web.Response {
	kind := named(r.PathValue("import"))
	_, form, err := kind.form(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Import", inertia.Props{"kind": props(kind), "columns": columns(form)})
}

func props(kind *importer) inertia.Props {
	return inertia.Props{"slug": kind.slug, "name": kind.name, "back": kind.back}
}

func columns(form []table.Field) []inertia.Props {
	list := make([]inertia.Props, len(form))
	for i, field := range form {
		list[i] = inertia.Props{"name": field.Name, "label": field.Label, "required": field.Required, "type": field.Type}
	}

	return list
}

// ShowTemplate gives an empty spreadsheet with the right headers.
func ShowTemplate(r *web.Request) *web.Response {
	kind := named(r.PathValue("import"))
	_, form, err := kind.form(r)
	if err != nil {
		return web.Fail(err)
	}
	header := table.Table{}
	for _, field := range form {
		header.Columns = append(header.Columns, table.Column{Key: field.Name, Label: field.Label})
	}
	content, err := header.Template()
	if err != nil {
		return web.Fail(err)
	}

	return web.Attachment("templat-"+kind.slug+".xlsx", bytes.NewReader(content))
}

// row is what the preview shows and the import later saves.
type row struct {
	Line   int            `json:"line"`
	Values map[string]any `json:"values"`
	Errors []string       `json:"errors"`
}

type Form struct {
	File *web.Upload `json:"file"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.File, rule.Required, rule.Extensions("csv", "xlsx"), rule.Max(5<<10)))
}

// Store reads the file and keeps its rows for the preview. Nothing else is saved yet.
func Store(r *web.Request) *web.Response {
	kind := named(r.PathValue("import"))
	upload, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	sheet, err := bank.ReadUpload(upload.File)
	if err != nil {
		return web.Invalid("file", err.Error())
	}
	if len(sheet.Rows) < 2 {
		return web.Invalid("file", "File ini tidak punya baris data.")
	}

	_, form, err := kind.form(r)
	if err != nil {
		return web.Fail(err)
	}
	places := map[string]int{}
	for i, label := range sheet.Rows[0] {
		for _, field := range form {
			if strings.EqualFold(label, field.Label) || strings.EqualFold(label, field.Name) {
				places[field.Name] = i
			}
		}
	}
	for _, field := range form {
		if _, ok := places[field.Name]; field.Required && field.Default == nil && !ok {
			return web.Invalid("file", "Kolom \""+field.Label+"\" tidak ada di baris pertama. Pakai templatnya supaya judulnya tepat.")
		}
	}

	rows := make([]row, len(sheet.Rows)-1)
	for i, cells := range sheet.Rows[1:] {
		rows[i] = row{Line: i + 2, Values: map[string]any{}}
		for _, field := range form {
			index, ok := places[field.Name]
			if !ok || index >= len(cells) {
				if field.Type == "bool" {
					rows[i].Values[field.Name] = field.Default == true
				} else if field.Default != nil {
					rows[i].Values[field.Name] = field.Default
				}
				continue
			}
			rows[i].Values[field.Name] = read(sheet, field, cells[index])
		}
	}
	encoded, err := json.Marshal(rows)
	if err != nil {
		return web.Fail(err)
	}
	draft := models.Import{CompanyID: access.From(r).Company.ID, Kind: kind.slug, Rows: encoded, CreatedBy: access.From(r).User.ID}
	if err := model.Create(r, &draft); err != nil {
		return web.Fail(err)
	}

	return web.Redirect(fmt.Sprintf("/imports/%s/%d", kind.slug, draft.ID))
}

// read turns a cell into what the form of the same record would send.
func read(sheet table.Sheet, field table.Field, cell string) any {
	switch field.Type {
	case "money", "qty", "percent", "integer":
		return sheet.Number(cell)
	case "date":
		return sheet.Date(cell)
	case "bool":
		return !slices.Contains([]string{"tidak", "false", "0", "no", "nonaktif"}, strings.ToLower(cell))
	case "select":
		for _, option := range field.Options {
			label := option.Text("label")
			code, _, _ := strings.Cut(label, " - ")
			if cell != "" && (strings.EqualFold(cell, label) || strings.EqualFold(cell, code)) {
				return option["value"]
			}
		}
	}

	return cell
}

func find(r *web.Request) (*importer, models.Import, []row, error) {
	kind := named(r.PathValue("import"))
	id, err := r.PathInt("id")
	if err != nil {
		return kind, models.Import{}, nil, err
	}
	draft, err := model.Query[models.Import]().
		WhereEq("id", id).WhereEq("company_id", access.From(r).Company.ID).WhereEq("created_by", access.From(r).User.ID).WhereEq("kind", kind.slug).First(r)
	if err != nil {
		return kind, draft, nil, err
	}
	var rows []row

	return kind, draft, rows, json.Unmarshal(draft.Rows, &rows)
}

// check validates every row against today's data, including codes that already exist or appear twice.
func (i *importer) check(ctx context.Context, rows []row) ([]master.Values, int, error) {
	fields, form, err := i.form(ctx)
	if err != nil {
		return nil, 0, err
	}
	key := ""
	taken := map[string]bool{}
	if i.resource != nil {
		key = fields[0].Name
		existing, err := db.Select[string](ctx, `SELECT `+key+` FROM `+i.resource.Table+` WHERE company_id = ?`, access.From(ctx).Company.ID)
		if err != nil {
			return nil, 0, err
		}
		for _, code := range existing {
			taken[strings.ToUpper(code)] = true
		}
	}

	parsed := make([]master.Values, len(rows))
	wrong := 0
	seen := map[string]bool{}
	for j := range rows {
		values, errors := master.Parse(fields, form, rows[j].Values)
		rows[j].Errors = []string{}
		for _, failure := range errors {
			rows[j].Errors = append(rows[j].Errors, failure.Messages...)
		}
		id := fmt.Sprint(values.ID("warehouse_id"), "/", values.ID("product_id"))
		if key != "" {
			id = values.Text(key)
			if taken[id] {
				rows[j].Errors = append(rows[j].Errors, fields[0].Label+" ini sudah ada.")
			}
		}
		if seen[id] {
			rows[j].Errors = append(rows[j].Errors, "Muncul dua kali di file ini.")
		}
		seen[id] = true
		if len(rows[j].Errors) > 0 {
			wrong++
		}
		parsed[j] = values
	}

	return parsed, wrong, nil
}

func Show(r *web.Request) *web.Response {
	kind, draft, rows, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	_, form, err := kind.form(r)
	if err != nil {
		return web.Fail(err)
	}
	_, wrong, err := kind.check(r, rows)
	if err != nil {
		return web.Fail(err)
	}

	// Show rows with errors first, and options by their label.
	slices.SortStableFunc(rows, func(a, b row) int { return min(1, len(b.Errors)) - min(1, len(a.Errors)) })
	shown := rows[:min(len(rows), 200)]
	for _, line := range shown {
		for _, field := range form {
			for _, option := range field.Options {
				if fmt.Sprint(option["value"]) == fmt.Sprint(line.Values[field.Name]) {
					line.Values[field.Name] = option["label"]

					break
				}
			}
		}
	}

	return inertia.Render("ImportPreview", inertia.Props{
		"kind": props(kind), "id": draft.ID, "columns": columns(form), "rows": shown, "total": len(rows), "wrong": wrong, "completed": draft.CompletedAt != nil,
	})
}

// Update saves every row, or none of them.
func Update(r *web.Request) *web.Response {
	kind, _, rows, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		draft, err := model.Query[models.Import]().WhereEq("id", id).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if draft.CompletedAt != nil {
			return &actions.Problem{Field: "import", Message: "File ini sudah diimpor."}
		}
		parsed, wrong, err := kind.check(ctx, rows)
		if err != nil {
			return err
		}
		if wrong > 0 {
			return &actions.Problem{Field: "import", Message: fmt.Sprintf("Masih ada %d baris yang salah. Perbaiki filenya lalu unggah lagi.", wrong)}
		}

		if kind.resource != nil {
			for _, values := range parsed {
				if _, err := master.Write(ctx, kind.resource.Table, 0, values); err != nil {
					return err
				}
			}
		} else if err := draftOpeningStock(ctx, draft.ID, parsed); err != nil {
			return err
		}

		draft.CompletedAt = new(date.Now(ctx).UTC())
		if err := model.Save(ctx, &draft); err != nil {
			return err
		}

		return actions.Audit(ctx, actions.Change{Action: "imported", Entity: kind.slug, ID: draft.ID, New: map[string]any{"rows": len(parsed)}})
	})
	if db.IsUniqueViolation(err) {
		return web.Invalid("import", "Ada data yang sama dengan yang sudah tersimpan, misalnya barcode.")
	}
	if err != nil {
		return documents.Failed(err)
	}
	message := fmt.Sprintf("%d baris diimpor.", len(rows))
	if kind.slug == openingStock {
		message = "Draf penyesuaian stok dibuat. Buka dan ajukan supaya stoknya masuk."
	}

	return web.Redirect(kind.back).With("status", message)
}

// draftOpeningStock makes one adjustment per warehouse, which still goes past an approver.
func draftOpeningStock(ctx context.Context, importID int64, rows []master.Values) error {
	lines := map[int64][]actions.LineForm{}
	var warehouses []int64
	for _, values := range rows {
		warehouse := values.ID("warehouse_id")
		if _, ok := lines[warehouse]; !ok {
			warehouses = append(warehouses, warehouse)
		}
		product := values.ID("product_id")
		qty, _ := values["qty"].(numeric.Decimal)
		cost, _ := values["unit_price"].(numeric.Decimal)
		lines[warehouse] = append(lines[warehouse], actions.LineForm{ProductID: &product, Qty: qty, UnitPrice: &cost})
	}

	for _, warehouse := range warehouses {
		if _, err := actions.SaveDocument(ctx, actions.KindNamed("stock_adjustment"), 0, actions.DocumentForm{
			Key: fmt.Sprintf("import:%d:%d", importID, warehouse), DocDate: actions.Today(ctx), WarehouseID: &warehouse,
			Variant: "opening", Notes: "Stok awal dari file impor", Lines: lines[warehouse],
		}); err != nil {
			return err
		}
	}

	return nil
}
