package reports

import (
	"bytes"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
)

type month struct {
	Month string `json:"month"`
}

// start is the first day of the chosen month, or of this month.
func (m month) start(today date.Date) date.Date {
	if chosen, err := time.Parse("2006-01", m.Month); err == nil {
		return date.Of(chosen)
	}

	return actions.PeriodStart(today)
}

// ShowCoretax lists the sales invoices of a month and what they still need for Coretax.
func ShowCoretax(r *web.Request) *web.Response {
	query, err := r.Query[month]()
	if err != nil {
		return web.Fail(err)
	}
	start := query.start(actions.Today(r))
	invoices, err := actions.TaxInvoices(r, start, actions.PeriodEnd(start))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Coretax", inertia.Props{"month": start.Format("2006-01"), "invoices": invoices})
}

func ExportCoretax(r *web.Request) *web.Response {
	query, err := r.Query[month]()
	if err != nil {
		return web.Fail(err)
	}
	start := query.start(actions.Today(r))
	invoices, err := actions.TaxInvoices(r, start, actions.PeriodEnd(start))
	if err != nil {
		return web.Fail(err)
	}
	content, _, err := actions.CoretaxFile(r, invoices)
	if found, ok := actions.AsProblem(err); ok {
		return web.Invalid(found.Field, found.Message)
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.Attachment("faktur-pajak-"+start.Format("2006-01")+".xml", bytes.NewReader(content))
}
