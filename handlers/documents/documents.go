// Package documents serves the pages of every kind of business document.
package documents

import (
	"crypto/rand"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/actions"
	"app/models"
	"app/table"
)

const perPage = 25

// Viewable and Manageable check the permission of the kind in the URL.
type (
	Viewable   struct{}
	Manageable struct{}
)

func (Viewable) Handle(r *web.Request, next web.Next) *web.Response {
	return guard(r, next, access.View)
}

func (Manageable) Handle(r *web.Request, next web.Next) *web.Response {
	return guard(r, next, access.Manage)
}

func guard(r *web.Request, next web.Next, permission func(string) string) *web.Response {
	kind := actions.KindNamed(r.PathValue("kind"))
	if kind == nil {
		return web.Abort(http.StatusNotFound)
	}
	if !access.From(r).Can(permission(kind.Slug)) {
		return web.Abort(http.StatusForbidden)
	}

	return next(r)
}

func path(kind string, parts ...any) string {
	url := "/documents/" + kind
	for _, part := range parts {
		url += "/" + fmt.Sprint(part)
	}

	return url
}

func kindProp(kind *actions.Kind) inertia.Props {
	return inertia.Props{"slug": kind.Slug, "name": kind.Name, "href": path(kind.Slug)}
}

// find loads the document in the URL, or answers 404 when it belongs to someone else.
func find(r *web.Request) (*actions.Kind, *models.Document, error) {
	kind := actions.KindNamed(r.PathValue("kind"))
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return nil, nil, &web.Error{Status: http.StatusNotFound}
	}
	doc, err := actions.Visible(r).WhereEq("kind", kind.Slug).WhereEq("id", id).First(r)

	return kind, &doc, err
}

func Failed(err error) *web.Response {
	if found, ok := actions.AsProblem(err); ok {
		return web.Invalid(found.Field, found.Message)
	}

	return web.Fail(err)
}

type filters struct {
	Q      string `json:"q"`
	Status string `json:"status"`
	From   string `json:"from"`
	To     string `json:"to"`
	Page   int    `json:"page"`
}

func (f *filters) day(text string) (*date.Date, bool) {
	if text == "" {
		return nil, true
	}
	day, err := date.Parse(text)

	return &day, err == nil
}

func Index(r *web.Request) *web.Response {
	kind := actions.KindNamed(r.PathValue("kind"))
	active := access.From(r)
	filter, err := r.Query[filters]()
	if err != nil {
		return web.Fail(err)
	}
	from, fromOK := filter.day(filter.From)
	to, toOK := filter.day(filter.To)
	if !fromOK || !toOK {
		return web.Abort(http.StatusBadRequest)
	}
	filter.Page = max(1, filter.Page)

	where := `WHERE documents.company_id = ? AND documents.kind = ?`
	args := []any{active.Company.ID, kind.Slug}
	if branch := active.BranchID(); branch != nil {
		where += ` AND (documents.branch_id IS NULL OR documents.branch_id = ?)`
		args = append(args, *branch)
	}
	if filter.Status != "" {
		where += ` AND documents.status = ?`
		args = append(args, filter.Status)
	}
	if from != nil {
		where += ` AND documents.doc_date >= ?`
		args = append(args, *from)
	}
	if to != nil {
		where += ` AND documents.doc_date <= ?`
		args = append(args, *to)
	}
	if filter.Q != "" {
		where += ` AND (documents.number ILIKE ? OR documents.reference ILIKE ? OR customers.name ILIKE ? OR vendors.name ILIKE ? OR documents.notes ILIKE ?)`
		pattern := table.Like(filter.Q)
		args = append(args, pattern, pattern, pattern, pattern, pattern)
	}

	rows, err := table.Query(r, `
		SELECT documents.id, COALESCE(documents.number, 'Draf #' || documents.id) AS number, documents.doc_date, documents.due_date,
			COALESCE(customers.name, vendors.name) AS party, warehouses.name AS warehouse, documents.reference, documents.notes,
			documents.total, documents.total - documents.settled AS open, documents.status, users.name AS creator,
			COUNT(*) OVER () AS matches
		FROM documents
		LEFT JOIN customers ON customers.id = documents.customer_id
		LEFT JOIN vendors ON vendors.id = documents.vendor_id
		LEFT JOIN warehouses ON warehouses.id = documents.warehouse_id
		JOIN users ON users.id = documents.created_by
		`+where+`
		ORDER BY documents.doc_date DESC, documents.id DESC
		LIMIT ? OFFSET ?
	`, append(args, perPage, (filter.Page-1)*perPage)...)
	if err != nil {
		return web.Fail(err)
	}

	matches := int64(0)
	hidden := actions.HidesCost(r, kind.Slug)
	for _, row := range rows {
		matches, _ = row["matches"].(int64)
		delete(row, "matches")
		if hidden {
			delete(row, "total")
			delete(row, "open")
		}
		row["href"] = path(kind.Slug, row["id"])
	}

	return inertia.Render("Documents/Index", inertia.Props{
		"kind":      kindProp(kind),
		"table":     table.Table{Columns: listColumns(kind, hidden), Rows: rows},
		"filters":   filter,
		"pages":     (matches + perPage - 1) / perPage,
		"matches":   matches,
		"canCreate": active.Can(access.Manage(kind.Slug)),
		"canImport": kind.Slug == "stock_adjustment" && access.From(r).Can(access.Manage(kind.Slug)) && access.From(r).Can(access.CostView),
	})
}

func listColumns(kind *actions.Kind, hidden bool) []table.Column {
	columns := []table.Column{
		{Key: "number", Label: "Nomor", Type: table.Code},
		{Key: "doc_date", Label: "Tanggal", Type: table.Date},
	}
	switch kind.Party {
	case "customer":
		columns = append(columns, table.Column{Key: "party", Label: "Pelanggan", Type: table.Text})
	case "vendor":
		columns = append(columns, table.Column{Key: "party", Label: "Vendor", Type: table.Text})
	}
	if slices.Contains([]string{"stock_adjustment", "stock_transfer", "stock_count", "purchase_request"}, kind.Slug) {
		columns = append(columns, table.Column{Key: "warehouse", Label: "Gudang", Type: table.Text})
	}
	if kind.Slug == "journal" || kind.Slug == "bank_transfer" {
		columns = append(columns, table.Column{Key: "notes", Label: "Keterangan", Type: table.Text, Secondary: true})
	}
	if slices.Contains(settleable, kind.Slug) {
		columns = append(columns, table.Column{Key: "due_date", Label: "Jatuh tempo", Type: table.Date, Secondary: true})
	}
	if !hidden {
		columns = append(columns, table.Column{Key: "total", Label: "Total", Type: table.Money, Secondary: true})
		if slices.Contains(settleable, kind.Slug) {
			columns = append(columns, table.Column{Key: "open", Label: "Sisa", Type: table.Money, Secondary: true})
		}
	}

	return append(columns,
		table.Column{Key: "creator", Label: "Dibuat oleh", Type: table.Text, Secondary: true},
		table.Column{Key: "status", Label: "Status", Type: table.Status},
	)
}

var settleable = []string{"vendor_bill", "expense_bill", "customer_invoice"}

type prefill struct {
	Sources []int64 `json:"sources"`
	Party   *int64  `json:"party"`
}

func Create(r *web.Request) *web.Response {
	kind := actions.KindNamed(r.PathValue("kind"))
	query, err := r.Query[prefill]()
	if err != nil {
		return web.Fail(err)
	}

	needsSource := len(kind.Sources) > 0 && !slices.Contains(kind.Lines, "product_id")
	if needsSource && len(query.Sources) == 0 {
		return pick(r, kind)
	}

	draft := models.Document{Kind: kind.Slug, DocDate: date.TodayIn(r, table.Jakarta)}
	lines := []table.Row{}
	switch {
	case len(query.Sources) > 0:
		sources, err := actions.Visible(r).WhereIn("id", query.Sources).OrderBy("id").Get(r)
		if err != nil {
			return web.Fail(err)
		}
		if len(sources) != len(query.Sources) {
			return web.Abort(http.StatusNotFound)
		}
		first := sources[0]
		draft.VendorID, draft.CustomerID, draft.BranchID = first.VendorID, first.CustomerID, first.BranchID
		draft.WarehouseID, draft.ToWarehouseID = first.WarehouseID, first.ToWarehouseID

		if len(kind.Targets) > 0 {
			lines, err = targetLines(r, kind, draft, nil)
		} else {
			lines, err = sourceLines(r, kind, sources)
		}
		if err != nil {
			return web.Fail(err)
		}
	case len(kind.Targets) > 0:
		if query.Party == nil {
			return pickParty(r, kind)
		}
		if kind.Party == "vendor" {
			draft.VendorID = query.Party
		} else {
			draft.CustomerID = query.Party
		}
		if lines, err = targetLines(r, kind, draft, nil); err != nil {
			return web.Fail(err)
		}
	}

	return form(r, kind, draft, lines, query.Sources)
}

func Edit(r *web.Request) *web.Response {
	kind, doc, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if doc.Status != "draft" && doc.Status != "rejected" {
		return web.Redirect(path(kind.Slug, doc.ID))
	}
	lines, err := draftLines(r, kind, doc)
	if err != nil {
		return web.Fail(err)
	}

	return form(r, kind, *doc, lines, nil)
}

func form(r *web.Request, kind *actions.Kind, doc models.Document, lines []table.Row, sources []int64) *web.Response {
	header, err := headerFields(r, kind, doc.VendorID)
	if err != nil {
		return web.Fail(err)
	}
	columns, err := lineFields(r, kind)
	if err != nil {
		return web.Fail(err)
	}
	party, err := partyName(r, doc)
	if err != nil {
		return web.Fail(err)
	}
	if kind.Party != "" && (len(sources) > 0 || doc.SourceID != nil) {
		header = slices.DeleteFunc(header, func(field Field) bool {
			return field.Name == "customer_id" || (field.Name == "vendor_id" && doc.VendorID != nil && doc.ID == 0)
		})
	}

	var pickable []inertia.Props
	if doc.ID == 0 && len(sources) == 0 {
		for _, source := range kind.Sources {
			pickable = append(pickable, inertia.Props{"name": actions.KindNamed(source.Kind).Name, "href": path(kind.Slug, "sources")})
		}
	}

	return inertia.Render("Documents/Form", inertia.Props{
		"kind":      kindProp(kind),
		"document":  doc,
		"title":     formTitle(kind, doc),
		"party":     party,
		"fields":    header,
		"columns":   columns,
		"overrides": append([]string{"qty", "damaged_qty", "description", "counted_qty"}, kind.Overrides...),
		"lines":     lines,
		"sources":   sources,
		"formKey":   rand.Text(),
		"pickable":  pickable,
		// Only kinds with a product or account per line let people add lines themselves.
		"canAddLines": slices.Contains(kind.Lines, "product_id") || slices.Contains(kind.Lines, "account_id"),
		"hasLines":    len(kind.Lines) > 0 && !(kind.Slug == "stock_count" && doc.ID == 0),
	})
}

func formTitle(kind *actions.Kind, doc models.Document) string {
	if doc.ID == 0 {
		return kind.Name + " baru"
	}

	return "Ubah " + actions.NumberOf(doc)
}

type Form struct {
	actions.DocumentForm
	Submit bool `json:"submit"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Notes, rule.Max(1000)),
		rule.Field(&f.Reference, rule.Max(100)),
		rule.Field(&f.TaxInvoiceNo, rule.Max(40)),
		rule.Field(&f.WithholdingNo, rule.Max(40)),
		rule.Field(&f.Total, rule.DecimalBetween(0, 2), rule.Min(0), rule.Max(1_000_000_000_000)),
		rule.Field(&f.Lines, rule.Max(5000)),
	)
}

func Store(r *web.Request) *web.Response {
	return save(r, actions.KindNamed(r.PathValue("kind")), 0)
}

func Update(r *web.Request) *web.Response {
	kind, doc, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	return save(r, kind, doc.ID)
}

func save(r *web.Request, kind *actions.Kind, id int64) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if id == 0 && (form.Key == "" || len(form.Key) > 64) {
		return web.Invalid("form_key", "Muat ulang halaman ini, lalu coba lagi.")
	}
	if message := checkLines(form.Lines); message != "" {
		return web.Invalid("lines", message)
	}

	doc, err := actions.SaveDocument(r, kind, id, form.DocumentForm)
	if err != nil {
		return Failed(err)
	}
	status := "Draf disimpan."
	if form.Submit {
		if err := actions.Submit(r, doc.ID); err != nil {
			found, ok := actions.AsProblem(err)
			if !ok {
				return web.Fail(err)
			}

			// The draft is safe, so show it with what still has to be fixed.
			return web.Redirect(path(kind.Slug, doc.ID)).With("problem", "Draf tersimpan, tetapi belum dapat diajukan. "+found.Message)
		}
		status = kind.Name + " disimpan dan diajukan."
	}

	return web.Redirect(path(kind.Slug, doc.ID)).With("status", status)
}

// checkLines keeps numbers within what the database can hold.
func checkLines(lines []actions.LineForm) string {
	for i, line := range lines {
		price, counted := numeric.Decimal{}, numeric.Decimal{}
		if line.UnitPrice != nil {
			price = *line.UnitPrice
		}
		if line.CountedQty != nil {
			counted = *line.CountedQty
		}

		for _, number := range []struct {
			value  numeric.Decimal
			places int
		}{
			{line.Qty, 4}, {line.DamagedQty, 4}, {counted, 4}, {price, 4}, {line.DiscountPercent, 4},
			{line.Amount, 2}, {line.Withheld, 2}, {line.Debit, 2}, {line.Credit, 2},
		} {
			if number.value.Abs().Cmp(numeric.FromInt(1_000_000_000_000)) > 0 {
				return fmt.Sprintf("Angka di baris %d terlalu besar.", i+1)
			}
			if !number.value.Round(number.places).Equal(number.value) {
				return fmt.Sprintf("Angka di baris %d punya terlalu banyak desimal.", i+1)
			}
		}
		if price.Sign() < 0 {
			return fmt.Sprintf("Harga di baris %d tidak boleh minus.", i+1)
		}
		if line.DiscountPercent.Sign() < 0 || line.DiscountPercent.Cmp(numeric.FromInt(100)) > 0 {
			return fmt.Sprintf("Diskon di baris %d harus antara 0 dan 100.", i+1)
		}
		if utf8.RuneCountInString(line.Description) > 255 {
			return fmt.Sprintf("Keterangan di baris %d terlalu panjang.", i+1)
		}
	}

	return ""
}
