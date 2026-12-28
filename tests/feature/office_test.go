package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/webtest"

	"app/actions"
	"app/commands"
	"app/handlers/master"
	"app/jobs"
)

func TestAnOrderGoesFromFormToApproval(t *testing.T) {
	t.Parallel()
	d := newDemo(t)
	vendor := d.id(`SELECT id FROM vendors WHERE company_id = ? ORDER BY id LIMIT 1`, d.company)
	product := d.id(`SELECT id FROM products WHERE company_id = ? ORDER BY id LIMIT 1`, d.company)
	warehouse := d.id(`SELECT id FROM warehouses WHERE company_id = ? ORDER BY id LIMIT 1`, d.company)
	form := map[string]any{
		"doc_date": actions.Today(d.Context()).String(), "vendor_id": vendor, "warehouse_id": warehouse, "form_key": "one-form", "submit": true,
		"lines": []map[string]any{{"product_id": product, "qty": "5", "unit_price": "52000", "discount_percent": "0"}},
	}
	count := func() int64 {
		return d.id(`SELECT COUNT(*) FROM documents WHERE company_id = ? AND kind = 'purchase_order'`, d.company)
	}
	before := count()

	d.accepted(d.as("purchasing-staff").PostJSON("/documents/purchase_order", form))
	// A double click sends the same form twice.
	d.PostJSON("/documents/purchase_order", form)
	if got := count(); got != before+1 {
		t.Fatalf("%d orders were made, want 1", got-before)
	}
	id := d.id(`SELECT MAX(id) FROM documents WHERE company_id = ? AND kind = 'purchase_order'`, d.company)
	transitions := fmt.Sprintf("/documents/purchase_order/%d/transitions", id)
	d.AssertDatabaseHas("documents", db.Values{"id": id, "status": "submitted"})

	d.PostJSON(transitions, map[string]any{"action": "approve"})
	d.AssertDatabaseHas("documents", db.Values{"id": id, "status": "submitted"})
	d.accepted(d.as("purchasing-manager").PostJSON(transitions, map[string]any{"action": "approve"}))
	d.AssertDatabaseHas("documents", db.Values{"id": id, "status": "approved"})
}

func TestAnAttachmentIsOnlyForPeopleWhoSeeTheDocument(t *testing.T) {
	t.Parallel()
	d := newDemo(t)
	path := d.path("vendor_bill")

	d.accepted(d.as("finance").Upload(path+"/attachments", nil, webtest.File{Field: "file", Name: "faktur.pdf", Content: []byte("%PDF-1.4 isi")}))
	file := fmt.Sprintf("%s/attachments/%d", path, d.id(`SELECT id FROM attachments LIMIT 1`))
	d.Get(file).AssertOK()
	d.Upload(path+"/attachments", nil, webtest.File{Field: "file", Name: "virus.exe", Content: []byte("MZ")}).AssertInvalid("file")
	d.as("warehouse").Get(file).AssertForbidden()
	// Naming a document that they do see doesn't help.
	d.Get(strings.Replace(file, path, d.path("goods_receipt"), 1)).AssertNotFound()
}

func TestMasterDataIsValidatedAndProtected(t *testing.T) {
	t.Parallel()
	d := newDemo(t)
	d.as("purchasing-staff")

	d.accepted(d.PostJSON("/master/categories", map[string]any{"code": "TEH", "name": "Teh", "is_active": true}))
	d.AssertDatabaseHas("product_categories", db.Values{"company_id": d.company, "code": "TEH"})
	d.PostJSON("/master/categories", map[string]any{"code": "TEH", "name": "Teh lagi", "is_active": true}).AssertInvalid("code")
	d.PostJSON("/master/categories", map[string]any{"code": "", "name": ""}).AssertInvalid("code", "name")

	used := d.id(`SELECT id FROM vendors WHERE company_id = ? AND code = 'V-001'`, d.company)
	d.DeleteJSON(fmt.Sprintf("/master/vendors/%d", used)).AssertInvalid("delete")
	d.as("sales").PostJSON("/master/vendors", map[string]any{"code": "V", "name": "V"}).AssertForbidden()
}

func TestAVendorsNewBankAccountNeedsSomeoneElse(t *testing.T) {
	t.Parallel()
	d := newDemo(t)
	vendor := d.id(`SELECT id FROM vendors WHERE company_id = ? ORDER BY id LIMIT 1`, d.company)

	d.accepted(d.as("purchasing-staff").PostJSON("/vendor-banks", map[string]any{"vendor_id": vendor, "bank_name": "BCA", "account_number": "123", "account_name": "Tani"}))
	account := d.id(`SELECT id FROM vendor_bank_accounts LIMIT 1`)
	path := fmt.Sprintf("/vendor-banks/%d", account)
	d.PutJSON(path, map[string]any{"approve": true}).AssertForbidden()

	d.exec(`UPDATE vendor_bank_accounts SET requested_by = (SELECT id FROM users WHERE email = 'finance@demo.test')`)
	d.as("finance").PutJSON(path, map[string]any{"approve": true}).AssertInvalid("decision")
	d.accepted(d.as("executive").PutJSON(path, map[string]any{"approve": true}))
	d.AssertDatabaseHas("vendor_bank_accounts", db.Values{"id": account, "status": "active"})
}

func TestRiskyRolesNeedAConfirmation(t *testing.T) {
	t.Parallel()
	d := newDemo(t)
	d.as("super-admin")
	form := map[string]any{
		"name": "Budi", "email": "Budi@example.com", "password": "kata-sandi-panjang",
		"grants": []map[string]any{{"role": "finance"}, {"role": "accountant"}},
	}

	d.PostJSON("/users", form).AssertInvalid("conflicts")
	d.AssertDatabaseMissing("users", db.Values{"email": "budi@example.com"})
	form["confirmed"] = true
	d.accepted(d.PostJSON("/users", form))

	budi := d.id(`SELECT id FROM users WHERE email = 'budi@example.com'`)
	d.AssertDatabaseHas("audit_logs", db.Values{"entity_type": "user", "entity_id": budi, "action": "roles"})
	d.accepted(d.PutJSON(fmt.Sprintf("/users/%d/status", budi), map[string]any{"active": false}))
	d.NewBrowser().Post("/login", url.Values{"email": {"budi@example.com"}, "password": {"kata-sandi-panjang"}}).AssertInvalid("email")

	self := d.id(`SELECT id FROM users WHERE email = 'super-admin@demo.test'`)
	d.PutJSON(fmt.Sprintf("/users/%d/status", self), map[string]any{"active": false}).AssertInvalid("active")
}

func TestThePasswordNeedsTheCurrentOne(t *testing.T) {
	t.Parallel()
	d := newDemo(t)
	old, err := hash.Make(d.Context(), "kata-sandi-lama")
	if err != nil {
		t.Fatal(err)
	}
	d.exec(`UPDATE users SET password = ? WHERE email = 'sales@demo.test'`, old)
	d.as("sales")
	form := map[string]any{"current_password": "salah", "password": "kata-sandi-baru", "password_confirmation": "kata-sandi-baru"}

	d.PutJSON("/settings/password", form).AssertInvalid("current_password")
	form["current_password"] = "kata-sandi-lama"
	d.accepted(d.PutJSON("/settings/password", form))
	d.NewBrowser().Post("/login", url.Values{"email": {"sales@demo.test"}, "password": {"kata-sandi-baru"}}).AssertRedirect("/dashboard")
}

func TestTwoFactorCanBeRequired(t *testing.T) {
	t.Parallel()
	d := newDemo(t)
	d.exec(`UPDATE companies SET require_two_factor = TRUE WHERE id = ?`, d.company)

	d.as("accountant").Get("/dashboard").AssertRedirect("/settings/two-factor")
	d.Get("/settings/two-factor").AssertOK()
	d.as("warehouse").Get("/dashboard").AssertOK()
}

func TestProductsAreImportedAllOrNothing(t *testing.T) {
	t.Parallel()
	d := newDemo(t)
	d.as("purchasing-staff")
	upload := func(rows string) string {
		res := d.Upload("/imports/products", nil, webtest.File{Field: "file", Name: "produk.csv", Content: []byte(rows)})
		d.accepted(res)

		return res.Request.URL.Path
	}

	bad := upload("SKU,Nama,Satuan dasar\nBARU-1,Produk baru,PCS\nBARU-2,,TIDAK-ADA\n")
	d.Get(bad).AssertOK().AssertInertiaMatches(func(props *webtest.JSON) { props.Equals("wrong", 1).Equals("total", 2).Etc() })
	d.PutJSON(bad, nil)
	d.AssertDatabaseMissing("products", db.Values{"sku": "BARU-1"})

	good := upload("SKU,Nama,Satuan dasar\nBARU-1,Produk baru,PCS\nBARU-2,Produk kedua,PCS\n")
	d.accepted(d.PutJSON(good, nil))
	d.AssertDatabaseHas("products", db.Values{"sku": "BARU-1", "company_id": d.company})
	d.AssertDatabaseHas("products", db.Values{"sku": "BARU-2"})
	d.PutJSON(good, nil)
	d.AssertDatabaseCount("products", 8)
}

func TestTheDailyChecksRun(t *testing.T) {
	t.Parallel()
	d := newDemo(t)
	if err := commands.ReconcileCompanies(d.Context()); err != nil {
		t.Fatal(err)
	}
	d.AssertDatabaseHas("reconciliation_runs", db.Values{"company_id": d.company, "differences": 0})
	d.Command("erp:reconcile").AssertSuccessful()

	// Change a balance behind the ledger's back, as a bug would.
	d.exec(`UPDATE stock_balances SET total_value = total_value + 1 WHERE id = (SELECT MIN(id) FROM stock_balances WHERE qty_on_hand > 0)`)
	d.Command("erp:reconcile").AssertFailed()
}

func TestALongReportIsOnlyForWhoAskedForIt(t *testing.T) {
	t.Parallel()
	d := newDemo(t)
	accountant := d.id(`SELECT id FROM users WHERE email = 'accountant@demo.test'`)
	d.exec(`INSERT INTO exports (company_id, user_id, report, format, filters, status, expires_at, created_at, updated_at)
		VALUES (?, ?, 'general-ledger', 'xlsx', json_build_object('account_id', (SELECT id FROM chart_of_accounts WHERE company_id = ? AND code = '1102'),
			'from', '2026-01-01', 'to', '2099-12-31'), 'queued', NOW() + interval '1 day', NOW(), NOW())`, d.company, accountant, d.company)
	export := d.id(`SELECT id FROM exports`)

	d.Attempt(jobs.ExportReport{ExportID: export})
	d.AssertDatabaseHas("exports", db.Values{"id": export, "status": "ready"})
	path := fmt.Sprintf("/exports/%d", export)
	if res := d.as("accountant").Get(path); res.Status != 200 || !strings.HasPrefix(res.Body, "PK") {
		t.Errorf("the download answers %d without a spreadsheet", res.Status)
	}
	d.as("auditor").Get(path).AssertNotFound()
}

func TestOpeningStockIsImportedWithItsCosts(t *testing.T) {
	t.Parallel()
	d := newDemo(t)
	d.as("warehouse").Get("/imports/opening-stock").AssertForbidden()
	d.as("finance").Get("/imports/opening-stock").AssertOK()

	res := d.Get("/imports/opening-stock/template")
	if res.Status != 200 || !strings.HasPrefix(res.Body, "PK") {
		t.Fatalf("the template answers %d without a spreadsheet", res.Status)
	}
	labels := make([]string, len(master.OpeningStockFields))
	values := map[string]string{"product_id": "KOPI-LIBERIKA", "warehouse_id": "PUSAT", "qty": "12", "unit_price": "61000"}
	cells := make([]string, len(labels))
	for i, field := range master.OpeningStockFields {
		labels[i], cells[i] = field.Label, values[field.Name]
	}
	res = d.Upload("/imports/opening-stock", nil, webtest.File{
		Field: "file", Name: "stok.csv", Content: []byte(strings.Join(labels, ",") + "\n" + strings.Join(cells, ",") + "\n"),
	})
	d.accepted(res)
	d.accepted(d.PutJSON(res.Request.URL.Path, nil))
	d.id(`SELECT documents.id FROM documents JOIN document_lines ON document_lines.document_id = documents.id
		WHERE kind = 'stock_adjustment' AND qty = 12 AND unit_price = 61000`)
}
