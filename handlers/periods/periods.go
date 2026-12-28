package periods

import (
	"net/http"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/access"
	"app/actions"
	"app/handlers/documents"
	"app/table"
)

// Index lists the months from the first transaction until now, with the checklist of the oldest one that isn't locked.
func Index(r *web.Request) *web.Response {
	company := access.From(r).Company.ID
	rows, err := table.Query(r, `
		SELECT to_char(months.day, 'YYYY-MM') AS month, months.day::date AS starts_on, COALESCE(fiscal_periods.status, 'open') AS status,
			(SELECT COUNT(*) FROM journal_entries WHERE fiscal_period_id = fiscal_periods.id) AS entries,
			EXISTS (SELECT 1 FROM journal_entries WHERE fiscal_period_id = fiscal_periods.id AND is_closing) AS year_closed
		FROM generate_series(
			COALESCE((SELECT MIN(starts_on) FROM fiscal_periods WHERE company_id = ?), date_trunc('month', ?::date)),
			date_trunc('month', ?::date), interval '1 month'
		) AS months (day)
		LEFT JOIN fiscal_periods ON fiscal_periods.company_id = ? AND fiscal_periods.starts_on = months.day::date
		ORDER BY months.day DESC
	`, company, actions.Today(r), actions.Today(r), company)
	if err != nil {
		return web.Fail(err)
	}

	var current string
	var checklist []actions.Blocker
	for i := len(rows) - 1; i >= 0; i-- {
		if rows[i]["status"] == "locked" {
			continue
		}
		current = rows[i].Text("month")
		start, _ := time.Parse("2006-01", current)
		if checklist, err = actions.Checklist(r, date.Of(start)); err != nil {
			return web.Fail(err)
		}

		break
	}

	runs, err := table.Query(r, `
		SELECT id, differences, created_at FROM reconciliation_runs WHERE company_id = ? ORDER BY id DESC LIMIT 5
	`, company)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Periods", inertia.Props{"periods": rows, "current": current, "checklist": checklist, "runs": runs})
}

type Form struct {
	Action string `json:"action"`
	Reason string `json:"reason"`
}

func Update(r *web.Request) *web.Response {
	month, err := time.Parse("2006-01", r.PathValue("month"))
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Bind[Form]()
	if err != nil {
		return web.Fail(err)
	}
	start := date.Of(month)

	status := ""
	switch form.Action {
	case "close":
		status, err = "Penutupan bulan ini dimulai. Hanya akuntan yang masih dapat memposting.", actions.SetPeriodStatus(r, start, "closing", "")
	case "lock":
		status, err = "Bulan ini dikunci.", actions.SetPeriodStatus(r, start, "locked", "")
	case "reopen":
		status, err = "Bulan ini dibuka lagi.", actions.SetPeriodStatus(r, start, "open", form.Reason)
	case "accrue":
		amount, accrueErr := actions.AccrueUnbilled(r, start)
		status, err = "Pendapatan yang belum difakturkan: Rp"+table.Format(table.Money, amount)+".", accrueErr
	case "close-year":
		status, err = "Laba tahun ini dipindahkan ke Laba Ditahan.", actions.CloseYear(r, start.Year)
	default:
		return web.Abort(http.StatusBadRequest)
	}
	if err != nil {
		return documents.Failed(err)
	}

	return web.Back().With("status", status)
}
