package documents

import (
	"context"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/access"
	"app/actions"
	"app/models"
	"app/table"
)

// pick lists the documents that a new one can be made from.
func pick(r *web.Request, kind *actions.Kind) *web.Response {
	var kinds, statuses []string
	for _, source := range kind.Sources {
		kinds = append(kinds, source.Kind)
		statuses = append(statuses, source.Statuses...)
	}
	active := access.From(r)

	extra := ""
	switch kind.Slug {
	case "vendor_bill", "customer_invoice":
		// Leave out receipts and deliveries that are already billed in full.
		taker, returns := "vendor_bill", "purchase_return"
		if kind.Slug == "customer_invoice" {
			taker, returns = "customer_invoice", "sales_return"
		}
		extra = `AND EXISTS (
			SELECT 1 FROM document_lines AS line WHERE line.document_id = documents.id AND line.base_qty > COALESCE((
				SELECT SUM(taken.base_qty) FROM document_lines AS taken JOIN documents AS taker ON taker.id = taken.document_id
				WHERE taken.source_line_id = line.id AND taker.status NOT IN ('draft', 'submitted', 'held', 'rejected', 'cancelled', 'reversed')
					AND (taker.kind = '` + taker + `' OR (taker.kind = '` + returns + `' AND taken.target_id IS NULL))
			), 0))`
	case "vendor_advance", "customer_advance":
		extra = `AND documents.total > documents.settled`
	}

	rows, err := table.Query(r, `
		SELECT documents.id, documents.number, documents.doc_date, documents.reference, documents.status,
			COALESCE(customers.name, vendors.name) AS party, COALESCE(documents.customer_id, documents.vendor_id) AS party_id,
			warehouses.name AS warehouse
		FROM documents
		LEFT JOIN customers ON customers.id = documents.customer_id
		LEFT JOIN vendors ON vendors.id = documents.vendor_id
		LEFT JOIN warehouses ON warehouses.id = documents.warehouse_id
		WHERE documents.company_id = ? AND documents.kind IN (?) AND documents.status IN (?)
			AND (?::bigint IS NULL OR documents.branch_id IS NULL OR documents.branch_id = ?) `+extra+`
		ORDER BY documents.doc_date DESC, documents.id DESC LIMIT 200
	`, active.Company.ID, db.In(kinds), db.In(statuses), active.BranchID(), active.BranchID())
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Documents/Pick", inertia.Props{
		"kind":     kindProp(kind),
		"source":   actions.KindNamed(kinds[0]).Name,
		"multiple": kind.MultiSource,
		"rows":     rows,
	})
}

// Sources lists what an order or invoice can start from, for kinds that can also be typed in from scratch.
func Sources(r *web.Request) *web.Response {
	kind := actions.KindNamed(r.PathValue("kind"))
	if len(kind.Sources) == 0 {
		return web.Redirect(path(kind.Slug, "create"))
	}

	return pick(r, kind)
}

// pickParty asks whose bills to settle.
func pickParty(r *web.Request, kind *actions.Kind) *web.Response {
	source := "vendors"
	if kind.Party == "customer" {
		source = "customers"
	}

	rows, err := table.Query(r, `
		SELECT party.id, party.code, party.name,
			COALESCE(SUM(documents.total - documents.settled) FILTER (WHERE documents.kind IN (?)), 0) AS open,
			COUNT(documents.id) FILTER (WHERE documents.kind IN (?)) AS documents,
			MIN(documents.due_date) FILTER (WHERE documents.kind IN (?)) AS due_date
		FROM `+source+` AS party
		LEFT JOIN documents ON documents.`+kind.Party+`_id = party.id AND documents.status IN ('posted', 'partial')
		WHERE party.company_id = ? AND party.is_active
		GROUP BY party.id ORDER BY open DESC, party.name
	`, db.In(kind.Targets), db.In(kind.Targets), db.In(kind.Targets), access.From(r).Company.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Documents/PickParty", inertia.Props{
		"kind":  kindProp(kind),
		"party": kind.Party,
		"rows":  rows,
	})
}

func partyName(ctx context.Context, doc models.Document) (string, error) {
	rows, err := db.Select[string](ctx, `
		SELECT name FROM vendors WHERE id = ? AND company_id = ? UNION ALL SELECT name FROM customers WHERE id = ? AND company_id = ?
	`, doc.VendorID, access.From(ctx).Company.ID, doc.CustomerID, access.From(ctx).Company.ID)
	if err != nil || len(rows) == 0 {
		return "", err
	}

	return rows[0], nil
}

func short(value numeric.Decimal) string {
	for places := range 4 {
		if rounded := value.Round(places); rounded.Equal(value) {
			return rounded.String()
		}
	}

	return value.String()
}

type labelled struct {
	products, units, accounts, taxes, targets map[int64]string
}

func labelsOf(ctx context.Context, lines []models.DocumentLine) (found labelled, err error) {
	column := func(pick func(models.DocumentLine) *int64) []*int64 {
		ids := make([]*int64, len(lines))
		for i, line := range lines {
			ids[i] = pick(line)
		}

		return ids
	}

	for _, lookup := range []struct {
		into         *map[int64]string
		source, name string
		ids          []*int64
	}{
		{&found.products, "products", "sku || ' - ' || name", column(func(line models.DocumentLine) *int64 { return line.ProductID })},
		{&found.units, "uoms", "code", column(func(line models.DocumentLine) *int64 { return line.UOMID })},
		{&found.accounts, "chart_of_accounts", "code || ' - ' || name", column(func(line models.DocumentLine) *int64 { return line.AccountID })},
		{&found.taxes, "tax_codes", "code", column(func(line models.DocumentLine) *int64 { return line.TaxCodeID })},
		{&found.targets, "documents", "number || COALESCE(' (' || reference || ')', '')", column(func(line models.DocumentLine) *int64 { return line.TargetID })},
	} {
		if *lookup.into, err = names(ctx, lookup.source, lookup.name, lookup.ids); err != nil {
			return found, err
		}
	}

	return found, nil
}

func at(names map[int64]string, id *int64) any {
	if id == nil {
		return nil
	}

	return names[*id]
}

// lineRow is what the form starts a line with.
func lineRow(ctx context.Context, kind *actions.Kind, line models.DocumentLine, labels labelled) table.Row {
	row := table.Row{
		"id": line.ID, "source_line_id": line.SourceLineID, "target_id": line.TargetID,
		"product_id": line.ProductID, "account_id": line.AccountID, "description": line.Description, "uom_id": line.UOMID,
		"qty": short(line.Qty), "damaged_qty": short(line.DamagedQty), "discount_percent": short(line.DiscountPercent),
		"tax_code_id": line.TaxCodeID, "withholding_code_id": line.WithholdingCodeID,
		"amount": short(line.Amount), "withheld": short(line.Withheld), "debit": short(line.Debit), "credit": short(line.Credit),
		"label": at(labels.products, line.ProductID), "uom": at(labels.units, line.UOMID),
	}
	if line.CountedQty != nil {
		row["counted_qty"] = short(*line.CountedQty)
	}
	if line.SystemQty != nil {
		row["system_qty"] = short(*line.SystemQty)
	}
	if !actions.HidesCost(ctx, kind.Slug) {
		row["unit_price"] = short(line.UnitPrice)
	}

	return row
}

// sourceLines starts a new document from what is left of its sources.
func sourceLines(ctx context.Context, kind *actions.Kind, sources []models.Document) ([]table.Row, error) {
	rows := []table.Row{}
	for _, source := range sources {
		if !slices.ContainsFunc(kind.Sources, func(s actions.Source) bool { return s.Kind == source.Kind }) {
			return nil, &web.Error{Status: 404}
		}
		lines, err := actions.LinesOf(ctx, source.ID)
		if err != nil {
			return nil, err
		}
		left, err := actions.Remaining(ctx, kind.Slug, lines)
		if err != nil {
			return nil, err
		}
		labels, err := labelsOf(ctx, lines)
		if err != nil {
			return nil, err
		}

		for _, line := range lines {
			remaining := left[line.ID].Div(line.Factor, 4)
			if line.ProductID == nil || remaining.Sign() <= 0 {
				continue
			}

			row := lineRow(ctx, kind, line, labels)
			row["id"] = 0
			row["source_line_id"] = line.ID
			row["target_id"] = nil
			row["left"] = short(remaining)
			row["qty"] = short(remaining)
			row["damaged_qty"] = ""
			row["origin"] = source.Number
			if kind.Slug == "sales_return" || kind.Slug == "purchase_return" {
				row["qty"] = ""
			}
			rows = append(rows, row)
		}
	}

	return rows, nil
}

// targetLines lists the open bills or invoices of a party, with what the draft already allocates.
func targetLines(ctx context.Context, kind *actions.Kind, doc models.Document, current []models.DocumentLine) ([]table.Row, error) {
	open, err := actions.Visible(ctx).
		WhereEq("vendor_id", doc.VendorID).WhereEq("customer_id", doc.CustomerID).
		WhereIn("kind", slices.Concat(kind.Targets, kind.Notes)).WhereIn("status", []string{"posted", "partial"}).
		OrderBy("due_date").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}

	rows := make([]table.Row, len(open))
	for i, target := range open {
		rows[i] = table.Row{
			"id": 0, "target_id": target.ID, "label": actions.NumberOf(target), "reference": target.Reference,
			"due_date": target.DueDate, "left": short(target.Open()), "note": slices.Contains(kind.Notes, target.Kind),
			"amount": "", "withheld": "", "qty": "0",
		}
		for _, line := range current {
			if line.TargetID != nil && *line.TargetID == target.ID {
				rows[i]["id"] = line.ID
				rows[i]["amount"] = short(line.Amount)
				if !line.Withheld.IsZero() {
					rows[i]["withheld"] = short(line.Withheld)
				}
			}
		}
	}

	return rows, nil
}

func draftLines(ctx context.Context, kind *actions.Kind, doc *models.Document) ([]table.Row, error) {
	lines, err := actions.LinesOf(ctx, doc.ID)
	if err != nil {
		return nil, err
	}
	if len(kind.Targets) > 0 {
		return targetLines(ctx, kind, *doc, lines)
	}

	labels, err := labelsOf(ctx, lines)
	if err != nil {
		return nil, err
	}
	rows := make([]table.Row, len(lines))
	for i, line := range lines {
		rows[i] = lineRow(ctx, kind, line, labels)
	}

	return rows, nil
}
