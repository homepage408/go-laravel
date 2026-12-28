package documents

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/actions"
	"app/table"
)

type Transition struct {
	Action        string     `json:"action"`
	Reason        string     `json:"reason"`
	Date          *date.Date `json:"date"`
	TaxInvoiceNo  string     `json:"tax_invoice_no"`
	WithholdingNo string     `json:"withholding_no"`
}

func (f *Transition) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Action, rule.Required),
		rule.Field(&f.Reason, rule.Max(500)),
		rule.Field(&f.TaxInvoiceNo, rule.Max(40)),
		rule.Field(&f.WithholdingNo, rule.Max(40)),
	)
}

// StoreTransition moves a document to its next status.
func StoreTransition(r *web.Request) *web.Response {
	kind, doc, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Transition]()
	if err != nil {
		return web.Fail(err)
	}

	// Deciding depends on the approval step, not on a permission.
	deciding := form.Action == "approve" || form.Action == "reject"
	allowed := deciding || access.From(r).Can(access.Manage(kind.Slug)) || (form.Action == "tax-numbers" && access.From(r).Can(access.TaxExport))
	if !allowed {
		return web.Abort(http.StatusForbidden)
	}

	day := today(r)
	if form.Date != nil {
		day = *form.Date
	}

	steps := map[string]struct {
		run    func() error
		status string
	}{
		"submit":      {func() error { return actions.Submit(r, doc.ID) }, "Dokumen diajukan."},
		"approve":     {func() error { return actions.Decide(r, doc.ID, true, form.Reason) }, "Dokumen disetujui."},
		"reject":      {func() error { return actions.Decide(r, doc.ID, false, form.Reason) }, "Dokumen ditolak."},
		"cancel":      {func() error { return actions.Cancel(r, doc.ID, form.Reason) }, "Dokumen dibatalkan."},
		"close":       {func() error { return actions.Close(r, doc.ID, form.Reason) }, "Sisa dokumen ditutup."},
		"revise":      {func() error { return actions.Revise(r, doc.ID, form.Reason) }, "Revisi dibuka. Ubah lalu ajukan lagi."},
		"reserve":     {func() error { return actions.Reserve(r, doc.ID) }, "Stok yang tersedia sudah dipesan."},
		"accept":      {func() error { return actions.AnswerQuotation(r, doc.ID, true) }, "Penawaran diterima pelanggan."},
		"decline":     {func() error { return actions.AnswerQuotation(r, doc.ID, false) }, "Penawaran ditolak pelanggan."},
		"reverse":     {func() error { return actions.Reverse(r, doc.ID, day, form.Reason) }, "Dokumen dibalik."},
		"tax-numbers": {func() error { return actions.SetTaxNumbers(r, doc.ID, form.TaxInvoiceNo, form.WithholdingNo) }, "Nomor pajak disimpan."},
	}
	step, ok := steps[form.Action]
	if !ok {
		return web.Invalid("action", "Tindakan ini tidak dikenal.")
	}
	if err := step.run(); err != nil {
		return Failed(err)
	}

	return web.Redirect(path(kind.Slug, doc.ID)).With("status", step.status)
}

func today(ctx context.Context) date.Date { return date.TodayIn(ctx, table.Jakarta) }
func lower(text string) string            { return strings.ToLower(text) }
func id(value int64) string               { return strconv.FormatInt(value, 10) }
