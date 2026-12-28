package actions_test

import (
	"testing"

	"go.laravel.com/db"

	"app/actions"
	"app/models"
)

func (o *office) id(query string, args ...any) int64 {
	o.t.Helper()

	return must(db.SelectOne[int64](o.client.Context(), query, args...))(o.t)
}

// stockUp puts opening stock in the main warehouse.
func (o *office) stockUp(qty, cost string) *models.Document {
	o.t.Helper()

	return o.approve("accountant", o.submit("finance", "stock_adjustment", actions.DocumentForm{
		WarehouseID: &o.warehouse.ID, Variant: "opening", Notes: "Saldo awal",
		Lines: []actions.LineForm{{ProductID: &o.product.ID, Qty: num(qty), UnitPrice: new(num(cost))}},
	}))
}

func TestConfirmedOrdersReserveStock(t *testing.T) {
	t.Parallel()
	o := newOffice(t)
	o.stockUp("10", "100")

	first, second := o.sell("8", "200"), o.sell("5", "200")
	if got := o.stock().QtyReserved; !got.Equal(num("10")) {
		t.Errorf("reserved = %s, want 10", got)
	}

	// The second order only got 2, so it can't take what the first one holds.
	_, err := o.try("warehouse", "delivery_order", actions.DocumentForm{Sources: []int64{second.ID}, Lines: o.from(second, "3")})
	o.assertProblem(err, "document")

	o.deliver(first, "8")
	if err := actions.Close(o.as("sales"), second.ID, "pelanggan batal"); err != nil {
		t.Fatal(err)
	}
	stock := o.stock()
	if !stock.QtyOnHand.Equal(num("2")) || !stock.QtyReserved.IsZero() {
		t.Errorf("stock = %s with %s reserved, want 2 with none", stock.QtyOnHand, stock.QtyReserved)
	}
	o.assertReconciled()
}

func TestOrdersOverTheCreditLimitOrWithLateInvoicesAreHeld(t *testing.T) {
	t.Parallel()
	o := newOffice(t)
	o.stockUp("100", "100")
	db.Exec(o.client.Context(), `UPDATE customers SET credit_limit = 5000 WHERE id = ?`, o.customer.ID)

	if got := o.sell("5", "1000").Status; got != "held" {
		t.Errorf("an order of 5550 is %s, want held", got)
	}
	within := o.sell("2", "1000")
	if within.Status != "confirmed" {
		t.Errorf("an order of 2220 is %s, want confirmed", within.Status)
	}
	if got := o.sell("3", "1000").Status; got != "held" {
		t.Errorf("a second order that passes the limit is %s, want held", got)
	}

	o.invoice(o.deliver(within, "2"), "2")
	db.Exec(o.client.Context(), `UPDATE documents SET due_date = CURRENT_DATE - 1 WHERE kind = 'customer_invoice'`)
	late := o.sell("1", "100")
	if late.Status != "held" {
		t.Errorf("an order with a late invoice is %s, want held", late.Status)
	}
	if got := o.approve("sales-manager", late).Status; got != "confirmed" {
		t.Errorf("a released order is %s, want confirmed", got)
	}
}

func TestLargeDiscountsNeedApproval(t *testing.T) {
	t.Parallel()
	o := newOffice(t)

	quotation := o.submit("sales", "quotation", actions.DocumentForm{
		CustomerID: &o.customer.ID,
		Lines:      []actions.LineForm{{ProductID: &o.product.ID, Qty: num("1"), UnitPrice: new(num("1000")), DiscountPercent: num("10.5")}},
	})
	if quotation.Status != "held" {
		t.Errorf("status = %s, want held", quotation.Status)
	}
}

func TestReturnedGoodsComeBackAtTheirOriginalCost(t *testing.T) {
	t.Parallel()
	o := newOffice(t)
	o.stockUp("10", "100")
	delivery := o.deliver(o.sell("10", "200"), "10")
	invoice := o.invoice(delivery, "10")
	o.stockUp("10", "300")

	lines := o.from(delivery, "2")
	lines[0].DamagedQty = num("1")
	o.approve("sales-manager", o.submit("warehouse", "sales_return", actions.DocumentForm{
		Sources: []int64{delivery.ID}, WarehouseID: &o.warehouse.ID, Lines: lines,
	}))

	o.assertBalances(map[string]string{
		"1301": "3200", "5101": "700", "5103": "100", "4101": "-2000", "4102": "600", "2201": "-154", "1201": "1554",
	})
	if got := o.reload(invoice).Open(); !got.Equal(num("1554")) {
		t.Errorf("open on the invoice = %s, want 1554", got)
	}
	o.assertReconciled()
}

func TestACreditForAPaidInvoiceIsRefunded(t *testing.T) {
	t.Parallel()
	o := newOffice(t)
	o.stockUp("10", "100")
	delivery := o.deliver(o.sell("10", "1000"), "10")
	o.pay("finance", "customer_receipt", o.invoice(delivery, "10"), "11100")

	credit := o.approve("sales-manager", o.submit("warehouse", "sales_return", actions.DocumentForm{
		Sources: []int64{delivery.ID}, WarehouseID: &o.warehouse.ID, Lines: o.from(delivery, "1"),
	}))
	o.assertReconciled()
	o.assertBalances(map[string]string{"1201": "-1110"})

	o.approve("accountant", o.pay("finance", "customer_refund", credit, "1110"))
	o.assertBalances(map[string]string{"1201": "0", "1102": "9990"})
	o.assertReconciled()
}

func TestReceiptsRecordWithheldTaxAndAdvances(t *testing.T) {
	t.Parallel()
	o := newOffice(t)
	o.stockUp("10", "100")
	invoice := o.invoice(o.deliver(o.sell("10", "1000"), "10"), "10")

	receipt := o.submit("finance", "customer_receipt", actions.DocumentForm{
		CustomerID: &o.customer.ID, BankAccountID: &o.bank.ID, Total: num("12000"),
		Lines: []actions.LineForm{{TargetID: &invoice.ID, Amount: num("11100"), Withheld: num("200")}},
	})
	o.assertBalances(map[string]string{"1102": "12000", "1402": "200", "1201": "0", "2103": "-1100"})
	o.assertReconciled()

	if err := o.reverse("finance", receipt); err != nil {
		t.Fatal(err)
	}
	o.assertBalances(map[string]string{"1102": "0", "1402": "0", "1201": "11100", "2103": "0"})
	o.assertReconciled()
}

func TestSubmittingTwicePostsOnce(t *testing.T) {
	t.Parallel()
	o := newOffice(t)
	receipt := o.receive(o.order("10", "100"), "10")

	if err := actions.Submit(o.as("warehouse"), receipt.ID); err != nil {
		t.Fatal(err)
	}
	o.client.AssertDatabaseCount("stock_ledger_entries", 1)
	o.client.AssertDatabaseCount("journal_entries", 1)
}

func TestSavingTheSameFormTwiceMakesOneDraft(t *testing.T) {
	t.Parallel()
	o := newOffice(t)
	form := actions.DocumentForm{Key: "same", DocDate: o.day, CustomerID: &o.customer.ID, Lines: []actions.LineForm{{ProductID: &o.product.ID, Qty: num("1")}}}

	for range 2 {
		must(actions.SaveDocument(o.as("sales"), actions.KindNamed("quotation"), 0, form))(t)
	}
	o.client.AssertDatabaseCount("documents", 1)
}

func TestLockedPeriodsRejectPosting(t *testing.T) {
	t.Parallel()
	o := newOffice(t)
	order := o.order("10", "100")
	db.Exec(o.client.Context(), `UPDATE fiscal_periods SET status = 'locked'`)

	_, err := o.try("warehouse", "goods_receipt", actions.DocumentForm{
		Sources: []int64{order.ID}, WarehouseID: &o.warehouse.ID, Lines: o.from(order, "10"),
	})
	o.assertProblem(err, "doc_date")
	o.client.AssertDatabaseEmpty("journal_entries")
	o.client.AssertDatabaseEmpty("stock_ledger_entries")
}

func TestTransfersPassThroughTransit(t *testing.T) {
	t.Parallel()
	o := newOffice(t)
	o.stockUp("10", "100")
	branch := models.Warehouse{CompanyID: o.company.ID, Code: "G2", Name: "Gudang Cabang", IsActive: true}
	o.create(&branch)

	transfer := o.submit("warehouse", "stock_transfer", actions.DocumentForm{
		WarehouseID: &o.warehouse.ID, ToWarehouseID: &branch.ID,
		Lines: []actions.LineForm{{ProductID: &o.product.ID, Qty: num("6")}},
	})
	o.assertBalances(map[string]string{"1301": "400", "1302": "600"})
	o.assertReconciled()

	receive := func(good, lost string) {
		lines := o.from(transfer, good)
		lines[0].DamagedQty = num(lost)
		o.submit("warehouse", "transfer_receipt", actions.DocumentForm{Sources: []int64{transfer.ID}, Lines: lines})
		o.assertReconciled()
	}
	receive("4", "0")
	receive("1", "1")

	o.assertBalances(map[string]string{"1301": "900", "1302": "0", "5103": "100"})
	if got := o.reload(transfer).Status; got != "received" {
		t.Errorf("transfer is %s, want received", got)
	}
}

func TestACountPostsTheDifferenceFromTheFrozenList(t *testing.T) {
	t.Parallel()
	o := newOffice(t)
	o.stockUp("10", "100")
	ctx := o.as("warehouse")
	kind := actions.KindNamed("stock_count")

	count := must(actions.SaveDocument(ctx, kind, 0, actions.DocumentForm{Key: "count", DocDate: o.day, WarehouseID: &o.warehouse.ID}))(t)
	o.assertProblem(actions.Submit(ctx, count.ID), "document")

	o.deliver(o.sell("2", "200"), "2")
	lines := must(actions.LinesOf(ctx, count.ID))(t)
	must(actions.SaveDocument(ctx, kind, count.ID, actions.DocumentForm{
		DocDate: o.day, WarehouseID: &o.warehouse.ID, Lines: []actions.LineForm{{ID: lines[0].ID, CountedQty: new(num("9"))}},
	}))(t)
	if err := actions.Submit(ctx, count.ID); err != nil {
		t.Fatal(err)
	}
	o.approve("accountant", count)

	if got := o.stock().QtyOnHand; !got.Equal(num("7")) {
		t.Errorf("stock = %s, want 7", got)
	}
	o.assertReconciled()
}

func TestWarehouseStaffCannotSetTheCostOfStock(t *testing.T) {
	t.Parallel()
	o := newOffice(t)
	o.approve("accountant", o.submit("warehouse", "stock_adjustment", actions.DocumentForm{
		WarehouseID: &o.warehouse.ID, Variant: "correction", Notes: "Ditemukan",
		Lines: []actions.LineForm{{ProductID: &o.product.ID, Qty: num("5"), UnitPrice: new(num("999"))}},
	}))
	if got := o.stock().TotalValue; !got.IsZero() {
		t.Errorf("stock value = %s, want 0", got)
	}
}

func TestDelegatesDecideWhileTheApproverIsAway(t *testing.T) {
	t.Parallel()
	o := newOffice(t)
	adjustment := o.submit("warehouse", "stock_adjustment", actions.DocumentForm{
		WarehouseID: &o.warehouse.ID, Variant: "correction", Notes: "Ditemukan",
		Lines: []actions.LineForm{{ProductID: &o.product.ID, Qty: num("1"), UnitPrice: new(num("100"))}},
	})
	o.assertProblem(actions.Decide(o.as("finance"), adjustment.ID, true, ""), "document")

	db.Exec(o.client.Context(), `
		INSERT INTO approval_delegations (company_id, from_user_id, to_user_id, starts_on, ends_on) VALUES (?, ?, ?, ?, ?)
	`, o.company.ID, o.users["accountant"].ID, o.users["finance"].ID, actions.Today(o.client.Context()), actions.Today(o.client.Context()))
	if got := o.approve("finance", adjustment).Status; got != "posted" {
		t.Errorf("status = %s, want posted", got)
	}
}
