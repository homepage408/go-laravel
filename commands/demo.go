package commands

import (
	"context"
	"crypto/rand"
	"fmt"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/access"
	"app/actions"
	"app/models"
)

// Demo makes a separate company with a person per role and two months of trade, to try everything out.
type Demo struct{}

func (*Demo) Name() string { return "erp:demo" }
func (*Demo) Description() string {
	return "Create a demo company with sample transactions and a user for every role"
}

func (*Demo) Run(ctx context.Context, c *console.Console) error {
	if config.From(ctx).App.Env == "production" {
		c.Error("Demo users don't belong in production.")

		return console.Exit(1)
	}
	exists, err := model.Query[models.Company]().WhereEq("code", "DEMO").Exists(ctx)
	if err != nil {
		return err
	}
	if exists {
		c.Error("The demo company already exists.")

		return console.Exit(1)
	}

	password := strings.ToLower(rand.Text()[:16])
	err = db.Transaction(ctx, func(ctx context.Context) error {
		return (&demo{ctx: ctx, users: map[string]*models.User{}}).build(password)
	})
	if err != nil {
		return err
	}

	var rows [][]string
	for _, role := range access.Roles {
		rows = append(rows, []string{role.Name, demoEmail(role.Slug)})
	}
	c.Table([]string{"Role", "Email"}, rows)
	c.Successf("Demo company created. Everyone's password is: %s", password)

	return nil
}

func demoEmail(role string) string { return role + "@demo.test" }

type demo struct {
	ctx     context.Context
	company models.Company
	users   map[string]*models.User
	forms   int
}

func (d *demo) build(password string) error {
	if err := actions.SyncRoles(d.ctx); err != nil {
		return err
	}
	d.company = models.Company{
		Code: "DEMO", Name: "PT Kopi Demo", Currency: "IDR", IsTaxable: true, IsActive: true, TaxID: new("0000000000000000"), Address: new("Jl. Contoh No. 1, Jakarta"),
		MaxDiscountPercent: number("10"), PriceTolerancePercent: number("1"), PriceToleranceAmount: number("100000"),
	}
	if err := model.Create(d.ctx, &d.company); err != nil {
		return err
	}
	if err := actions.SetUpCompany(d.ctx, d.company); err != nil {
		return err
	}

	hashed, err := hash.Make(d.ctx, password)
	if err != nil {
		return err
	}
	for _, role := range access.Roles {
		user := models.User{Name: role.Name + " Demo", Email: demoEmail(role.Slug), Password: hashed}
		if err := model.Create(d.ctx, &user); err != nil {
			return err
		}
		if err := actions.GrantRole(d.ctx, user.ID, d.company.ID, role.Slug); err != nil {
			return err
		}
		d.users[role.Slug] = &user
	}

	return d.trade()
}

func number(text string) numeric.Decimal { return numeric.MustParse(text) }

func (d *demo) as(role string) (context.Context, error) {
	return actions.AsUser(d.ctx, d.users[role].ID, d.company.ID, 0)
}

func (d *demo) id(query string, args ...any) (int64, error) {
	return db.SelectOne[int64](d.ctx, query, append([]any{d.company.ID}, args...)...)
}

// post saves a document, submits it, and lets the approvers approve it in order.
func (d *demo) post(role, kind string, form actions.DocumentForm, approvers ...string) (*models.Document, error) {
	d.forms++
	form.Key = fmt.Sprintf("demo:%d", d.forms)
	ctx, err := d.as(role)
	if err != nil {
		return nil, err
	}
	doc, err := actions.SaveDocument(ctx, actions.KindNamed(kind), 0, form)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", kind, err)
	}
	if err := actions.Submit(ctx, doc.ID); err != nil {
		return nil, fmt.Errorf("%s: %w", kind, err)
	}
	for _, approver := range approvers {
		if ctx, err = d.as(approver); err != nil {
			return nil, err
		}
		if err := actions.Decide(ctx, doc.ID, true, ""); err != nil {
			return nil, fmt.Errorf("approving %s: %w", kind, err)
		}
	}
	saved, err := model.Find[models.Document](d.ctx, doc.ID)

	return &saved, err
}

// from takes over every line of a document, or a part of it.
func (d *demo) from(doc *models.Document, part string) ([]actions.LineForm, error) {
	lines, err := actions.LinesOf(d.ctx, doc.ID)
	if err != nil {
		return nil, err
	}
	taken := make([]actions.LineForm, len(lines))
	for i, line := range lines {
		taken[i] = actions.LineForm{SourceLineID: &line.ID, Qty: line.Qty.Mul(number(part)).Round(0)}
	}

	return taken, nil
}

func (d *demo) trade() error {
	unit, err := d.id(`SELECT id FROM uoms WHERE company_id = ? AND code = 'PCS'`)
	if err != nil {
		return err
	}
	vat, err := d.id(`SELECT id FROM tax_codes WHERE company_id = ? AND code = 'PPN'`)
	if err != nil {
		return err
	}
	withholding, err := d.id(`SELECT id FROM tax_codes WHERE company_id = ? AND code = 'PPH23-JASA'`)
	if err != nil {
		return err
	}
	term, err := d.id(`SELECT id FROM payment_terms WHERE company_id = ? AND code = 'NET30'`)
	if err != nil {
		return err
	}
	bank, err := d.id(`SELECT id FROM bank_accounts WHERE company_id = ? AND code = 'BANK'`)
	if err != nil {
		return err
	}
	bankLedger, err := d.id(`SELECT id FROM chart_of_accounts WHERE company_id = ? AND code = '1102'`)
	if err != nil {
		return err
	}
	capital, err := d.id(`SELECT id FROM chart_of_accounts WHERE company_id = ? AND code = '3101'`)
	if err != nil {
		return err
	}
	services, err := d.id(`SELECT id FROM chart_of_accounts WHERE company_id = ? AND code = '6103'`)
	if err != nil {
		return err
	}

	main := models.Warehouse{CompanyID: d.company.ID, Code: "PUSAT", Name: "Gudang Pusat", IsActive: true}
	shop := models.Warehouse{CompanyID: d.company.ID, Code: "TOKO", Name: "Gudang Toko", IsActive: true}
	for _, warehouse := range []*models.Warehouse{&main, &shop} {
		if err := model.Create(d.ctx, warehouse); err != nil {
			return err
		}
	}
	category := models.ProductCategory{CompanyID: d.company.ID, Code: "KOPI", Name: "Kopi", IsActive: true}
	if err := model.Create(d.ctx, &category); err != nil {
		return err
	}
	var products []models.Product
	for _, item := range [][4]string{
		{"KOPI-GAYO", "Kopi Gayo 250 g", "52000", "79000"}, {"KOPI-TORAJA", "Kopi Toraja 250 g", "58000", "89000"},
		{"KOPI-KINTAMANI", "Kopi Kintamani 250 g", "55000", "85000"}, {"FILTER-V60", "Kertas saring V60 isi 100", "31000", "48000"},
		{"GILING-MANUAL", "Gilingan manual", "210000", "325000"}, {"KOPI-LIBERIKA", "Kopi Liberika 250 g", "61000", "95000"},
	} {
		product := models.Product{
			CompanyID: d.company.ID, ProductCategoryID: &category.ID, UOMID: unit, SKU: item[0], Name: item[1], Type: "goods", IsActive: true,
			StandardCost: number(item[2]), SellingPrice: number(item[3]), SalesTaxCodeID: &vat, PurchaseTaxCodeID: &vat,
		}
		if err := model.Create(d.ctx, &product); err != nil {
			return err
		}
		products = append(products, product)
	}
	var vendors []models.Vendor
	for i, name := range []string{"CV Tani Gayo", "PT Alat Seduh", "Kantor Akuntan Contoh"} {
		vendor := models.Vendor{CompanyID: d.company.ID, Code: fmt.Sprintf("V-%03d", i+1), Name: name, PaymentTermID: &term, IsActive: true}
		if err := model.Create(d.ctx, &vendor); err != nil {
			return err
		}
		vendors = append(vendors, vendor)
	}
	var customers []models.Customer
	for i, name := range []string{"Kedai Pagi", "Toko Sumber Rasa", "Hotel Contoh"} {
		customer := models.Customer{
			CompanyID: d.company.ID, Code: fmt.Sprintf("C-%03d", i+1), Name: name, PaymentTermID: &term, IsActive: true,
			CreditLimit: number("50000000"), Address: new("Jl. Pelanggan No. " + fmt.Sprint(i+1)),
		}
		if err := model.Create(d.ctx, &customer); err != nil {
			return err
		}
		customers = append(customers, customer)
	}

	today := actions.Today(d.ctx)
	ago := func(days int) date.Date { return date.Of(date.Now(d.ctx).AddDate(0, 0, -days)) }
	start := number("150000000")
	if _, err := d.post("accountant", "journal", actions.DocumentForm{DocDate: ago(60), Notes: "Setoran modal awal", Lines: []actions.LineForm{
		{AccountID: &bankLedger, Debit: start}, {AccountID: &capital, Credit: start},
	}}, "executive"); err != nil {
		return err
	}

	// Two rounds of buying: ordered, received, billed, and the first one paid.
	for round, day := range []int{55, 20} {
		vendor := &vendors[round]
		var lines []actions.LineForm
		for i := range products[:5] {
			lines = append(lines, actions.LineForm{ProductID: &products[i].ID, Qty: number("100"), UnitPrice: &products[i].StandardCost, TaxCodeID: &vat})
		}
		order, err := d.post("purchasing-staff", "purchase_order", actions.DocumentForm{DocDate: ago(day), VendorID: &vendor.ID, WarehouseID: &main.ID, Lines: lines}, "purchasing-manager")
		if err != nil {
			return err
		}
		taken, err := d.from(order, "1")
		if err != nil {
			return err
		}
		receipt, err := d.post("warehouse", "goods_receipt", actions.DocumentForm{DocDate: ago(day - 4), Sources: []int64{order.ID}, WarehouseID: &main.ID, Lines: taken})
		if err != nil {
			return err
		}
		if taken, err = d.from(receipt, "1"); err != nil {
			return err
		}
		bill, err := d.post("finance", "vendor_bill", actions.DocumentForm{DocDate: ago(day - 5), Sources: []int64{receipt.ID}, Reference: fmt.Sprintf("INV/%d", 1001+round), Lines: taken})
		if err != nil {
			return err
		}
		if round == 0 {
			if _, err := d.post("finance", "vendor_payment", actions.DocumentForm{
				DocDate: ago(day - 25), VendorID: &vendor.ID, BankAccountID: &bank, Lines: []actions.LineForm{{TargetID: &bill.ID, Amount: bill.Total}},
			}, "accountant"); err != nil {
				return err
			}
		}
	}

	if _, err := d.post("finance", "expense_bill", actions.DocumentForm{DocDate: ago(15), VendorID: &vendors[2].ID, Reference: "JASA/77", Lines: []actions.LineForm{{
		AccountID: &services, Description: "Jasa pembukuan", Qty: number("1"), UnitPrice: new(number("5000000")), TaxCodeID: &vat, WithholdingCodeID: &withholding,
	}}}, "accountant"); err != nil {
		return err
	}

	// Sales through both months. The oldest are paid, one is late, and the last still waits for its delivery.
	for i, day := range []int{45, 38, 33, 24, 16, 9, 3, 0} {
		customer := &customers[i%3]
		var lines []actions.LineForm
		for j := range 2 {
			product := &products[(i+j)%5]
			lines = append(lines, actions.LineForm{ProductID: &product.ID, Qty: number(fmt.Sprint(8 + 3*((i+j)%4))), UnitPrice: &product.SellingPrice, TaxCodeID: &vat})
		}
		order, err := d.post("sales", "sales_order", actions.DocumentForm{DocDate: ago(day), CustomerID: &customer.ID, WarehouseID: &main.ID, Lines: lines})
		if err != nil {
			return err
		}
		if order.Status == "held" || day == 0 {
			continue
		}
		taken, err := d.from(order, "1")
		if err != nil {
			return err
		}
		delivery, err := d.post("warehouse", "delivery_order", actions.DocumentForm{DocDate: ago(day - 1), Sources: []int64{order.ID}, Lines: taken})
		if err != nil {
			return err
		}
		if day == 3 {
			continue
		}
		if taken, err = d.from(delivery, "1"); err != nil {
			return err
		}
		invoice, err := d.post("finance", "customer_invoice", actions.DocumentForm{DocDate: ago(day - 1), Sources: []int64{delivery.ID}, Lines: taken})
		if err != nil {
			return err
		}
		if day > 35 {
			if _, err := d.post("finance", "customer_receipt", actions.DocumentForm{
				DocDate: ago(day - 15), CustomerID: &customer.ID, BankAccountID: &bank, Lines: []actions.LineForm{{TargetID: &invoice.ID, Amount: invoice.Total}},
			}); err != nil {
				return err
			}
		}
		if day == 16 {
			taken, err := d.from(delivery, "0.2")
			if err != nil {
				return err
			}
			if _, err := d.post("warehouse", "sales_return", actions.DocumentForm{DocDate: ago(10), Sources: []int64{delivery.ID}, WarehouseID: &main.ID, Notes: "Kemasan rusak", Lines: taken[:1]}, "sales-manager"); err != nil {
				return err
			}
		}
	}

	transfer, err := d.post("warehouse", "stock_transfer", actions.DocumentForm{DocDate: ago(8), WarehouseID: &main.ID, ToWarehouseID: &shop.ID, Lines: []actions.LineForm{
		{ProductID: &products[0].ID, Qty: number("20")}, {ProductID: &products[1].ID, Qty: number("20")},
	}})
	if err != nil {
		return err
	}
	taken, err := d.from(transfer, "1")
	if err != nil {
		return err
	}
	if _, err := d.post("warehouse", "transfer_receipt", actions.DocumentForm{DocDate: ago(7), Sources: []int64{transfer.ID}, Lines: taken}); err != nil {
		return err
	}

	// One order waits for approval, so the inbox isn't empty.
	_, err = d.post("purchasing-staff", "purchase_order", actions.DocumentForm{DocDate: today, VendorID: &vendors[0].ID, WarehouseID: &main.ID, Lines: []actions.LineForm{
		{ProductID: &products[5].ID, Qty: number("50"), UnitPrice: &products[5].StandardCost, TaxCodeID: &vat},
	}})

	return err
}
