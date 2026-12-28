package actions_test

import (
	"context"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/access"
	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

// office is a company with one person per role, and records to trade with.
type office struct {
	t         *testing.T
	client    *laraveltest.Client
	company   models.Company
	users     map[string]*models.User
	product   models.Product
	warehouse models.Warehouse
	vendor    models.Vendor
	customer  models.Customer
	bank      models.BankAccount
	vat       *int64
	day       date.Date
	forms     int
}

func newOffice(t *testing.T) *office {
	t.Helper()

	client := tests.New(t).Seed("erp")
	o := &office{t: t, client: client, users: map[string]*models.User{}}
	ctx := client.Context()
	o.company = must(model.Query[models.Company]().WhereEq("code", "DEFAULT").First(ctx))(t)
	o.day = actions.Today(ctx)

	for _, role := range access.Roles {
		user := client.Create(factories.User, func(user *models.User) { user.Name = role.Name })
		if err := actions.GrantRole(ctx, user.ID, o.company.ID, role.Slug); err != nil {
			t.Fatal(err)
		}
		o.users[role.Slug] = &user
	}

	o.vat = new(must(db.SelectOne[int64](ctx, `SELECT id FROM tax_codes WHERE company_id = ? AND code = 'PPN'`, o.company.ID))(t))
	o.bank = must(model.Query[models.BankAccount]().WhereEq("company_id", o.company.ID).WhereEq("code", "BANK").First(ctx))(t)
	uom := must(model.Query[models.UOM]().WhereEq("company_id", o.company.ID).WhereEq("code", "PCS").First(ctx))(t)
	o.product = models.Product{CompanyID: o.company.ID, UOMID: uom.ID, SKU: "KOPI", Name: "Kopi", Type: "goods", IsActive: true}
	o.warehouse = models.Warehouse{CompanyID: o.company.ID, Code: "G1", Name: "Gudang Utama", IsActive: true}
	o.vendor = models.Vendor{CompanyID: o.company.ID, Code: "V1", Name: "Pemasok", IsActive: true}
	o.customer = models.Customer{CompanyID: o.company.ID, Code: "C1", Name: "Toko", CreditLimit: num("100000000"), IsActive: true}
	o.create(&o.product)
	o.create(&o.warehouse)
	o.create(&o.vendor)
	o.create(&o.customer)

	return o
}

func must[T any](value T, err error) func(t *testing.T) T {
	return func(t *testing.T) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}

		return value
	}
}

func num(text string) numeric.Decimal { return numeric.MustParse(text) }

func (o *office) create[T any](record *T) {
	o.t.Helper()
	if err := model.Create(o.client.Context(), record); err != nil {
		o.t.Fatal(err)
	}
}

func (o *office) as(role string) context.Context {
	o.t.Helper()
	active := must(access.Load(o.client.Context(), o.users[role], o.company.ID, 0))(o.t)

	return access.With(o.client.Context(), active)
}

func (o *office) try(role, kind string, form actions.DocumentForm) (*models.Document, error) {
	o.t.Helper()
	o.forms++
	form.Key = kind + string(rune('a'+o.forms))
	if form.DocDate.IsZero() {
		form.DocDate = o.day
	}
	ctx := o.as(role)

	doc, err := actions.SaveDocument(ctx, actions.KindNamed(kind), 0, form)
	if err != nil {
		return nil, err
	}

	return doc, actions.Submit(ctx, doc.ID)
}

// submit drafts and submits a document.
func (o *office) submit(role, kind string, form actions.DocumentForm) *models.Document {
	o.t.Helper()
	doc, err := o.try(role, kind, form)
	if err != nil {
		o.t.Fatalf("%s: %v", kind, err)
	}

	return o.reload(doc)
}

func (o *office) approve(role string, doc *models.Document) *models.Document {
	o.t.Helper()
	if err := actions.Decide(o.as(role), doc.ID, true, ""); err != nil {
		o.t.Fatalf("approving %s: %v", doc.Kind, err)
	}

	return o.reload(doc)
}

func (o *office) reload(doc *models.Document) *models.Document {
	o.t.Helper()

	return new(must(model.Find[models.Document](o.client.Context(), doc.ID))(o.t))
}

// from takes the given quantity of the first line of a document.
func (o *office) from(doc *models.Document, qty string) []actions.LineForm {
	o.t.Helper()
	lines := must(actions.LinesOf(o.client.Context(), doc.ID))(o.t)

	return []actions.LineForm{{SourceLineID: &lines[0].ID, Qty: num(qty)}}
}

func (o *office) order(qty, price string) *models.Document {
	o.t.Helper()

	return o.approve("purchasing-manager", o.submit("purchasing-staff", "purchase_order", actions.DocumentForm{
		VendorID: &o.vendor.ID, WarehouseID: &o.warehouse.ID,
		Lines: []actions.LineForm{{ProductID: &o.product.ID, Qty: num(qty), UnitPrice: new(num(price)), TaxCodeID: o.vat}},
	}))
}

func (o *office) receive(order *models.Document, qty string) *models.Document {
	o.t.Helper()

	return o.submit("warehouse", "goods_receipt", actions.DocumentForm{
		Sources: []int64{order.ID}, WarehouseID: &o.warehouse.ID, Lines: o.from(order, qty),
	})
}

func (o *office) bill(receipt *models.Document, reference, qty, price string) *models.Document {
	o.t.Helper()
	lines := o.from(receipt, qty)
	lines[0].UnitPrice = new(num(price))

	return o.submit("finance", "vendor_bill", actions.DocumentForm{Sources: []int64{receipt.ID}, Reference: reference, Lines: lines})
}

func (o *office) sell(qty, price string) *models.Document {
	o.t.Helper()

	return o.submit("sales", "sales_order", actions.DocumentForm{
		CustomerID: &o.customer.ID, WarehouseID: &o.warehouse.ID,
		Lines: []actions.LineForm{{ProductID: &o.product.ID, Qty: num(qty), UnitPrice: new(num(price)), TaxCodeID: o.vat}},
	})
}

func (o *office) deliver(order *models.Document, qty string) *models.Document {
	o.t.Helper()

	return o.submit("warehouse", "delivery_order", actions.DocumentForm{Sources: []int64{order.ID}, Lines: o.from(order, qty)})
}

func (o *office) invoice(delivery *models.Document, qty string) *models.Document {
	o.t.Helper()

	return o.submit("finance", "customer_invoice", actions.DocumentForm{Sources: []int64{delivery.ID}, Lines: o.from(delivery, qty)})
}

func (o *office) pay(role, kind string, target *models.Document, amount string) *models.Document {
	o.t.Helper()

	return o.submit(role, kind, actions.DocumentForm{
		VendorID: target.VendorID, CustomerID: target.CustomerID, BankAccountID: &o.bank.ID,
		Lines: []actions.LineForm{{TargetID: &target.ID, Amount: num(amount)}},
	})
}

// balance is debit minus credit of an account.
func (o *office) balance(code string) numeric.Decimal {
	o.t.Helper()

	return must(db.SelectOne[numeric.Decimal](o.client.Context(), `
		SELECT COALESCE(SUM(debit - credit), 0) FROM journal_lines
		JOIN chart_of_accounts ON chart_of_accounts.id = journal_lines.account_id
		WHERE chart_of_accounts.company_id = ? AND code = ?
	`, o.company.ID, code))(o.t)
}

func (o *office) assertBalances(want map[string]string) {
	o.t.Helper()
	for code, amount := range want {
		if got := o.balance(code); !got.Equal(num(amount)) {
			o.t.Errorf("account %s = %s, want %s", code, got, amount)
		}
	}
}

func (o *office) assertProblem(err error, field string) {
	o.t.Helper()
	found, ok := actions.AsProblem(err)
	if !ok || found.Field != field {
		o.t.Errorf("error = %v, want a problem with %s", err, field)
	}
}

func (o *office) stock() models.StockBalance {
	o.t.Helper()

	return must(model.Query[models.StockBalance]().WhereEq("product_id", o.product.ID).WhereEq("warehouse_id", o.warehouse.ID).First(o.client.Context()))(o.t)
}

func TestBuyingAndSellingMatchesTheWorkedExample(t *testing.T) {
	t.Parallel()
	o := newOffice(t)

	order := o.order("100", "10000")
	receipt := o.receive(order, "100")
	bill := o.bill(receipt, "INV-V-1", "100", "10000")
	o.approve("accountant", o.pay("finance", "vendor_payment", bill, "1110000"))

	sale := o.sell("40", "15000")
	if sale.Status != "confirmed" {
		t.Fatalf("sales order is %s: %v", sale.Status, sale.HoldReason)
	}
	invoice := o.invoice(o.deliver(sale, "40"), "40")
	if !invoice.Total.Equal(num("666000")) || !invoice.TaxAmount.Equal(num("66000")) {
		t.Errorf("invoice = %s with %s tax, want 666000 with 66000", invoice.Total, invoice.TaxAmount)
	}
	o.pay("finance", "customer_receipt", invoice, "666000")

	o.assertBalances(map[string]string{
		"1102": "-444000", "1301": "600000", "1401": "110000", "2201": "-66000",
		"4101": "-600000", "5101": "400000", "1201": "0", "2101": "0", "2102": "0", "5102": "0",
	})
	for _, doc := range []*models.Document{order, bill, sale, invoice} {
		want := map[string]string{"purchase_order": "received", "vendor_bill": "paid", "sales_order": "delivered", "customer_invoice": "paid"}[doc.Kind]
		if got := o.reload(doc).Status; got != want {
			t.Errorf("%s is %s, want %s", doc.Kind, got, want)
		}
	}
}

func (o *office) assertReconciled() {
	o.t.Helper()
	for _, check := range must(actions.Reconcile(o.as("accountant")))(o.t) {
		if !check.Difference.IsZero() {
			o.t.Errorf("%s: records %s, ledger %s", check.Name, check.Records, check.Ledger)
		}
	}
}

func (o *office) reverse(role string, doc *models.Document) error {
	o.t.Helper()

	return actions.Reverse(o.as(role), doc.ID, o.day, "salah input")
}
