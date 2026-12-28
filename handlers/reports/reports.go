package reports

import (
	"bytes"
	"encoding/json"
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/access"
	"app/jobs"
	"app/models"
	"app/reports"
	"app/table"
)

const (
	// screenRows is how much of a long report the page shows. The export has everything.
	screenRows = 1000
	// directRows is how long a report may be to download right away.
	directRows = 5000
	keepFor    = 24 * time.Hour
)

// Viewable checks the permission of the report in the URL.
type Viewable struct{}

func (Viewable) Handle(r *web.Request, next web.Next) *web.Response {
	report := reports.Named(r.PathValue("report"))
	if report == nil {
		return web.Abort(http.StatusNotFound)
	}
	if !access.From(r).Can(report.Permission) {
		return web.Abort(http.StatusForbidden)
	}

	return next(r)
}

func Index(r *web.Request) *web.Response {
	list := []inertia.Props{}
	for _, report := range reports.All {
		if access.From(r).Can(report.Permission) {
			list = append(list, inertia.Props{"slug": report.Slug, "name": report.Name, "section": report.Section, "description": report.Description})
		}
	}
	exports, err := table.Query(r, `
		SELECT id, report, format, status, created_at, expires_at FROM exports
		WHERE user_id = ? AND company_id = ? AND expires_at > NOW() AT TIME ZONE 'UTC' ORDER BY id DESC LIMIT 20
	`, access.From(r).User.ID, access.From(r).Company.ID)
	if err != nil {
		return web.Fail(err)
	}
	for _, export := range exports {
		if report := reports.Named(export.Text("report")); report != nil {
			export["report"] = report.Name
		}
	}

	return inertia.Render("Reports/Index", inertia.Props{"reports": list, "exports": exports})
}

func Show(r *web.Request) *web.Response {
	report := reports.Named(r.PathValue("report"))
	params, err := r.Query[reports.Params]()
	if err != nil {
		return web.Fail(err)
	}

	result := reports.Result{}
	ready := report.Ready(params)
	if ready {
		if result, err = report.Build(r, params); err != nil {
			return web.Fail(err)
		}
	}
	count := len(result.Rows)
	result.Rows = result.Rows[:min(count, screenRows)]
	filters, err := filtersOf(r, report)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Reports/Show", inertia.Props{
		"report":  inertia.Props{"slug": report.Slug, "name": report.Name, "description": report.Description},
		"fields":  filters,
		"params":  report.Defaults(r, params),
		"ready":   ready,
		"table":   result.Table,
		"notes":   result.Notes,
		"count":   count,
		"hidden":  count - len(result.Rows),
		"queries": r.URL.RawQuery,
	})
}

func filtersOf(r *web.Request, report *reports.Report) ([]table.Field, error) {
	company := access.From(r).Company.ID
	fields := []table.Field{}
	for _, name := range report.Filters {
		field := map[string]table.Field{
			"from":         {Label: "Dari", Type: "date"},
			"to":           {Label: "Sampai", Type: "date"},
			"product_id":   {Label: "Produk", Type: "select"},
			"warehouse_id": {Label: "Gudang", Type: "select", Hint: "Semua gudang"},
			"account_id":   {Label: "Akun", Type: "select"},
			"group":        {Label: "Kelompokkan", Type: "select", Options: report.Groups},
			"days":         {Label: "Tidak keluar selama (hari)", Type: "integer"},
		}[name]
		field.Name = name
		field.Required = report.Requires == name

		source := map[string]string{
			"product_id":   `SELECT id AS value, sku || ' - ' || name AS label FROM products WHERE company_id = ? AND type = 'goods' ORDER BY name`,
			"warehouse_id": `SELECT id AS value, code || ' - ' || name AS label FROM warehouses WHERE company_id = ? ORDER BY name`,
			"account_id":   `SELECT id AS value, code || ' - ' || name AS label FROM chart_of_accounts WHERE company_id = ? AND NOT is_group ORDER BY code`,
		}[name]
		if source != "" {
			var err error
			if field.Options, err = table.Query(r, source, company); err != nil {
				return nil, err
			}
		}
		fields = append(fields, field)
	}

	return fields, nil
}

type exportQuery struct {
	reports.Params
	Format string `json:"format"`
}

// Export downloads a report, or queues it when it is long.
func Export(r *web.Request) *web.Response {
	report := reports.Named(r.PathValue("report"))
	query, err := r.Query[exportQuery]()
	if err != nil {
		return web.Fail(err)
	}
	if (query.Format != "xlsx" && query.Format != "pdf") || !report.Ready(query.Params) {
		return web.Abort(http.StatusBadRequest)
	}

	result, err := report.Build(r, query.Params)
	if err != nil {
		return web.Fail(err)
	}
	if len(result.Rows) <= directRows {
		content, err := report.Render(r, query.Params, result, query.Format)
		if err != nil {
			return web.Fail(err)
		}

		return web.Attachment(report.Slug+"."+query.Format, bytes.NewReader(content))
	}

	active := access.From(r)
	filters := jobs.ExportFilters{Params: report.Defaults(r, query.Params)}
	if active.Branch != nil {
		filters.BranchID = active.Branch.ID
	}
	encoded, err := json.Marshal(filters)
	if err != nil {
		return web.Fail(err)
	}
	export := models.Export{
		CompanyID: active.Company.ID, UserID: active.User.ID, Report: report.Slug, Format: query.Format, Filters: encoded,
		Status: "queued", ExpiresAt: date.Now(r).UTC().Add(keepFor),
	}
	if err := model.Create(r, &export); err != nil {
		return web.Fail(err)
	}
	if _, err := queue.Dispatch(r, jobs.ExportReport{ExportID: export.ID}); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("reports.index").With("status", "Laporan ini panjang, jadi disiapkan di belakang layar. Unduhannya muncul di bawah.")
}

// Download gives an export to the person who asked for it, until it expires.
func Download(r *web.Request) *web.Response {
	id, err := r.PathInt("export")
	if err != nil {
		return web.Fail(err)
	}
	active := access.From(r)
	export, err := model.Query[models.Export]().
		WhereEq("id", id).WhereEq("user_id", active.User.ID).WhereEq("company_id", active.Company.ID).WhereEq("status", "ready").
		Where("expires_at", ">", date.Now(r).UTC()).First(r)
	if err != nil {
		return web.Fail(err)
	}
	if report := reports.Named(export.Report); report == nil || !active.Can(report.Permission) {
		return web.Abort(http.StatusForbidden)
	}

	return web.DiskDownload(storage.From(r), *export.Path, export.Report+"."+export.Format)
}
