package documents

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"slices"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/actions"
	"app/models"
	"app/table"
)

type AttachmentForm struct {
	File *web.Upload `json:"file"`
}

func (f *AttachmentForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.File, rule.Required, rule.Extensions("pdf", "jpg", "jpeg", "png", "webp", "xlsx", "docx", "csv", "xml"), rule.Max(10<<10)))
}

func StoreAttachment(r *web.Request) *web.Response {
	kind, doc, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[AttachmentForm]()
	if err != nil {
		return web.Fail(err)
	}

	stored, err := form.File.Store(r, storage.From(r), fmt.Sprintf("attachments/%d", doc.CompanyID))
	if err != nil {
		return web.Fail(err)
	}
	name := []rune(form.File.Name)
	attachment := models.Attachment{
		CompanyID: doc.CompanyID, DocumentID: doc.ID, Name: string(name[max(0, len(name)-255):]), Path: stored, Size: form.File.Size,
		CreatedBy: access.From(r).User.ID,
	}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &attachment); err != nil {
			return err
		}

		return actions.Audit(ctx, actions.Change{Action: "attached", Entity: doc.Kind, ID: doc.ID, New: map[string]any{"name": attachment.Name}})
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(path(kind.Slug, doc.ID)).With("status", "Lampiran disimpan.")
}

// ShowAttachment always downloads, so an uploaded file never runs in the application's own origin.
func ShowAttachment(r *web.Request) *web.Response {
	_, doc, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	attachmentID, err := strconv.ParseInt(r.PathValue("attachment"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	attachment, err := model.Query[models.Attachment]().WhereEq("document_id", doc.ID).WhereEq("id", attachmentID).First(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.DiskDownload(storage.From(r), attachment.Path, attachment.Name)
}

// Print makes the document's PDF.
func Print(r *web.Request) *web.Response {
	kind, doc, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	lines, err := actions.LinesOf(r, doc.ID)
	if err != nil {
		return web.Fail(err)
	}
	items, err := itemsOf(r, kind, doc, lines, true)
	if err != nil {
		return web.Fail(err)
	}
	allocations, err := allocationsOf(r, kind, doc, lines)
	if err != nil {
		return web.Fail(err)
	}
	facts, err := factsOf(r, kind, doc)
	if err != nil {
		return web.Fail(err)
	}

	company := access.From(r).Company
	title := map[string]string{"delivery_order": "Surat Jalan", "customer_invoice": "Faktur Penjualan"}[kind.Slug]
	if title == "" {
		title = kind.Name
	}

	page := table.NewPage("P", company.Name)
	page.Paragraph(company.Name, true)
	if company.Address != nil {
		page.Paragraph(*company.Address, false)
	}
	if company.TaxID != nil {
		page.Paragraph("NPWP "+*company.TaxID, false)
	}
	page.Ln(5)

	heading := title + "  " + actions.NumberOf(*doc)
	if !slices.Contains([]string{"posted", "partial", "paid", "approved", "confirmed", "delivered", "received", "sent", "accepted", "shipped", "closed", "ordered"}, doc.Status) {
		heading += "  (" + table.Labels[doc.Status] + ")"
	}
	var details []string
	for _, fact := range facts {
		details = append(details, fact.Label+": "+table.Format(fact.Type, plain(fact.Value)))
	}
	page.Heading(heading, details)
	if len(items.Columns) > 0 {
		page.Table(items)
	}
	if allocations != nil {
		page.Table(*allocations)
	}

	printsPrices := !slices.Contains([]string{"delivery_order", "goods_receipt", "stock_transfer", "transfer_receipt"}, kind.Slug)
	if printsPrices {
		summary := table.Table{Columns: []table.Column{{Key: "label", Label: "Ringkasan"}, {Key: "value", Label: "Rupiah", Type: table.Money}}}
		for _, total := range totalsOf(kind, doc, actions.HidesCost(r, kind.Slug)) {
			summary.Rows = append(summary.Rows, table.Row{"label": total.Label, "value": total.Value})
		}
		if len(summary.Rows) > 0 {
			page.Table(summary)
		}
	}
	page.Ln(6)
	page.Paragraph("Disiapkan oleh                                      Disetujui oleh                                      Diterima oleh", false)

	content, err := page.Bytes()
	if err != nil {
		return web.Fail(err)
	}

	return web.Attachment(fmt.Sprintf("%s-%d.pdf", kind.Slug, doc.ID), bytes.NewReader(content))
}
