package actions

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/access"
	"app/models"
)

// change runs one step of a document's life in a transaction, and writes it to the audit log.
func change(ctx context.Context, id int64, action, reason string, step func(ctx context.Context, kind *Kind, doc *models.Document) error) error {
	err := db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
		doc, err := LockDocument(ctx, "", id)
		if err != nil {
			return err
		}

		before := doc.Status
		if err := step(ctx, KindNamed(doc.Kind), doc); err != nil {
			return err
		}
		if err := model.Save(ctx, doc); err != nil {
			return err
		}
		if doc.Status == before && action != "approved" {
			return nil
		}

		return Audit(ctx, Change{
			Action: action, Entity: doc.Kind, ID: doc.ID, Reason: reason,
			Old: map[string]any{"status": before},
			New: map[string]any{"status": doc.Status, "number": doc.Number, "total": doc.Total},
		})
	})

	return readable(err)
}

// refresh works out a document again, because other documents may have changed since it was saved.
func refresh(ctx context.Context, kind *Kind, doc *models.Document) ([]models.DocumentLine, error) {
	lines, err := LinesOf(ctx, doc.ID)
	if err != nil {
		return nil, err
	}
	if err := kind.prepare(ctx, doc, lines); err != nil {
		return nil, err
	}
	for i := range lines {
		if err := model.Save(ctx, &lines[i]); err != nil {
			return nil, err
		}
	}

	return lines, nil
}

func finalize(ctx context.Context, kind *Kind, doc *models.Document) error {
	lines, err := refresh(ctx, kind, doc)
	if err != nil {
		return err
	}
	if _, err := openPeriod(ctx, doc.DocDate); err != nil {
		return err
	}

	return kind.finalize(ctx, doc, lines)
}

// Submit sends a draft to its approvers, or posts it right away when it needs none.
// Submitting a document again does nothing.
func Submit(ctx context.Context, id int64) error {
	return change(ctx, id, "submitted", "", func(ctx context.Context, kind *Kind, doc *models.Document) error {
		if doc.Status != "draft" {
			if doc.SubmittedAt != nil && doc.Status != "rejected" {
				return nil
			}

			return problem("document", "Hanya draf yang dapat diajukan.")
		}

		lines, err := refresh(ctx, kind, doc)
		if err != nil {
			return err
		}
		if kind.ready != nil {
			if err := kind.ready(lines); err != nil {
				return err
			}
		}
		if _, err := openPeriod(ctx, doc.DocDate); err != nil {
			return err
		}

		doc.HoldReason = nil
		if kind.hold != nil {
			reasons, err := kind.hold(ctx, doc, lines)
			if err != nil {
				return err
			}
			if len(reasons) > 0 {
				doc.HoldReason = new(strings.Join(reasons, "; "))
			}
		}

		if doc.Number == nil {
			number, err := nextNumber(ctx, kind.Slug, kind.Prefix, doc.DocDate)
			if err != nil {
				return err
			}
			doc.Number = &number
		}
		doc.SubmittedAt = new(date.Now(ctx).UTC())

		if !kind.Approve && doc.HoldReason == nil {
			return finalize(ctx, kind, doc)
		}

		doc.Status = "submitted"
		if doc.HoldReason != nil {
			doc.Status = "held"
		}

		return requestApproval(ctx, kind, doc)
	})
}

func requestApproval(ctx context.Context, kind *Kind, doc *models.Document) error {
	rules, err := db.Select[struct {
		Level int
		Role  string
	}](ctx, `
		SELECT DISTINCT ON (level) level, role FROM approval_rules
		WHERE company_id = ? AND kind = ? AND is_active AND min_amount <= ? AND (branch_id IS NULL OR branch_id = ?)
		ORDER BY level, branch_id NULLS LAST, min_amount DESC
	`, doc.CompanyID, kind.Slug, doc.Total, doc.BranchID)
	if err != nil {
		return err
	}
	if len(rules) == 0 {
		return problem("document", "Belum ada aturan persetujuan untuk %s dengan nilai ini. Atur di menu Aturan Persetujuan.", strings.ToLower(kind.Name))
	}

	round, err := db.SelectOne[int](ctx, `SELECT COALESCE(MAX(round), 0) + 1 FROM approvals WHERE document_id = ?`, doc.ID)
	if err != nil {
		return err
	}
	for _, rule := range rules {
		if err := model.Create(ctx, &models.Approval{
			CompanyID: doc.CompanyID, DocumentID: doc.ID, Revision: doc.Revision, Round: round,
			Level: rule.Level, Role: rule.Role, Status: "pending",
		}); err != nil {
			return err
		}
	}

	return nil
}

// pendingApproval returns the next step, or nil when the document isn't waiting for anyone.
func pendingApproval(ctx context.Context, documentID int64) (*models.Approval, error) {
	steps, err := model.Query[models.Approval]().
		WhereEq("document_id", documentID).WhereEq("status", "pending").OrderBy("level").Limit(1).
		Get(ctx)
	if err != nil || len(steps) == 0 {
		return nil, err
	}

	return &steps[0], nil
}

// approver reports whether the active user may decide a step, and for whom they stand in.
func approver(ctx context.Context, doc *models.Document, step *models.Approval) (allowed bool, delegatedFrom *int64, err error) {
	active := access.From(ctx)
	if doc.CreatedBy == active.User.ID {
		return false, nil, nil
	}

	decided, err := model.Query[models.Approval]().
		WhereEq("document_id", doc.ID).WhereEq("round", step.Round).WhereEq("decided_by", active.User.ID).
		Exists(ctx)
	if err != nil || decided {
		return false, nil, err
	}
	if active.HasRole(step.Role) {
		return true, nil, nil
	}

	today := Today(ctx)
	from, err := db.SelectOne[int64](ctx, `
		SELECT approval_delegations.from_user_id FROM approval_delegations
		JOIN user_roles ON user_roles.user_id = approval_delegations.from_user_id
			AND user_roles.company_id = approval_delegations.company_id
		JOIN roles ON roles.id = user_roles.role_id
		JOIN users ON users.id = approval_delegations.from_user_id AND users.deactivated_at IS NULL
		WHERE approval_delegations.company_id = ? AND to_user_id = ? AND roles.slug = ?
			AND ? BETWEEN starts_on AND ends_on AND approval_delegations.from_user_id <> ?
		LIMIT 1
	`, active.Company.ID, active.User.ID, step.Role, today, doc.CreatedBy)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil, nil
	}

	return err == nil, &from, err
}

// CanDecide reports whether the active user may approve or reject the document now.
func CanDecide(ctx context.Context, doc *models.Document) (bool, error) {
	step, err := pendingApproval(ctx, doc.ID)
	if err != nil || step == nil {
		return false, err
	}
	allowed, _, err := approver(ctx, doc, step)

	return allowed, err
}

// Decide approves or rejects the current step. The last approval posts the document.
func Decide(ctx context.Context, id int64, approve bool, note string) error {
	action := "approved"
	if !approve {
		action = "rejected"
		if strings.TrimSpace(note) == "" {
			return problem("reason", "Alasan penolakan wajib diisi.")
		}
	}

	return change(ctx, id, action, note, func(ctx context.Context, kind *Kind, doc *models.Document) error {
		step, err := pendingApproval(ctx, doc.ID)
		if err != nil {
			return err
		}
		if step == nil {
			return problem("document", "Dokumen ini tidak sedang menunggu persetujuan.")
		}

		allowed, delegatedFrom, err := approver(ctx, doc, step)
		if err != nil {
			return err
		}
		if !allowed {
			if doc.CreatedBy == access.From(ctx).User.ID {
				return problem("document", "Pembuat dokumen tidak boleh menyetujui dokumennya sendiri.")
			}

			return problem("document", "Anda tidak berhak memutuskan tahap persetujuan ini.")
		}

		step.Status = action
		step.DecidedBy = &access.From(ctx).User.ID
		step.DelegatedFrom = delegatedFrom
		step.DecidedAt = new(date.Now(ctx).UTC())
		if note = strings.TrimSpace(note); note != "" {
			step.Note = &note
		}
		if err := model.Save(ctx, step); err != nil {
			return err
		}

		if !approve {
			doc.Status = "rejected"

			return voidApprovals(ctx, doc.ID)
		}

		next, err := pendingApproval(ctx, doc.ID)
		if err != nil || next != nil {
			return err
		}

		return finalize(ctx, kind, doc)
	})
}

func voidApprovals(ctx context.Context, documentID int64) error {
	_, err := db.Exec(ctx, `UPDATE approvals SET status = 'void', updated_at = NOW() WHERE document_id = ? AND status = 'pending'`, documentID)

	return err
}

func hasDependents(ctx context.Context, doc *models.Document) (bool, error) {
	return db.SelectOne[bool](ctx, `
		SELECT EXISTS (
			SELECT 1 FROM documents WHERE source_id = ? AND status NOT IN ('cancelled', 'reversed', 'rejected', 'draft')
		) OR EXISTS (
			SELECT 1 FROM document_lines AS child
			JOIN documents ON documents.id = child.document_id
			LEFT JOIN document_lines AS parent ON parent.id = child.source_line_id
			WHERE documents.status NOT IN ('cancelled', 'reversed', 'rejected', 'draft')
				AND documents.id <> ? AND (parent.document_id = ? OR child.target_id = ?)
		)
	`, doc.ID, doc.ID, doc.ID, doc.ID)
}

// Cancellable statuses are those where nothing has been posted yet.
var Cancellable = []string{"draft", "submitted", "held", "rejected", "approved", "confirmed", "sent"}

// Cancel drops a document that hasn't had any effect. It keeps its number.
func Cancel(ctx context.Context, id int64, reason string) error {
	return change(ctx, id, "cancelled", reason, func(ctx context.Context, kind *Kind, doc *models.Document) error {
		if !slices.Contains(Cancellable, doc.Status) {
			return problem("document", "Dokumen ini sudah diproses, jadi tidak dapat dibatalkan.")
		}
		used, err := hasDependents(ctx, doc)
		if err != nil {
			return err
		}
		if used {
			return problem("document", "Dokumen ini sudah dipakai dokumen lain. Tutup sisanya saja.")
		}
		if doc.Number != nil && strings.TrimSpace(reason) == "" {
			return problem("reason", "Alasan pembatalan wajib diisi.")
		}

		return withdraw(ctx, kind, doc, "cancelled")
	})
}

// withdraw takes back what an order asked for: open approvals, reservations, and its claim on a request.
func withdraw(ctx context.Context, kind *Kind, doc *models.Document, status string) error {
	lines, err := LinesOf(ctx, doc.ID)
	if err != nil {
		return err
	}
	if kind.Slug == "sales_order" {
		if err := releaseAll(ctx, lines); err != nil {
			return err
		}
	}

	doc.Status = status
	if err := model.Save(ctx, doc); err != nil {
		return err
	}
	if kind.Slug == "purchase_order" && status == "cancelled" {
		if err := progress(ctx, lines, "purchase_order", "approved", "partial", "ordered"); err != nil {
			return err
		}
	}

	return voidApprovals(ctx, doc.ID)
}

// Closable lists the statuses in which the rest of an order can be given up.
var Closable = map[string][]string{
	"purchase_request": {"approved", "partial"},
	"purchase_order":   {"approved", "partial"},
	"sales_order":      {"confirmed", "partial"},
}

// Close gives up what an order still has to receive or deliver.
func Close(ctx context.Context, id int64, reason string) error {
	return change(ctx, id, "closed", reason, func(ctx context.Context, kind *Kind, doc *models.Document) error {
		if !slices.Contains(Closable[kind.Slug], doc.Status) {
			return problem("document", "Dokumen ini tidak punya sisa yang dapat ditutup.")
		}
		if strings.TrimSpace(reason) == "" {
			return problem("reason", "Alasan penutupan wajib diisi.")
		}

		return withdraw(ctx, kind, doc, "closed")
	})
}

// Revise reopens an approved purchase order as a new revision, which has to be approved again.
func Revise(ctx context.Context, id int64, reason string) error {
	return change(ctx, id, "revised", reason, func(_ context.Context, kind *Kind, doc *models.Document) error {
		if kind.Slug != "purchase_order" || (doc.Status != "approved" && doc.Status != "partial") {
			return problem("document", "Hanya pesanan pembelian yang disetujui yang dapat direvisi.")
		}
		if strings.TrimSpace(reason) == "" {
			return problem("reason", "Alasan revisi wajib diisi.")
		}
		doc.Status = "draft"
		doc.Revision++
		doc.SubmittedAt = nil

		return nil
	})
}

// Reserve sets stock aside again for a sales order that couldn't get everything when it was confirmed.
func Reserve(ctx context.Context, id int64) error {
	return change(ctx, id, "reserved", "", func(ctx context.Context, kind *Kind, doc *models.Document) error {
		if kind.Slug != "sales_order" || (doc.Status != "confirmed" && doc.Status != "partial") {
			return problem("document", "Stok hanya dapat dipesan untuk pesanan penjualan yang aktif.")
		}
		lines, err := LinesOf(ctx, doc.ID)
		if err != nil {
			return err
		}

		return reserve(ctx, doc, lines)
	})
}

// AnswerQuotation records what the customer said about a quotation.
func AnswerQuotation(ctx context.Context, id int64, accepted bool) error {
	status := "declined"
	if accepted {
		status = "accepted"
	}

	return change(ctx, id, status, "", func(ctx context.Context, kind *Kind, doc *models.Document) error {
		if kind.Slug != "quotation" || doc.Status != "sent" {
			return problem("document", "Hanya penawaran terkirim yang dapat dijawab.")
		}
		if accepted && doc.DueDate != nil && doc.DueDate.Before(Today(ctx)) {
			return problem("document", "Penawaran ini sudah kedaluwarsa.")
		}
		doc.Status = status

		return nil
	})
}

// SetTaxNumbers records the numbers that Coretax or the other party gave to a posted document.
func SetTaxNumbers(ctx context.Context, id int64, taxInvoiceNo, withholdingNo string) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		doc, err := LockDocument(ctx, "", id)
		if err != nil {
			return err
		}
		old := map[string]any{"tax_invoice_no": doc.TaxInvoiceNo, "withholding_no": doc.WithholdingNo}
		doc.TaxInvoiceNo, doc.WithholdingNo = nil, nil
		if value := strings.TrimSpace(taxInvoiceNo); value != "" {
			doc.TaxInvoiceNo = &value
		}
		if value := strings.TrimSpace(withholdingNo); value != "" {
			doc.WithholdingNo = &value
		}
		if err := model.Save(ctx, doc); err != nil {
			return err
		}

		return Audit(ctx, Change{
			Action: "tax_numbers", Entity: doc.Kind, ID: doc.ID, Old: old,
			New: map[string]any{"tax_invoice_no": doc.TaxInvoiceNo, "withholding_no": doc.WithholdingNo},
		})
	})

	return readable(err)
}

// Reversible lists the kinds whose posting can be undone, and the statuses they must be in.
var Reversible = map[string][]string{
	"goods_receipt": {"posted"}, "purchase_return": {"posted", "partial", "paid"},
	"vendor_bill": {"posted"}, "expense_bill": {"posted"},
	"vendor_payment": {"posted"}, "vendor_advance": {"posted"}, "vendor_refund": {"posted"},
	"delivery_order": {"posted"}, "sales_return": {"posted", "partial", "paid"}, "customer_invoice": {"posted"},
	"customer_receipt": {"posted"}, "customer_advance": {"posted"}, "customer_refund": {"posted"},
	"stock_adjustment": {"posted"}, "stock_transfer": {"shipped"}, "transfer_receipt": {"posted"}, "stock_count": {"posted"},
	"bank_transfer": {"posted"}, "journal": {"posted"},
}

// Reverse undoes a posted document with opposite stock movements and journals on the given day.
func Reverse(ctx context.Context, id int64, day date.Date, reason string) error {
	return change(ctx, id, "reversed", reason, func(ctx context.Context, kind *Kind, doc *models.Document) error {
		if doc.Status == "reversed" {
			return nil
		}
		if !slices.Contains(Reversible[kind.Slug], doc.Status) {
			return problem("document", "Dokumen ini tidak dapat dibalik. Balik dulu pembayaran atau dokumen yang memakainya.")
		}
		if strings.TrimSpace(reason) == "" {
			return problem("reason", "Alasan pembalikan wajib diisi.")
		}
		if day.Before(doc.DocDate) {
			return problem("doc_date", "Tanggal pembalikan tidak boleh sebelum tanggal dokumen.")
		}
		used, err := hasDependents(ctx, doc)
		if err != nil {
			return err
		}
		if used {
			return problem("document", "Dokumen ini sudah dipakai dokumen lain. Balik dokumen itu dulu.")
		}

		lines, err := LinesOf(ctx, doc.ID)
		if err != nil {
			return err
		}
		if slices.Contains([]string{"purchase_return", "sales_return"}, kind.Slug) {
			if err := undoSettlement(ctx, doc, lines); err != nil {
				return err
			}
			doc.Settled = numeric.Decimal{}
		}

		differences, err := reverseStock(ctx, doc, day)
		if err != nil {
			return err
		}
		if err := reverseJournals(ctx, doc, day, reason, differences); err != nil {
			return err
		}

		doc.Status = "reversed"
		doc.ReversedAt = new(date.Now(ctx).UTC())
		if err := model.Save(ctx, doc); err != nil {
			return err
		}
		if kind.undo == nil {
			return nil
		}

		return kind.undo(ctx, doc, lines)
	})
}

// reverseStock moves everything back. Stock that leaves goes at today's average, so it can differ from what
// the document put in. Those differences are returned as postings.
func reverseStock(ctx context.Context, doc *models.Document, day date.Date) ([]Posting, error) {
	entries, err := model.Query[models.StockLedgerEntry]().WhereEq("document_id", doc.ID).OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}

	movements := make([]StockMovement, len(entries))
	for i, entry := range entries {
		movements[i] = StockMovement{
			Key: fmt.Sprintf("reverse:%d", entry.ID), Product: entry.ProductID, Warehouse: entry.WarehouseID,
			Qty: entry.QtyOut.Sub(entry.QtyIn), Value: entry.Value.Abs(), Notes: "Pembalikan",
		}
	}
	values, err := MoveStock(ctx, doc, day, movements)
	if err != nil {
		return nil, err
	}

	book := booking{ctx: ctx}
	for i, entry := range entries {
		if entry.QtyIn.IsZero() {
			continue
		}
		category, err := categoryOf(ctx, entry.ProductID)
		if err != nil {
			return nil, err
		}
		difference := entry.Value.Sub(values[i])
		book.add(Inventory, category, difference)
		book.add(PriceVariance, category, difference.Neg())
	}

	return book.postings, book.err
}

func reverseJournals(ctx context.Context, doc *models.Document, day date.Date, reason string, extra []Posting) error {
	entries, err := model.Query[models.JournalEntry]().
		WhereEq("document_id", doc.ID).WhereNull("reversal_of").OrderBy("id").
		Get(ctx)
	if err != nil {
		return err
	}

	for i, entry := range entries {
		postings, err := opposite(ctx, entry.ID)
		if err != nil {
			return err
		}
		if i == 0 {
			postings = append(postings, extra...)
		}
		if err := PostJournal(ctx, Journal{
			Document: doc, Date: day, Description: "Pembalikan " + entry.Number + ": " + reason,
			Key: fmt.Sprintf("reversal:%d", entry.ID), ReversalOf: &entry.ID, Postings: postings,
		}); err != nil {
			return err
		}
	}

	return nil
}

func opposite(ctx context.Context, entryID int64) ([]Posting, error) {
	lines, err := model.Query[models.JournalLine]().WhereEq("journal_entry_id", entryID).OrderBy("position").Get(ctx)
	if err != nil {
		return nil, err
	}

	postings := make([]Posting, len(lines))
	for i, line := range lines {
		postings[i] = Posting{Account: line.AccountID, Customer: line.CustomerID, Vendor: line.VendorID, Amount: line.Credit.Sub(line.Debit)}
		if line.Memo != nil {
			postings[i].Memo = *line.Memo
		}
	}

	return postings, nil
}
