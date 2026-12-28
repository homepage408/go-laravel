package feature_test

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/routing"
	"go.laravel.com/webtest"

	"app/access"
	"app/handlers/master"
	"app/reports"
	"app/routes"
)

// open lists the routes that are about the user's own account and work, so they need no permission.
var open = []string{
	"/", "/login", "/logout", "/two-factor-challenge", "/dashboard", "/approvals", "/workplace",
	"/settings/password", "/settings/two-factor", "/settings/two-factor/confirm",
}

func (d *demo) request(method, path string) *webtest.Response {
	switch method {
	case "GET":
		return d.Get(path)
	case "POST":
		return d.Post(path, nil)
	case "PUT":
		return d.Put(path, nil)
	case "DELETE":
		return d.Delete(path)
	}
	d.t.Fatalf("unexpected method %s", method)

	return nil
}

func TestEveryRouteNeedsAPermission(t *testing.T) {
	t.Parallel()
	d := newDemo(t)
	// The code knows no role with this name, so it grants nothing.
	d.exec(`INSERT INTO roles (name, slug, created_at, updated_at) VALUES ('Nobody', 'nobody', NOW(), NOW())`)
	d.exec(`UPDATE user_roles SET role_id = (SELECT id FROM roles WHERE slug = 'nobody') WHERE user_id = (SELECT id FROM users WHERE email = 'auditor@demo.test')`)
	d.as("auditor")

	router := routing.New()
	routes.Web(router, nil)
	fill := strings.NewReplacer("{kind}", "journal", "{resource}", "products", "{report}", "sales", "{import}", "products", "{month}", "2026-01")
	checked := 0
	for _, route := range router.Routes() {
		if slices.Contains(open, route.URI) || strings.Contains(route.URI, "fallback") || !strings.HasPrefix(route.URI, "/") || len(route.Methods) == 0 {
			continue
		}
		path := regexp.MustCompile(`\{[a-z]+\}`).ReplaceAllString(fill.Replace(route.URI), "1")
		if res := d.request(route.Methods[0], path); res.Status != 403 {
			t.Errorf("%s %s answers %d to someone without permissions, want 403", route.Methods[0], route.URI, res.Status)
		}
		checked++
	}
	if checked < 40 {
		t.Errorf("only %d routes were checked", checked)
	}
}

func TestEveryRoleOpensExactlyItsOwnPages(t *testing.T) {
	t.Parallel()
	d := newDemo(t)
	documents := map[string]int64{}
	for _, kind := range access.Kinds {
		ids, err := db.Select[int64](d.Context(), `SELECT id FROM documents WHERE company_id = ? AND kind = ? ORDER BY id LIMIT 1`, d.company, kind)
		if err != nil {
			t.Fatal(err)
		}
		if len(ids) > 0 {
			documents[kind] = ids[0]
		}
	}
	product := d.id(`SELECT id FROM products WHERE company_id = ? ORDER BY id LIMIT 1`, d.company)

	for _, role := range access.Roles {
		d.as(role.Slug)
		check := func(path string, allowed bool) {
			t.Helper()
			res := d.Get(path)
			if allowed && res.Status != 200 || !allowed && res.Status != 403 {
				t.Errorf("%s: GET %s answers %d, allowed: %v", role.Slug, path, res.Status, allowed)
			}
		}
		can := func(permissions ...string) bool {
			return slices.ContainsFunc(permissions, func(permission string) bool { return slices.Contains(role.Permissions, permission) })
		}

		for _, path := range []string{"/dashboard", "/approvals", "/settings/password", "/settings/two-factor"} {
			check(path, true)
		}
		for _, kind := range access.Kinds {
			check("/documents/"+kind, can(access.View(kind)))
			check("/documents/"+kind+"/create", can(access.Manage(kind)))
			if id := documents[kind]; id != 0 {
				check(fmt.Sprintf("/documents/%s/%d", kind, id), can(access.View(kind)))
				check(fmt.Sprintf("/documents/%s/%d/print", kind, id), can(access.View(kind)))
			}
		}
		for _, resource := range master.Resources {
			check("/master/"+resource.Slug, can(resource.View))
		}
		for _, report := range reports.All {
			path := "/reports/" + report.Slug
			check(path, can(report.Permission))
			query := map[string]string{
				"product_id": fmt.Sprintf("?product_id=%d", product),
				"account_id": fmt.Sprintf("?account_id=%d", d.id(`SELECT id FROM chart_of_accounts WHERE company_id = ? AND code = '1102'`, d.company)),
			}[report.Requires]
			if query == "" {
				query = "?"
			}
			check(path+query, can(report.Permission))
			check(path+"/export"+query+"&format=xlsx", can(report.Permission))
			check(path+"/export"+query+"&format=pdf", can(report.Permission))
		}
		for path, permissions := range map[string][]string{
			"/stock": {access.StockView}, "/vendor-banks": {access.VendorManage, access.VendorBank}, "/coretax": {access.TaxExport},
			"/periods": {access.PeriodManage}, "/bank": {access.BankReconcile}, "/settings/company": {access.CompanyManage},
			"/users": {access.UserManage}, "/audit": {access.AuditView},
			"/imports/products": {access.ProductManage}, "/imports/customers": {access.CustomerManage}, "/imports/vendors": {access.VendorManage},
			"/imports/products/template": {access.ProductManage},
			"/reports":                   {access.ReportStock, access.ReportPurchase, access.ReportSales, access.ReportFinance},
		} {
			check(path, can(permissions...))
		}
	}
	d.AssertNothingReported()
}

func TestAnotherCompanysRecordsDoNotExist(t *testing.T) {
	t.Parallel()
	d := newDemo(t)
	d.Seed("erp")
	order, product := d.document("purchase_order"), d.id(`SELECT id FROM products WHERE company_id = ? LIMIT 1`, d.company)
	// The same person now works in the other company only.
	d.exec(`UPDATE user_roles SET company_id = (SELECT id FROM companies WHERE code = 'DEFAULT') WHERE user_id = (SELECT id FROM users WHERE email = 'purchasing-staff@demo.test')`)
	d.as("purchasing-staff")

	d.Get(fmt.Sprintf("/documents/purchase_order/%d", order)).AssertNotFound()
	d.Get(fmt.Sprintf("/documents/purchase_order/%d/print", order)).AssertNotFound()
	d.Get(fmt.Sprintf("/documents/purchase_order/%d/edit", order)).AssertNotFound()
	d.PostJSON(fmt.Sprintf("/documents/purchase_order/%d/transitions", order), map[string]any{"action": "cancel", "reason": "coba"}).AssertNotFound()
	d.PutJSON(fmt.Sprintf("/master/products/%d", product), map[string]any{"sku": "X", "name": "X"}).AssertNotFound()
	d.DeleteJSON(fmt.Sprintf("/master/products/%d", product)).AssertNotFound()
	d.Get("/documents/purchase_order").AssertOK().AssertInertiaMatches(func(props *webtest.JSON) { props.Equals("matches", 0).Etc() })
	d.Get("/stock").AssertOK().AssertInertiaMatches(func(props *webtest.JSON) { props.Equals("matches", 0).Etc() })
}

func TestABranchRoleOnlySeesItsBranch(t *testing.T) {
	t.Parallel()
	d := newDemo(t)
	d.exec(`INSERT INTO branches (company_id, code, name, is_active, created_at, updated_at) VALUES (?, 'BDG', 'Bandung', TRUE, NOW(), NOW()), (?, 'SBY', 'Surabaya', TRUE, NOW(), NOW())`, d.company, d.company)
	branch := func(code string) int64 {
		return d.id(`SELECT id FROM branches WHERE company_id = ? AND code = ?`, d.company, code)
	}
	order := d.document("sales_order")
	d.exec(`UPDATE documents SET branch_id = ? WHERE id = ?`, branch("SBY"), order)
	d.exec(`UPDATE user_roles SET branch_id = ? WHERE user_id = (SELECT id FROM users WHERE email = 'sales@demo.test')`, branch("BDG"))

	d.as("sales").Get(fmt.Sprintf("/documents/sales_order/%d", order)).AssertNotFound()
	// Asking for the other branch doesn't open it.
	d.PutJSON("/workplace", map[string]any{"company_id": d.company, "branch_id": branch("SBY")})
	d.Get(fmt.Sprintf("/documents/sales_order/%d", order)).AssertNotFound()
	d.as("sales-manager").Get(fmt.Sprintf("/documents/sales_order/%d", order)).AssertOK()
}

func TestTheWarehouseNeverReceivesCosts(t *testing.T) {
	t.Parallel()
	d := newDemo(t)
	d.as("warehouse")

	for _, path := range []string{"/stock", d.path("goods_receipt"), d.path("goods_receipt") + "/print", "/reports/stock-card?product_id=" + fmt.Sprint(d.id(`SELECT id FROM products WHERE company_id = ? AND sku = 'KOPI-GAYO'`, d.company)), "/master/products"} {
		res := d.Get(path)
		res.AssertOK()
		if body := res.Body; strings.Contains(body, "52000") || strings.Contains(body, "avg_cost") {
			t.Errorf("GET %s tells the warehouse a cost", path)
		}
	}
}
