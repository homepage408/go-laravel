package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/access"
	"app/handlers/audit"
	authhandler "app/handlers/auth"
	"app/handlers/bank"
	"app/handlers/dashboard"
	"app/handlers/documents"
	"app/handlers/imports"
	"app/handlers/master"
	"app/handlers/password"
	"app/handlers/periods"
	"app/handlers/reports"
	"app/handlers/stock"
	"app/handlers/switcher"
	"app/handlers/twofactor"
	"app/handlers/users"
	"app/handlers/vendorbanks"
	"app/navigation"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Redirect("/", "/dashboard")

	route.Get("/login", authhandler.Show).Name("login")
	route.Post("/login", authhandler.Store)
	route.Get("/two-factor-challenge", twofactor.ShowChallenge).Name("two-factor.challenge")
	route.Post("/two-factor-challenge", twofactor.Challenge)

	route.Middleware(auth.Authenticate{}).Post("/logout", authhandler.Destroy).Name("logout")

	// Every route in this group needs a permission, except the ones about the user's own account and work.
	// tests/feature/access_test.go fails for a route that has neither.
	route.Middleware(auth.Authenticate{}, access.InCompany{}, navigation.Share{}).Group(func(r *routing.Router) {
		r.Get("/dashboard", dashboard.Show).Name("dashboard")
		r.Get("/approvals", documents.Inbox).Name("approvals")
		r.Put("/workplace", switcher.Update).Name("workplace.update")
		r.Get("/settings/password", password.Show).Name("password.show")
		r.Put("/settings/password", password.Update).Name("password.update")
		r.Get("/settings/two-factor", twofactor.Show).Name("two-factor.show")
		r.Post("/settings/two-factor", twofactor.Store).Name("two-factor.store")
		r.Post("/settings/two-factor/confirm", twofactor.Confirm).Name("two-factor.confirm")
		r.Delete("/settings/two-factor", twofactor.Destroy).Name("two-factor.destroy")

		r.Middleware(documents.Viewable{}).Group(func(r *routing.Router) {
			r.Get("/documents/{kind}", documents.Index)
			r.Get("/documents/{kind}/{id}", documents.Show)
			r.Get("/documents/{kind}/{id}/print", documents.Print)
			r.Get("/documents/{kind}/{id}/attachments/{attachment}", documents.ShowAttachment)
			// Whoever decides an approval only needs to see the document. The handler checks the rest.
			r.Post("/documents/{kind}/{id}/transitions", documents.StoreTransition)
		})
		r.Middleware(documents.Manageable{}).Group(func(r *routing.Router) {
			r.Get("/documents/{kind}/create", documents.Create)
			r.Get("/documents/{kind}/sources", documents.Sources)
			r.Post("/documents/{kind}", documents.Store)
			r.Get("/documents/{kind}/{id}/edit", documents.Edit)
			r.Put("/documents/{kind}/{id}", documents.Update)
			r.Post("/documents/{kind}/{id}/attachments", documents.StoreAttachment)
		})

		r.Middleware(master.Viewable{}).Get("/master/{resource}", master.Index)
		r.Middleware(master.Manageable{}).Group(func(r *routing.Router) {
			r.Post("/master/{resource}", master.Store)
			r.Put("/master/{resource}/{id}", master.Update)
			r.Delete("/master/{resource}/{id}", master.Destroy)
		})

		r.Middleware(imports.Allowed{}).Group(func(r *routing.Router) {
			r.Get("/imports/{import}", imports.Create)
			r.Post("/imports/{import}", imports.Store)
			r.Get("/imports/{import}/template", imports.ShowTemplate)
			r.Get("/imports/{import}/{id}", imports.Show)
			r.Put("/imports/{import}/{id}", imports.Update)
		})

		r.Middleware(access.Can{access.VendorManage, access.VendorBank}).Get("/vendor-banks", vendorbanks.Index)
		r.Middleware(access.Can{access.VendorManage}).Post("/vendor-banks", vendorbanks.Store)
		r.Middleware(access.Can{access.VendorBank}).Put("/vendor-banks/{id}", vendorbanks.Update)

		r.Middleware(access.Can{access.StockView}).Get("/stock", stock.Index)

		r.Middleware(access.Can{access.ReportStock, access.ReportPurchase, access.ReportSales, access.ReportFinance}).Group(func(r *routing.Router) {
			r.Get("/reports", reports.Index).Name("reports.index")
			r.Get("/exports/{export}", reports.Download)
		})
		r.Middleware(reports.Viewable{}).Group(func(r *routing.Router) {
			r.Get("/reports/{report}", reports.Show)
			r.Get("/reports/{report}/export", reports.Export)
		})
		r.Middleware(access.Can{access.TaxExport}).Group(func(r *routing.Router) {
			r.Get("/coretax", reports.ShowCoretax)
			r.Get("/coretax/export", reports.ExportCoretax)
		})

		r.Middleware(access.Can{access.PeriodManage}).Group(func(r *routing.Router) {
			r.Get("/periods", periods.Index)
			r.Put("/periods/{month}", periods.Update)
		})
		r.Middleware(access.Can{access.BankReconcile}).Group(func(r *routing.Router) {
			r.Get("/bank", bank.Index)
			r.Post("/bank/{bank}/statements", bank.StoreStatement)
			r.Put("/bank/{bank}/lines/{line}", bank.UpdateLine)
			r.Post("/bank/{bank}/lines/{line}/journal", bank.StoreJournal)
		})

		r.Middleware(access.Can{access.CompanyManage}).Group(func(r *routing.Router) {
			r.Get("/settings/company", master.ShowCompany)
			r.Put("/settings/company", master.UpdateCompany)
			r.Post("/settings/companies", master.StoreCompany)
		})
		r.Middleware(access.Can{access.UserManage}).Group(func(r *routing.Router) {
			r.Get("/users", users.Index)
			r.Post("/users", users.Store)
			r.Put("/users/{id}", users.Update)
			r.Put("/users/{id}/status", users.UpdateStatus)
		})
		r.Middleware(access.Can{access.AuditView}).Get("/audit", audit.Index)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
