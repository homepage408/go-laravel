package actions

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/access"
	"app/models"
	"app/table"
)

// Kind holds the rules of one kind of document.
type Kind struct {
	Slug   string
	Name   string
	Prefix string
	// Party is "customer", "vendor", or empty.
	Party string
	// Sources lists the kinds this one is made from, and the statuses they must be in.
	Sources []Source
	// MultiSource allows one document to combine several sources of the same party.
	MultiSource bool
	// Targets lists the kinds that this document pays. Notes among them lower what is paid.
	Targets []string
	Notes   []string
	// Approve sends every document past an approver. Others only need one when hold finds a reason.
	Approve bool
	// Editable fields of the header and the lines.
	Header []string
	Lines  []string
	// Overrides lists the fields that may differ from the source line.
	Overrides []string
	// NeedsNoLines allows documents without lines.
	NeedsNoLines bool

	// prepare checks a draft and works out its amounts.
	prepare func(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error
	// hold gives the reasons why a document needs a release first.
	hold func(ctx context.Context, doc *models.Document, lines []models.DocumentLine) ([]string, error)
	// ready checks a draft when it is submitted, on top of prepare.
	ready func(lines []models.DocumentLine) error
	// finalize makes the document count, and sets its status.
	finalize func(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error
	// undo runs when a posted document is reversed, after its journal and stock.
	undo func(ctx context.Context, doc *models.Document, lines []models.DocumentLine) error
}

type Source struct {
	Kind     string
	Statuses []string
}

var kinds []*Kind

func init() {
	kinds = slices.Concat(purchasingKinds(), salesKinds(), stockKinds(), financeKinds())
}

func Kinds() []*Kind {
	return kinds
}

func KindNamed(slug string) *Kind {
	index := slices.IndexFunc(kinds, func(kind *Kind) bool { return kind.Slug == slug })
	if index < 0 {
		return nil
	}

	return kinds[index]
}

// DocumentForm is the input of every kind. Fields that a kind doesn't use are ignored.
type DocumentForm struct {
	Key                 string          `json:"form_key"`
	Sources             []int64         `json:"sources"`
	BranchID            *int64          `json:"branch_id"`
	DocDate             date.Date       `json:"doc_date"`
	DueDate             *date.Date      `json:"due_date"`
	CustomerID          *int64          `json:"customer_id"`
	VendorID            *int64          `json:"vendor_id"`
	WarehouseID         *int64          `json:"warehouse_id"`
	ToWarehouseID       *int64          `json:"to_warehouse_id"`
	BankAccountID       *int64          `json:"bank_account_id"`
	ToBankAccountID     *int64          `json:"to_bank_account_id"`
	VendorBankAccountID *int64          `json:"vendor_bank_account_id"`
	AdvanceTaxCodeID    *int64          `json:"advance_tax_code_id"`
	Reference           string          `json:"reference"`
	TaxInvoiceNo        string          `json:"tax_invoice_no"`
	WithholdingNo       string          `json:"withholding_no"`
	Variant             string          `json:"variant"`
	Notes               string          `json:"notes"`
	Total               numeric.Decimal `json:"total"`
	Lines               []LineForm      `json:"lines"`
}

type LineForm struct {
	ID                int64            `json:"id"`
	SourceLineID      *int64           `json:"source_line_id"`
	TargetID          *int64           `json:"target_id"`
	ProductID         *int64           `json:"product_id"`
	AccountID         *int64           `json:"account_id"`
	Description       string           `json:"description"`
	UOMID             *int64           `json:"uom_id"`
	Qty               numeric.Decimal  `json:"qty"`
	DamagedQty        numeric.Decimal  `json:"damaged_qty"`
	CountedQty        *numeric.Decimal `json:"counted_qty"`
	UnitPrice         *numeric.Decimal `json:"unit_price"`
	DiscountPercent   numeric.Decimal  `json:"discount_percent"`
	Amount            numeric.Decimal  `json:"amount"`
	TaxCodeID         *int64           `json:"tax_code_id"`
	WithholdingCodeID *int64           `json:"withholding_code_id"`
	Withheld          numeric.Decimal  `json:"withheld"`
	Debit             numeric.Decimal  `json:"debit"`
	Credit            numeric.Decimal  `json:"credit"`
}

// inactive documents don't count towards what has been received, delivered, or billed.
const inactive = `('draft', 'submitted', 'held', 'rejected', 'cancelled', 'reversed')`

// SaveDocument creates a draft, or changes the one with the given ID.
func SaveDocument(ctx context.Context, kind *Kind, id int64, form DocumentForm) (*models.Document, error) {
	var doc *models.Document

	err := db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		var err error
		doc, err = saveDocument(ctx, kind, id, form)

		return err
	})

	return doc, readable(err)
}

func saveDocument(ctx context.Context, kind *Kind, id int64, form DocumentForm) (*models.Document, error) {
	active := access.From(ctx)
	doc := &models.Document{CompanyID: active.Company.ID, Kind: kind.Slug, Status: "draft", CreatedBy: active.User.ID, FormKey: form.Key}

	if id == 0 {
		existing, err := model.Query[models.Document]().
			WhereEq("company_id", active.Company.ID).WhereEq("kind", kind.Slug).WhereEq("form_key", form.Key).
			Get(ctx)
		if err != nil {
			return nil, err
		}
		if len(existing) > 0 {
			return &existing[0], nil
		}
	} else {
		var err error
		if doc, err = LockDocument(ctx, kind.Slug, id); err != nil {
			return nil, err
		}
		if doc.Status != "draft" && doc.Status != "rejected" {
			return nil, problem("document", "Hanya draf yang dapat diubah.")
		}
		doc.Status = "draft"
	}

	if err := fillHeader(ctx, kind, doc, form, id == 0); err != nil {
		return nil, err
	}

	var current []models.DocumentLine
	if id == 0 {
		if err := model.Create(ctx, doc); err != nil {
			return nil, err
		}
	} else {
		var err error
		if current, err = LinesOf(ctx, doc.ID); err != nil {
			return nil, err
		}
	}

	lines, err := fillLines(ctx, kind, doc, form, current)
	if err != nil {
		return nil, err
	}
	if len(lines) == 0 && !kind.NeedsNoLines {
		return nil, problem("lines", "Isi minimal satu baris.")
	}
	if err := kind.prepare(ctx, doc, lines); err != nil {
		return nil, err
	}

	kept := map[int64]bool{}
	for i := range lines {
		lines[i].Position = i + 1
		write := model.Save[models.DocumentLine]
		if lines[i].ID == 0 {
			write = model.Create[models.DocumentLine]
		}
		if err := write(ctx, &lines[i]); err != nil {
			return nil, err
		}
		kept[lines[i].ID] = true
	}
	for _, line := range current {
		if !kept[line.ID] {
			if err := model.Delete(ctx, &line); err != nil {
				return nil, err
			}
		}
	}

	action := "created"
	if id != 0 {
		action = "updated"
	}
	if err := model.Save(ctx, doc); err != nil {
		return nil, err
	}

	return doc, Audit(ctx, Change{Action: action, Entity: kind.Slug, ID: doc.ID, New: map[string]any{
		"doc_date": doc.DocDate, "total": doc.Total, "lines": len(lines),
	}})
}

func fillHeader(ctx context.Context, kind *Kind, doc *models.Document, form DocumentForm, isNew bool) error {
	has := func(field string) bool { return slices.Contains(kind.Header, field) }
	text := func(value string) *string {
		if value = strings.TrimSpace(value); value == "" {
			return nil
		}

		return &value
	}

	doc.DocDate = form.DocDate
	doc.Notes = text(form.Notes)
	for field, assign := range map[string]func(){
		"due_date":               func() { doc.DueDate = form.DueDate },
		"branch_id":              func() { doc.BranchID = form.BranchID },
		"customer_id":            func() { doc.CustomerID = form.CustomerID },
		"vendor_id":              func() { doc.VendorID = form.VendorID },
		"warehouse_id":           func() { doc.WarehouseID = form.WarehouseID },
		"to_warehouse_id":        func() { doc.ToWarehouseID = form.ToWarehouseID },
		"bank_account_id":        func() { doc.BankAccountID = form.BankAccountID },
		"to_bank_account_id":     func() { doc.ToBankAccountID = form.ToBankAccountID },
		"vendor_bank_account_id": func() { doc.VendorBankAccountID = form.VendorBankAccountID },
		"advance_tax_code_id":    func() { doc.AdvanceTaxCodeID = form.AdvanceTaxCodeID },
		"reference":              func() { doc.Reference = text(form.Reference) },
		"tax_invoice_no":         func() { doc.TaxInvoiceNo = text(form.TaxInvoiceNo) },
		"withholding_no":         func() { doc.WithholdingNo = text(form.WithholdingNo) },
		"variant":                func() { doc.Variant = text(form.Variant) },
		"total":                  func() { doc.Total = form.Total },
	} {
		if has(field) {
			assign()
		}
	}

	if branch := access.From(ctx).BranchID(); branch != nil {
		doc.BranchID = branch
	}
	if isNew && len(form.Sources) > 0 {
		if err := takeFromSources(ctx, kind, doc, form.Sources); err != nil {
			return err
		}
	}
	if isNew && doc.SourceID == nil && len(kind.Sources) > 0 && !slices.Contains(kind.Lines, "product_id") {
		return problem("sources", "Pilih dokumen asalnya dulu.")
	}

	switch {
	case doc.DocDate.IsZero():
		return problem("doc_date", "Tanggal wajib diisi.")
	case kind.Party == "vendor" && doc.VendorID == nil:
		return problem("vendor_id", "Vendor wajib dipilih.")
	case kind.Party == "customer" && doc.CustomerID == nil:
		return problem("customer_id", "Pelanggan wajib dipilih.")
	case has("warehouse_id") && doc.WarehouseID == nil:
		return problem("warehouse_id", "Gudang wajib dipilih.")
	case has("bank_account_id") && doc.BankAccountID == nil:
		return problem("bank_account_id", "Rekening wajib dipilih.")
	}

	if has("due_date") && doc.DueDate == nil {
		return defaultDueDate(ctx, doc)
	}
	if doc.DueDate != nil && doc.DueDate.Before(doc.DocDate) {
		return problem("due_date", "Tanggal ini tidak boleh sebelum tanggal dokumen.")
	}

	return nil
}

func takeFromSources(ctx context.Context, kind *Kind, doc *models.Document, ids []int64) error {
	if len(ids) > 1 && !kind.MultiSource {
		return problem("sources", "Pilih satu dokumen saja.")
	}

	sources, err := Visible(ctx).WhereIn("id", ids).OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	if len(sources) == 0 || len(sources) != len(ids) {
		return problem("sources", "Dokumen asal tidak ditemukan.")
	}

	for i, source := range sources {
		allowed := slices.ContainsFunc(kind.Sources, func(s Source) bool {
			return s.Kind == source.Kind && slices.Contains(s.Statuses, source.Status)
		})
		if !allowed {
			return problem("sources", "%s belum bisa diproses karena statusnya.", *cmpNumber(source))
		}
		if i > 0 && (!sameID(source.VendorID, sources[0].VendorID) || !sameID(source.CustomerID, sources[0].CustomerID)) {
			return problem("sources", "Semua dokumen asal harus dari pihak yang sama.")
		}
	}

	first := sources[0]
	doc.SourceID = &first.ID
	if doc.BranchID == nil {
		doc.BranchID = first.BranchID
	}
	if kind.Party == "vendor" && first.VendorID != nil {
		doc.VendorID = first.VendorID
	}
	if kind.Party == "customer" {
		doc.CustomerID = first.CustomerID
	}
	if doc.WarehouseID == nil {
		doc.WarehouseID = first.WarehouseID
	}
	if doc.ToWarehouseID == nil {
		doc.ToWarehouseID = first.ToWarehouseID
	}

	return nil
}

func cmpNumber(doc models.Document) *string {
	if doc.Number != nil {
		return doc.Number
	}

	return new(fmt.Sprintf("Draf #%d", doc.ID))
}

// NumberOf names a document for people, also before it has a number.
func NumberOf(doc models.Document) string {
	return *cmpNumber(doc)
}

func sameID(a, b *int64) bool {
	return (a == nil && b == nil) || (a != nil && b != nil && *a == *b)
}

func defaultDueDate(ctx context.Context, doc *models.Document) error {
	days, err := db.Select[int](ctx, `
		SELECT days FROM payment_terms WHERE id = COALESCE(
			(SELECT payment_term_id FROM customers WHERE id = ?), (SELECT payment_term_id FROM vendors WHERE id = ?)
		)
	`, doc.CustomerID, doc.VendorID)
	if err != nil {
		return err
	}

	due := doc.DocDate.AddDays(30)
	if len(days) > 0 {
		due = doc.DocDate.AddDays(days[0])
	}
	doc.DueDate = &due

	return nil
}

func fillLines(ctx context.Context, kind *Kind, doc *models.Document, form DocumentForm, current []models.DocumentLine) ([]models.DocumentLine, error) {
	lines := make([]models.DocumentLine, 0, len(form.Lines))

	for i, input := range form.Lines {
		line := models.DocumentLine{CompanyID: doc.CompanyID, DocumentID: doc.ID, Factor: numeric.FromInt(1)}
		if input.ID != 0 {
			index := slices.IndexFunc(current, func(existing models.DocumentLine) bool { return existing.ID == input.ID })
			if index < 0 {
				return nil, problem("lines", "Baris %d sudah berubah. Muat ulang halaman ini.", i+1)
			}
			line = current[index]
		} else {
			line.SourceLineID = input.SourceLineID
			line.TargetID = input.TargetID
		}

		editable := func(field string) bool {
			return slices.Contains(kind.Lines, field) && (line.SourceLineID == nil || slices.Contains(kind.Overrides, field))
		}

		if line.SourceLineID != nil {
			if input.Qty.IsZero() && input.DamagedQty.IsZero() {
				continue
			}
			if err := copySourceLine(ctx, kind, doc, &line, i); err != nil {
				return nil, err
			}
		}
		if editable("product_id") {
			line.ProductID = input.ProductID
		}
		if editable("uom_id") {
			line.UOMID = input.UOMID
		}
		if editable("discount_percent") {
			line.DiscountPercent = input.DiscountPercent
		}
		if editable("tax_code_id") {
			line.TaxCodeID = input.TaxCodeID
		}
		if editable("account_id") {
			line.AccountID = input.AccountID
		}
		if editable("unit_price") && input.UnitPrice != nil && !HidesCost(ctx, kind.Slug) {
			line.UnitPrice = *input.UnitPrice
		}
		if line.TargetID != nil && input.Amount.IsZero() {
			continue
		}

		line.Qty = input.Qty
		line.DamagedQty = input.DamagedQty
		line.CountedQty = input.CountedQty
		line.Amount = input.Amount
		line.Withheld = input.Withheld
		line.Debit = input.Debit
		line.Credit = input.Credit
		if editable("withholding_code_id") {
			line.WithholdingCodeID = input.WithholdingCodeID
		}
		if description := strings.TrimSpace(input.Description); description != "" {
			line.Description = &description
		}
		lines = append(lines, line)
	}

	return lines, nil
}

// copySourceLine takes over what a line may not change, and checks that it comes from an allowed document.
func copySourceLine(ctx context.Context, kind *Kind, doc *models.Document, line *models.DocumentLine, index int) error {
	source, origin, err := sourceOf(ctx, *line.SourceLineID)
	if err != nil {
		return err
	}

	allowed := slices.ContainsFunc(kind.Sources, func(s Source) bool {
		return s.Kind == origin.Kind && slices.Contains(s.Statuses, origin.Status)
	})
	if !allowed || (doc.VendorID != nil && origin.VendorID != nil && !sameID(doc.VendorID, origin.VendorID)) ||
		(doc.CustomerID != nil && !sameID(doc.CustomerID, origin.CustomerID)) ||
		(!kind.MultiSource && !sameID(doc.SourceID, &origin.ID)) {
		return problem("lines", "Baris %d tidak berasal dari dokumen yang dapat diproses.", index+1)
	}

	line.ProductID = source.ProductID
	line.AccountID = source.AccountID
	line.Description = source.Description
	line.UOMID = source.UOMID
	line.Factor = source.Factor
	line.UnitPrice = source.UnitPrice
	line.DiscountPercent = source.DiscountPercent
	line.TaxCodeID = source.TaxCodeID

	return nil
}

func sourceOf(ctx context.Context, lineID int64) (models.DocumentLine, models.Document, error) {
	company := access.From(ctx).Company.ID

	line, err := model.Query[models.DocumentLine]().WhereEq("company_id", company).WhereEq("id", lineID).First(ctx)
	if db.IsNotFound(err) {
		return line, models.Document{}, problem("lines", "Baris asal tidak ditemukan.")
	}
	if err != nil {
		return line, models.Document{}, err
	}
	doc, err := model.Find[models.Document](ctx, line.DocumentID)

	return line, doc, err
}

// Visible limits a query to documents that the active user may see: their company, and their branch if they work in one.
func Visible(ctx context.Context) *model.Builder[models.Document] {
	active := access.From(ctx)
	query := model.Query[models.Document]().WhereEq("company_id", active.Company.ID)
	if branch := active.BranchID(); branch != nil {
		query = query.WhereRaw("(branch_id IS NULL OR branch_id = ?)", *branch)
	}

	return query
}

// LockDocument loads a document of the active company and keeps others from changing it.
func LockDocument(ctx context.Context, kind string, id int64) (*models.Document, error) {
	query := Visible(ctx).WhereEq("id", id)
	if kind != "" {
		query = query.WhereEq("kind", kind)
	}
	// Saving a line locks the keys of the documents it refers to, so a stronger lock here would deadlock two of them.
	doc, err := query.LockForNoKeyUpdate().First(ctx)

	return &doc, err
}

func LinesOf(ctx context.Context, documentID int64) ([]models.DocumentLine, error) {
	return model.Query[models.DocumentLine]().WhereEq("document_id", documentID).OrderBy("position").OrderBy("id").Get(ctx)
}

func lineIDs(lines []models.DocumentLine) []int64 {
	ids := make([]int64, len(lines))
	for i, line := range lines {
		ids[i] = line.ID
	}

	return ids
}

func sourceLineIDs(lines []models.DocumentLine) []int64 {
	var ids []int64
	for _, line := range lines {
		if line.SourceLineID != nil {
			ids = append(ids, *line.SourceLineID)
		}
	}

	return ids
}

// usage adds up what other documents took from a line.
type usage struct {
	SourceLineID int64
	Qty          numeric.Decimal
	Amount       numeric.Decimal
	Tax          numeric.Decimal
	Value        numeric.Decimal
}

func consumed(ctx context.Context, sourceLines []int64, kinds ...string) (map[int64]usage, error) {
	return consumedWhere(ctx, sourceLines, "", kinds...)
}

func consumedWhere(ctx context.Context, sourceLines []int64, condition string, kinds ...string) (map[int64]usage, error) {
	used := map[int64]usage{}
	if len(sourceLines) == 0 {
		return used, nil
	}

	rows, err := db.Select[usage](ctx, `
		SELECT lines.source_line_id, SUM(lines.base_qty) AS qty, SUM(lines.amount) AS amount,
			SUM(lines.tax_amount) AS tax, SUM(lines.cost_value) AS value
		FROM document_lines AS lines
		JOIN documents ON documents.id = lines.document_id
		WHERE lines.source_line_id IN (?) AND documents.kind IN (?) AND documents.status NOT IN `+inactive+condition+`
		GROUP BY lines.source_line_id
	`, db.In(sourceLines), db.In(kinds))
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		used[row.SourceLineID] = row
	}

	return used, nil
}

// lockSources locks the documents that lines come from, so two documents can't take the same quantity.
func lockSources(ctx context.Context, lines []models.DocumentLine) (map[int64]models.DocumentLine, error) {
	sources := map[int64]models.DocumentLine{}
	ids := sourceLineIDs(lines)
	if len(ids) == 0 {
		return sources, nil
	}

	if _, err := db.Select[int64](ctx, `
		SELECT id FROM documents WHERE id IN (SELECT document_id FROM document_lines WHERE id IN (?)) ORDER BY id FOR NO KEY UPDATE
	`, db.In(ids)); err != nil {
		return nil, err
	}

	rows, err := model.Query[models.DocumentLine]().WhereIn("id", ids).Get(ctx)
	for _, row := range rows {
		sources[row.ID] = row
	}

	return sources, err
}

// progress sets the status of a source from how much of it has been taken: none, some, or all.
func progress(ctx context.Context, lines []models.DocumentLine, child, none, some, all string) error {
	documents, err := db.Select[int64](ctx, `
		SELECT DISTINCT document_id FROM document_lines WHERE id IN (?) ORDER BY document_id
	`, db.In(append(sourceLineIDs(lines), 0)))
	if err != nil {
		return err
	}

	for _, id := range documents {
		doc, err := LockDocument(ctx, "", id)
		if err != nil {
			return err
		}
		if !slices.Contains([]string{none, some, all}, doc.Status) {
			continue
		}

		sources, err := LinesOf(ctx, id)
		if err != nil {
			return err
		}
		used, err := consumed(ctx, lineIDs(sources), child)
		if err != nil {
			return err
		}

		started, complete := false, true
		for _, line := range sources {
			started = started || used[line.ID].Qty.Sign() > 0
			complete = complete && used[line.ID].Qty.Cmp(line.BaseQty) >= 0
		}

		doc.Status = none
		if started {
			doc.Status = some
		}
		if complete {
			doc.Status = all
		}
		if err := model.Save(ctx, doc); err != nil {
			return err
		}
	}

	return nil
}

func markPosted(ctx context.Context, doc *models.Document, status string) {
	doc.Status = status
	doc.PostedBy = &access.From(ctx).User.ID
	doc.PostedAt = new(date.Now(ctx).UTC())
}

// readable turns constraint violations that a user can cause into problems.
func readable(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := AsProblem(err); ok {
		return err
	}
	if db.IsUniqueViolation(err) && strings.Contains(err.Error(), "documents_vendor_reference_unique") {
		return problem("reference", "Nomor tagihan ini sudah pernah dicatat untuk vendor yang sama.")
	}
	if IsRecordInUse(err) {
		return problem("document", "Ada data yang dipilih tidak valid, atau baris yang dihapus sudah diproses dokumen lain.")
	}

	return err
}

// costKinds carry what goods cost. People without the permission to see costs don't get or set their amounts.
var costKinds = []string{
	"purchase_request", "goods_receipt", "purchase_return", "delivery_order", "sales_return",
	"stock_adjustment", "stock_transfer", "transfer_receipt", "stock_count",
}

// HidesCost reports whether the active user must not see the amounts of a kind of document.
func HidesCost(ctx context.Context, kind string) bool {
	return slices.Contains(costKinds, kind) && !access.From(ctx).Can(access.CostView)
}

// Remaining says how much of each line a new document of a kind can still take, in the product's own unit.
func Remaining(ctx context.Context, kind string, lines []models.DocumentLine) (map[int64]numeric.Decimal, error) {
	takers := map[string][]string{
		"vendor_bill":      {"vendor_bill", "purchase_return"},
		"customer_invoice": {"customer_invoice", "sales_return"},
	}[kind]
	if takers == nil {
		takers = []string{kind}
	}

	left := map[int64]numeric.Decimal{}
	for _, line := range lines {
		left[line.ID] = line.BaseQty
	}
	for _, taker := range takers {
		condition := ""
		if taker != kind {
			condition = " AND lines.target_id IS NULL"
		}
		used, err := consumedWhere(ctx, lineIDs(lines), condition, taker)
		if err != nil {
			return nil, err
		}
		for id, use := range used {
			left[id] = left[id].Sub(use.Qty)
		}
	}

	return left, nil
}

// Taken says how much of each line documents of a kind already took.
func Taken(ctx context.Context, kind string, lines []models.DocumentLine) (map[int64]numeric.Decimal, error) {
	used, err := consumed(ctx, lineIDs(lines), kind)
	taken := map[int64]numeric.Decimal{}
	for id, use := range used {
		taken[id] = use.Qty
	}

	return taken, err
}

// NeedsApproval reports whether documents of this kind can wait for an approver.
func (k *Kind) NeedsApproval() bool {
	return k.Approve || k.hold != nil
}

// Today is the date in Jakarta, where the business day begins.
func Today(ctx context.Context) date.Date {
	return date.TodayIn(ctx, table.Jakarta)
}
