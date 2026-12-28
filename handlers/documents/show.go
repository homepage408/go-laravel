package documents

import (
	"context"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/access"
	"app/actions"
	"app/models"
	"app/table"
)

type fact struct {
	Label string `json:"label"`
	Value any    `json:"value"`
	Type  string `json:"type"`
	Href  string `json:"href,omitempty"`
}

type action struct {
	Name  string `json:"name"`
	Label string `json:"label"`
	Style string `json:"style"`
	// Asks lists what the user has to fill in: "reason", "date", or tax numbers.
	Asks    []string `json:"asks,omitempty"`
	Explain string   `json:"explain,omitempty"`
}

type link struct {
	Label string `json:"label"`
	Href  string `json:"href"`
}

func Show(r *web.Request) *web.Response {
	kind, doc, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	lines, err := actions.LinesOf(r, doc.ID)
	if err != nil {
		return web.Fail(err)
	}

	facts, err := factsOf(r, kind, doc)
	if err != nil {
		return web.Fail(err)
	}
	items, err := itemsOf(r, kind, doc, lines, false)
	if err != nil {
		return web.Fail(err)
	}
	allocations, err := allocationsOf(r, kind, doc, lines)
	if err != nil {
		return web.Fail(err)
	}
	available, err := actionsOf(r, kind, doc)
	if err != nil {
		return web.Fail(err)
	}
	related, err := relatedTo(r, doc)
	if err != nil {
		return web.Fail(err)
	}
	approvals, err := table.Query(r, `
		SELECT approvals.id, approvals.level, roles.name AS role, approvals.status, users.name AS decided_by, stand_in.name AS delegated_from,
			approvals.decided_at, approvals.note, approvals.round
		FROM approvals JOIN roles ON roles.slug = approvals.role
		LEFT JOIN users ON users.id = approvals.decided_by
		LEFT JOIN users AS stand_in ON stand_in.id = approvals.delegated_from
		WHERE approvals.document_id = ? ORDER BY approvals.round DESC, approvals.level
	`, doc.ID)
	if err != nil {
		return web.Fail(err)
	}
	history, err := table.Query(r, `
		SELECT id, action, user_name, reason, created_at FROM audit_logs
		WHERE company_id = ? AND entity_type = ? AND entity_id = ? ORDER BY id DESC LIMIT 50
	`, doc.CompanyID, doc.Kind, doc.ID)
	if err != nil {
		return web.Fail(err)
	}
	attachments, err := table.Query(r, `
		SELECT attachments.id, attachments.name, attachments.size, users.name AS creator, attachments.created_at
		FROM attachments JOIN users ON users.id = attachments.created_by WHERE document_id = ? ORDER BY attachments.id
	`, doc.ID)
	if err != nil {
		return web.Fail(err)
	}
	journal, err := journalOf(r, doc)
	if err != nil {
		return web.Fail(err)
	}

	active := access.From(r)
	hidden := actions.HidesCost(r, kind.Slug)

	return inertia.Render("Documents/Show", inertia.Props{
		"kind":        kindProp(kind),
		"document":    inertia.Props{"id": doc.ID, "number": actions.NumberOf(*doc), "status": doc.Status, "hold_reason": doc.HoldReason, "revision": doc.Revision},
		"facts":       facts,
		"items":       items,
		"allocations": allocations,
		"totals":      totalsOf(kind, doc, hidden),
		"actions":     available,
		"canEdit":     active.Can(access.Manage(kind.Slug)) && (doc.Status == "draft" || doc.Status == "rejected"),
		"canAttach":   canAttach(r, kind.Slug),
		"next":        nextSteps(r, doc),
		"related":     related,
		"approvals":   approvals,
		"history":     history,
		"attachments": attachments,
		"journal":     journal,
		"today":       today(r),
	})
}

func canAttach(ctx context.Context, kind string) bool {
	return access.From(ctx).Can(access.Manage(kind))
}

func factsOf(ctx context.Context, kind *actions.Kind, doc *models.Document) ([]fact, error) {
	rows, err := table.Query(ctx, `
		SELECT COALESCE(customers.name, vendors.name) AS party, branches.name AS branch, warehouses.name AS warehouse, destinations.name AS to_warehouse,
			bank_accounts.name AS bank, to_banks.name AS to_bank, users.name AS creator, posters.name AS poster,
			vendor_banks.bank_name || ' ' || vendor_banks.account_number || ' - ' || vendor_banks.account_name AS vendor_bank
		FROM documents JOIN users ON users.id = documents.created_by
		LEFT JOIN users AS posters ON posters.id = documents.posted_by
		LEFT JOIN customers ON customers.id = documents.customer_id
		LEFT JOIN vendors ON vendors.id = documents.vendor_id
		LEFT JOIN branches ON branches.id = documents.branch_id
		LEFT JOIN warehouses ON warehouses.id = documents.warehouse_id
		LEFT JOIN warehouses AS destinations ON destinations.id = documents.to_warehouse_id
		LEFT JOIN bank_accounts ON bank_accounts.id = documents.bank_account_id
		LEFT JOIN bank_accounts AS to_banks ON to_banks.id = documents.to_bank_account_id
		LEFT JOIN vendor_bank_accounts AS vendor_banks ON vendor_banks.id = documents.vendor_bank_account_id
		WHERE documents.id = ?
	`, doc.ID)
	if err != nil {
		return nil, err
	}
	found := rows[0]

	var facts []fact
	add := func(label string, value any, kind string) {
		switch value := value.(type) {
		case nil:
			return
		case *string:
			if value == nil {
				return
			}
		}
		facts = append(facts, fact{Label: label, Value: value, Type: kind})
	}

	if kind.Party == "vendor" {
		add("Vendor", found["party"], table.Text)
	} else {
		add("Pelanggan", found["party"], table.Text)
	}
	add("Tanggal", doc.DocDate.String(), table.Date)
	if doc.DueDate != nil {
		add(fieldOf(kind.Slug, "due_date").Label, doc.DueDate.String(), table.Date)
	}
	add("Cabang", found["branch"], table.Text)
	add(fieldOf(kind.Slug, "warehouse_id").Label, found["warehouse"], table.Text)
	add("Gudang tujuan", found["to_warehouse"], table.Text)
	add(fieldOf(kind.Slug, "bank_account_id").Label, found["bank"], table.Text)
	add("Rekening tujuan", found["to_bank"], table.Text)
	add("Rekening vendor", found["vendor_bank"], table.Text)
	add(fieldOf(kind.Slug, "reference").Label, doc.Reference, table.Text)
	add("Nomor faktur pajak", doc.TaxInvoiceNo, table.Text)
	add("Nomor bukti potong", doc.WithholdingNo, table.Text)
	add("Dibuat oleh", found["creator"], table.Text)
	add("Diposting oleh", found["poster"], table.Text)
	add(fieldOf(kind.Slug, "notes").Label, doc.Notes, table.Text)

	return facts, nil
}

// itemsOf lists the goods, services, or accounts of a document. Prints of deliveries never show prices.
func itemsOf(ctx context.Context, kind *actions.Kind, doc *models.Document, lines []models.DocumentLine, forPrint bool) (table.Table, error) {
	items := slices.DeleteFunc(slices.Clone(lines), func(line models.DocumentLine) bool {
		return line.ProductID == nil && line.AccountID == nil
	})
	labels, err := labelsOf(ctx, items)
	if err != nil {
		return table.Table{}, err
	}

	hidden := actions.HidesCost(ctx, kind.Slug) || (forPrint && slices.Contains([]string{"goods_receipt", "delivery_order", "stock_transfer", "transfer_receipt"}, kind.Slug))
	has := func(field string) bool { return slices.Contains(kind.Lines, field) }
	any_ := func(test func(line models.DocumentLine) bool) bool { return slices.ContainsFunc(items, test) }

	var columns []table.Column
	column := func(show bool, key, label, kind string, secondary bool) {
		if show {
			columns = append(columns, table.Column{Key: key, Label: label, Type: kind, Secondary: secondary})
		}
	}
	hasAccount := any_(func(line models.DocumentLine) bool { return line.AccountID != nil })
	column(any_(func(line models.DocumentLine) bool { return line.ProductID != nil }), "product", "Produk", table.Text, false)
	column(hasAccount, "account", "Akun", table.Text, false)
	column(any_(func(line models.DocumentLine) bool { return line.Description != nil }), "description", "Keterangan", table.Text, true)
	column(kind.Slug == "stock_count", "system_qty", "Di sistem", table.Qty, false)
	column(kind.Slug == "stock_count", "counted_qty", "Hasil hitung", table.Qty, false)
	column(has("qty") || kind.Slug == "stock_count", "qty", map[bool]string{true: "Selisih", false: fieldOf(kind.Slug, "qty").Label}[kind.Slug == "stock_count"], table.Qty, false)
	column(has("damaged_qty"), "damaged_qty", fieldOf(kind.Slug, "damaged_qty").Label, table.Qty, false)
	column(any_(func(line models.DocumentLine) bool { return line.UOMID != nil }), "uom", "Satuan", table.Text, true)

	progress := map[string][]struct{ kind, label string }{
		"purchase_request": {{"purchase_order", "Dipesan"}},
		"purchase_order":   {{"goods_receipt", "Diterima"}},
		"sales_order":      {{"delivery_order", "Dikirim"}},
		"stock_transfer":   {{"transfer_receipt", "Tiba"}},
		"goods_receipt":    {{"vendor_bill", "Ditagih"}, {"purchase_return", "Diretur"}},
		"delivery_order":   {{"customer_invoice", "Difakturkan"}, {"sales_return", "Diretur"}},
	}[kind.Slug]
	taken := make([]map[int64]numeric.Decimal, len(progress))
	if !forPrint && doc.Status != "draft" {
		for i, step := range progress {
			if taken[i], err = actions.Taken(ctx, step.kind, items); err != nil {
				return table.Table{}, err
			}
			column(true, step.kind, step.label, table.Qty, true)
		}
	}

	priced := !hidden && kind.Slug != "journal"
	column(priced && any_(func(line models.DocumentLine) bool { return !line.UnitPrice.IsZero() }), "unit_price", fieldOf(kind.Slug, "unit_price").Label, table.Money, true)
	column(priced && any_(func(line models.DocumentLine) bool { return !line.DiscountPercent.IsZero() }), "discount_percent", "Diskon %", table.Percent, true)
	column(priced && any_(func(line models.DocumentLine) bool { return !line.Amount.IsZero() }), "amount", "Nilai", table.Money, false)
	column(priced && any_(func(line models.DocumentLine) bool { return !line.TaxAmount.IsZero() }), "tax_amount", "PPN", table.Money, true)
	column(priced && any_(func(line models.DocumentLine) bool { return !line.Withheld.IsZero() }), "withheld", "Dipotong PPh", table.Money, true)
	column(priced && !forPrint && access.From(ctx).Can(access.CostView) && any_(func(line models.DocumentLine) bool { return !line.CostValue.IsZero() }),
		"cost_value", "Nilai stok", table.Money, true)
	column(kind.Slug == "journal", "debit", "Debit", table.Money, false)
	column(kind.Slug == "journal", "credit", "Kredit", table.Money, false)

	rows := make([]table.Row, len(items))
	for i, line := range items {
		values := table.Row{
			"product": at(labels.products, line.ProductID), "account": at(labels.accounts, line.AccountID), "description": line.Description,
			"system_qty": line.SystemQty, "counted_qty": line.CountedQty, "qty": line.Qty, "damaged_qty": line.DamagedQty, "uom": at(labels.units, line.UOMID),
			"unit_price": line.UnitPrice, "discount_percent": line.DiscountPercent, "amount": line.Amount, "tax_amount": line.TaxAmount,
			"withheld": line.Withheld, "cost_value": line.CostValue, "debit": line.Debit, "credit": line.Credit,
		}
		// Only what has a column leaves the server, so hidden costs stay hidden.
		row := table.Row{"id": line.ID}
		for _, column := range columns {
			row[column.Key] = plain(values[column.Key])
		}
		for j, step := range progress {
			if taken[j] != nil {
				row[step.kind] = taken[j][line.ID].Div(line.Factor, 4)
			}
		}
		rows[i] = row
	}

	return table.Table{Columns: columns, Rows: rows}, nil
}

// plain unwraps optional values, so that a missing one prints as nothing.
func plain(value any) any {
	switch value := value.(type) {
	case *string:
		if value == nil {
			return nil
		}

		return *value
	case *numeric.Decimal:
		if value == nil {
			return nil
		}

		return *value
	}

	return value
}

func allocationsOf(ctx context.Context, kind *actions.Kind, doc *models.Document, lines []models.DocumentLine) (*table.Table, error) {
	rows, err := table.Query(ctx, `
		SELECT line.id, target.number, target.reference, target.kind, target.id AS target, line.amount, line.withheld
		FROM document_lines AS line JOIN documents AS target ON target.id = line.target_id
		WHERE line.document_id = ? AND line.source_line_id IS NULL ORDER BY line.position
	`, doc.ID)
	if err != nil || len(rows) == 0 {
		return nil, err
	}
	for _, row := range rows {
		row["href"] = path(row.Text("kind"), row["target"])
		if slices.Contains(kind.Notes, row.Text("kind")) {
			row["amount"] = row.Decimal("amount").Neg()
		}
	}

	found := &table.Table{Rows: rows, Columns: []table.Column{
		{Key: "number", Label: "Dokumen", Type: table.Code},
		{Key: "reference", Label: "Referensi", Type: table.Text, Secondary: true},
		{Key: "amount", Label: "Alokasi", Type: table.Money},
	}}
	if !doc.Withheld.IsZero() {
		found.Columns = append(found.Columns, table.Column{Key: "withheld", Label: "Dipotong PPh", Type: table.Money})
	}

	return found, nil
}

func totalsOf(kind *actions.Kind, doc *models.Document, hidden bool) []fact {
	if hidden || slices.Contains([]string{"delivery_order", "journal", "bank_transfer"}, kind.Slug) {
		if kind.Slug == "bank_transfer" || kind.Slug == "journal" {
			return []fact{{Label: "Jumlah", Value: doc.Total, Type: table.Money}}
		}

		return nil
	}

	var totals []fact
	add := func(label string, value numeric.Decimal, always bool) {
		if always || !value.IsZero() {
			totals = append(totals, fact{Label: label, Value: value, Type: table.Money})
		}
	}

	switch {
	case len(kind.Targets) > 0:
		add("Dialokasikan", doc.Subtotal, false)
		add("Termasuk PPN uang muka", doc.TaxAmount, false)
		add("Dipotong PPh", doc.Withheld, false)
		add("Jumlah uang", doc.Total, true)
		if kind.Slug == "vendor_payment" || kind.Slug == "customer_receipt" {
			add("Sisa uang muka", doc.Open(), false)
		}
	case slices.Contains([]string{"goods_receipt", "stock_adjustment", "stock_transfer", "transfer_receipt", "stock_count"}, kind.Slug):
		add("Nilai", doc.Total, true)
	default:
		add("Subtotal", doc.Subtotal, true)
		add("DPP", doc.TaxBase, false)
		add("PPN", doc.TaxAmount, false)
		add("Dipotong PPh", doc.Withheld.Neg(), false)
		add("Total", doc.Total, true)
		add("Sudah diselesaikan", doc.Settled, false)
		if !doc.Settled.IsZero() {
			add("Sisa", doc.Open(), true)
		}
	}

	return totals
}

func actionsOf(ctx context.Context, kind *actions.Kind, doc *models.Document) ([]action, error) {
	found := []action{}

	if doc.Status == "submitted" || doc.Status == "held" {
		decide, err := actions.CanDecide(ctx, doc)
		if err != nil {
			return nil, err
		}
		if decide {
			found = append(found,
				action{Name: "approve", Label: "Setujui", Style: "primary"},
				action{Name: "reject", Label: "Tolak", Style: "danger", Asks: []string{"reason"}, Explain: "Pembuatnya dapat memperbaiki lalu mengajukan lagi."},
			)
		}
	}

	active := access.From(ctx)
	if active.Can(access.TaxExport, access.Manage(kind.Slug)) && !slices.Contains([]string{"draft", "rejected", "cancelled", "reversed"}, doc.Status) {
		var asks []string
		if slices.Contains(kind.Header, "tax_invoice_no") {
			asks = append(asks, "tax_invoice_no")
		}
		if slices.Contains([]string{"expense_bill", "customer_receipt"}, kind.Slug) && !doc.Withheld.IsZero() {
			asks = append(asks, "withholding_no")
		}
		if len(asks) > 0 {
			found = append(found, action{Name: "tax-numbers", Label: "Catat nomor pajak", Style: "quiet", Asks: asks})
		}
	}
	if !active.Can(access.Manage(kind.Slug)) {
		return found, nil
	}

	if doc.Status == "draft" {
		found = append(found, action{Name: "submit", Label: map[bool]string{true: "Ajukan", false: "Posting"}[kind.Approve || kind.Slug == "sales_order" || kind.Slug == "quotation"], Style: "primary"})
	}
	if kind.Slug == "quotation" && doc.Status == "sent" {
		found = append(found, action{Name: "accept", Label: "Diterima pelanggan", Style: "primary"}, action{Name: "decline", Label: "Ditolak pelanggan", Style: "quiet"})
	}
	if kind.Slug == "sales_order" && (doc.Status == "confirmed" || doc.Status == "partial") {
		found = append(found, action{Name: "reserve", Label: "Pesan stok lagi", Style: "quiet"})
	}
	if kind.Slug == "purchase_order" && (doc.Status == "approved" || doc.Status == "partial") {
		found = append(found, action{Name: "revise", Label: "Revisi", Style: "quiet", Asks: []string{"reason"}, Explain: "Pesanan kembali menjadi draf dan harus disetujui lagi."})
	}
	if slices.Contains(actions.Closable[kind.Slug], doc.Status) {
		found = append(found, action{Name: "close", Label: "Tutup sisanya", Style: "quiet", Asks: []string{"reason"}, Explain: "Sisa yang belum diproses tidak akan dilanjutkan."})
	}
	if slices.Contains(actions.Cancellable, doc.Status) {
		cancel := action{Name: "cancel", Label: "Batalkan", Style: "danger", Asks: []string{"reason"}, Explain: "Dokumen tetap tersimpan dengan status dibatalkan."}
		found = append(found, cancel)
	}
	if slices.Contains(actions.Reversible[kind.Slug], doc.Status) {
		found = append(found, action{Name: "reverse", Label: "Balik", Style: "danger", Asks: []string{"date", "reason"}, Explain: "Stok dan jurnalnya dibalik dengan dokumen lawan. Catatan aslinya tetap ada."})
	}

	return found, nil
}

// nextSteps links to the documents that usually follow this one.
func nextSteps(ctx context.Context, doc *models.Document) []link {
	active := access.From(ctx)
	links := []link{}
	for _, kind := range actions.Kinds() {
		if !active.Can(access.Manage(kind.Slug)) {
			continue
		}
		for _, source := range kind.Sources {
			if source.Kind != doc.Kind || !slices.Contains(source.Statuses, doc.Status) {
				continue
			}
			if len(kind.Targets) > 0 && doc.Open().IsZero() {
				continue
			}
			links = append(links, link{Label: "Buat " + lower(kind.Name), Href: path(kind.Slug, "create") + "?sources[]=" + id(doc.ID)})
		}
		if slices.Contains(kind.Targets, doc.Kind) && len(kind.Sources) == 0 && (doc.Status == "posted" || doc.Status == "partial") && doc.Open().Sign() > 0 {
			party := doc.VendorID
			if party == nil {
				party = doc.CustomerID
			}
			links = append(links, link{Label: "Catat " + lower(kind.Name), Href: path(kind.Slug, "create") + "?party=" + id(*party)})
		}
	}

	return links
}

func relatedTo(ctx context.Context, doc *models.Document) ([]table.Row, error) {
	rows, err := table.Query(ctx, `
		SELECT DISTINCT documents.id, documents.kind, COALESCE(documents.number, 'Draf #' || documents.id) AS number, documents.doc_date, documents.status
		FROM documents WHERE documents.company_id = ? AND documents.id <> ? AND documents.id IN (
			SELECT parent.document_id FROM document_lines AS line JOIN document_lines AS parent ON parent.id = line.source_line_id WHERE line.document_id = ?
			UNION SELECT child.document_id FROM document_lines AS child JOIN document_lines AS line ON line.id = child.source_line_id WHERE line.document_id = ?
			UNION SELECT document_id FROM document_lines WHERE target_id = ?
			UNION SELECT target_id FROM document_lines WHERE document_id = ?
			UNION SELECT source_id FROM documents WHERE id = ?
			UNION SELECT id FROM documents WHERE source_id = ?
		)
		ORDER BY documents.doc_date, documents.id
	`, doc.CompanyID, doc.ID, doc.ID, doc.ID, doc.ID, doc.ID, doc.ID, doc.ID)
	if err != nil {
		return nil, err
	}

	return slices.DeleteFunc(rows, func(row table.Row) bool {
		kind := row.Text("kind")
		row["href"] = path(kind, row["id"])
		row["name"] = actions.KindNamed(kind).Name

		return !access.From(ctx).Can(access.View(kind))
	}), nil
}

func journalOf(ctx context.Context, doc *models.Document) ([]table.Row, error) {
	if !access.From(ctx).Can(access.ReportFinance) {
		return nil, nil
	}

	return table.Query(ctx, `
		SELECT journal_lines.id, journal_entries.number, journal_entries.entry_date, chart_of_accounts.code || ' - ' || chart_of_accounts.name AS account,
			journal_lines.debit, journal_lines.credit
		FROM journal_lines
		JOIN journal_entries ON journal_entries.id = journal_lines.journal_entry_id
		JOIN chart_of_accounts ON chart_of_accounts.id = journal_lines.account_id
		WHERE journal_entries.document_id = ? ORDER BY journal_entries.id, journal_lines.position
	`, doc.ID)
}

// Inbox lists what waits for a decision of the active user.
func Inbox(r *web.Request) *web.Response {
	rows, err := Waiting(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Approvals", inertia.Props{"rows": rows})
}

func Waiting(ctx context.Context) ([]table.Row, error) {
	ids, err := db.Select[int64](ctx, `
		SELECT DISTINCT document_id FROM approvals WHERE company_id = ? AND status = 'pending' ORDER BY document_id
	`, access.From(ctx).Company.ID)
	if err != nil {
		return nil, err
	}
	documents, err := actions.Visible(ctx).WhereIn("id", ids).OrderBy("submitted_at").Get(ctx)
	if err != nil {
		return nil, err
	}

	rows := []table.Row{}
	for i := range documents {
		doc := &documents[i]
		allowed, err := actions.CanDecide(ctx, doc)
		if err != nil {
			return nil, err
		}
		if !allowed || !access.From(ctx).Can(access.View(doc.Kind)) {
			continue
		}
		party, err := partyName(ctx, *doc)
		if err != nil {
			return nil, err
		}
		creator, err := model.Find[models.User](ctx, doc.CreatedBy)
		if err != nil {
			return nil, err
		}
		rows = append(rows, table.Row{
			"id": doc.ID, "href": path(doc.Kind, doc.ID), "name": actions.KindNamed(doc.Kind).Name, "number": actions.NumberOf(*doc),
			"doc_date": doc.DocDate, "party": party, "creator": creator.Name, "total": doc.Total, "status": doc.Status, "hold_reason": doc.HoldReason,
		})
	}

	return rows, nil
}
