package switcher

import (
	"net/http"

	"go.laravel.com/web"

	"app/access"
)

type Form struct {
	CompanyID int64 `json:"company_id"`
	BranchID  int64 `json:"branch_id"`
}

// Update changes the company and branch that the user works in.
func Update(r *web.Request) *web.Response {
	form, err := r.Bind[Form]()
	if err != nil {
		return web.Fail(err)
	}
	if !access.Switch(r, form.CompanyID, form.BranchID) {
		return web.Abort(http.StatusForbidden)
	}

	return web.RedirectRoute("dashboard")
}
