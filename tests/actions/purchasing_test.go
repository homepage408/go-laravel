package actions_test

import (
	"testing"

	"app/actions"
)

func TestTheCreatorOfAPurchaseOrderCannotApproveIt(t *testing.T) {
	t.Parallel()
	o := newOffice(t)
	ctx := o.client.Context()
	if err := actions.GrantRole(ctx, o.users["purchasing-staff"].ID, o.company.ID, "purchasing-manager"); err != nil {
		t.Fatal(err)
	}

	order := o.submit("purchasing-staff", "purchase_order", actions.DocumentForm{
		VendorID: &o.vendor.ID, WarehouseID: &o.warehouse.ID,
		Lines: []actions.LineForm{{ProductID: &o.product.ID, Qty: num("1"), UnitPrice: new(num("1000"))}},
	})

	o.assertProblem(actions.Decide(o.as("purchasing-staff"), order.ID, true, ""), "document")
	o.assertProblem(actions.Decide(o.as("finance"), order.ID, true, ""), "document")
	if got := o.reload(order).Status; got != "submitted" {
		t.Errorf("status = %s, want submitted", got)
	}
}

func TestLargePurchaseOrdersNeedASecondApproval(t *testing.T) {
	t.Parallel()
	o := newOffice(t)

	order := o.submit("purchasing-staff", "purchase_order", actions.DocumentForm{
		VendorID: &o.vendor.ID, WarehouseID: &o.warehouse.ID,
		Lines: []actions.LineForm{{ProductID: &o.product.ID, Qty: num("1"), UnitPrice: new(num("100000000"))}},
	})

	if got := o.approve("purchasing-manager", order).Status; got != "submitted" {
		t.Errorf("status after the first approval = %s, want submitted", got)
	}
	if got := o.approve("executive", order).Status; got != "approved" {
		t.Errorf("status after the second approval = %s, want approved", got)
	}
}

func TestReceivingMoreThanOrderedIsRejected(t *testing.T) {
	t.Parallel()
	o := newOffice(t)
	order := o.order("10", "100")
	o.receive(order, "6")

	_, err := o.try("warehouse", "goods_receipt", actions.DocumentForm{
		Sources: []int64{order.ID}, WarehouseID: &o.warehouse.ID, Lines: o.from(order, "5"),
	})
	o.assertProblem(err, "lines")

	o.receive(order, "4")
	if got := o.reload(order).Status; got != "received" {
		t.Errorf("status = %s, want received", got)
	}
	o.assertReconciled()
}

func TestABillOutsideTheToleranceIsHeldUntilReleased(t *testing.T) {
	t.Parallel()
	o := newOffice(t)
	receipt := o.receive(o.order("10", "100000"), "10")

	bill := o.bill(receipt, "V-1", "10", "120000")
	if bill.Status != "held" {
		t.Fatalf("status = %s, want held", bill.Status)
	}
	_, err := o.try("finance", "vendor_payment", actions.DocumentForm{
		VendorID: &o.vendor.ID, BankAccountID: &o.bank.ID,
		Lines: []actions.LineForm{{TargetID: &bill.ID, Amount: num("100000")}},
	})
	o.assertProblem(err, "lines")

	if got := o.approve("purchasing-manager", bill).Status; got != "posted" {
		t.Errorf("status = %s, want posted", got)
	}
	o.assertBalances(map[string]string{"2102": "0", "5102": "200000", "1401": "132000", "2101": "-1332000"})
	o.assertReconciled()
}

func TestAVendorInvoiceIsBilledOnce(t *testing.T) {
	t.Parallel()
	o := newOffice(t)
	receipt := o.receive(o.order("10", "100"), "10")
	o.bill(receipt, "V-1", "4", "100")

	lines := o.from(receipt, "4")
	_, err := o.try("finance", "vendor_bill", actions.DocumentForm{Sources: []int64{receipt.ID}, Reference: "v-1", Lines: lines})
	o.assertProblem(err, "reference")
}

func TestReturnsBeforeAndAfterBillingKeepTheLedgerInStep(t *testing.T) {
	t.Parallel()
	o := newOffice(t)
	receipt := o.receive(o.order("10", "1000"), "10")

	returnGoods := func(qty string) {
		o.submit("warehouse", "purchase_return", actions.DocumentForm{Sources: []int64{receipt.ID}, Lines: o.from(receipt, qty)})
		o.assertReconciled()
	}

	returnGoods("3")
	o.assertBalances(map[string]string{"1301": "7000", "2102": "-7000", "2101": "0"})

	bill := o.bill(receipt, "V-1", "7", "1000")
	returnGoods("2")
	o.assertBalances(map[string]string{"1301": "5000", "2102": "0", "2101": "-5550", "1401": "550"})
	if got := o.reload(bill).Open(); !got.Equal(num("5550")) {
		t.Errorf("open on the bill = %s, want 5550", got)
	}
}

func TestARevisedOrderCannotDropWhatWasReceived(t *testing.T) {
	t.Parallel()
	o := newOffice(t)
	order := o.order("10", "100")
	o.receive(order, "6")

	if err := actions.Revise(o.as("purchasing-staff"), order.ID, "jumlah berubah"); err != nil {
		t.Fatal(err)
	}
	lines := must(actions.LinesOf(o.client.Context(), order.ID))(t)
	save := func(qty string) error {
		_, err := actions.SaveDocument(o.as("purchasing-staff"), actions.KindNamed("purchase_order"), order.ID, actions.DocumentForm{
			VendorID: &o.vendor.ID, WarehouseID: &o.warehouse.ID, DocDate: o.day,
			Lines: []actions.LineForm{{ID: lines[0].ID, ProductID: &o.product.ID, Qty: num(qty), UnitPrice: new(num("100"))}},
		})

		return err
	}

	o.assertProblem(save("5"), "lines")
	if err := save("6"); err != nil {
		t.Fatal(err)
	}
	if err := actions.Submit(o.as("purchasing-staff"), order.ID); err != nil {
		t.Fatal(err)
	}
	if got := o.approve("purchasing-manager", order); got.Status != "received" || got.Revision != 1 {
		t.Errorf("order is %s at revision %d, want received at 1", got.Status, got.Revision)
	}
}

func TestExpenseBillsWithholdIncomeTax(t *testing.T) {
	t.Parallel()
	o := newOffice(t)
	account := func(code string) *int64 {
		return new(o.id(`SELECT id FROM chart_of_accounts WHERE company_id = ? AND code = ?`, o.company.ID, code))
	}
	line := actions.LineForm{
		AccountID: account("6103"), Description: "Jasa audit", Qty: num("1"), UnitPrice: new(num("10000000")), TaxCodeID: o.vat,
		WithholdingCodeID: new(o.id(`SELECT id FROM tax_codes WHERE company_id = ? AND code = 'PPH23-JASA'`, o.company.ID)),
	}

	bill := o.approve("accountant", o.submit("finance", "expense_bill", actions.DocumentForm{
		VendorID: &o.vendor.ID, Reference: "J-1", Lines: []actions.LineForm{line},
	}))
	if !bill.Total.Equal(num("10900000")) {
		t.Errorf("total = %s, want 10900000", bill.Total)
	}
	o.assertBalances(map[string]string{"6103": "10000000", "1401": "1100000", "2202": "-200000", "2101": "-10900000"})

	line.AccountID = account("2101")
	_, err := o.try("finance", "expense_bill", actions.DocumentForm{VendorID: &o.vendor.ID, Reference: "J-2", Lines: []actions.LineForm{line}})
	o.assertProblem(err, "lines")
}

func TestAnAdvanceWithVATIsUsedOnALaterBill(t *testing.T) {
	t.Parallel()
	o := newOffice(t)

	advance := o.approve("accountant", o.submit("finance", "vendor_payment", actions.DocumentForm{
		VendorID: &o.vendor.ID, BankAccountID: &o.bank.ID, Total: num("555000"), AdvanceTaxCodeID: o.vat,
	}))
	o.assertBalances(map[string]string{"1403": "500000", "1401": "55000", "1102": "-555000"})
	o.assertReconciled()

	bill := o.bill(o.receive(o.order("100", "10000"), "100"), "V-1", "100", "10000")
	use := func(amount string) {
		o.submit("finance", "vendor_advance", actions.DocumentForm{
			Sources: []int64{advance.ID}, Lines: []actions.LineForm{{TargetID: &bill.ID, Amount: num(amount)}},
		})
		o.assertReconciled()
	}
	use("111000")
	use("444000")

	o.assertBalances(map[string]string{"1403": "0", "1401": "110000", "2101": "-555000"})
	if got := o.reload(bill).Status; got != "partial" {
		t.Errorf("bill is %s, want partial", got)
	}
}

func TestReversingAReceiptUndoesStockAndJournal(t *testing.T) {
	t.Parallel()
	o := newOffice(t)
	order := o.order("10", "100")
	receipt := o.receive(order, "10")
	bill := o.bill(receipt, "V-1", "10", "100")

	o.assertProblem(o.reverse("warehouse", receipt), "document")
	if err := o.reverse("finance", bill); err != nil {
		t.Fatal(err)
	}
	if err := o.reverse("warehouse", receipt); err != nil {
		t.Fatal(err)
	}

	o.assertBalances(map[string]string{"1301": "0", "2102": "0", "2101": "0", "1401": "0"})
	if got := o.reload(order).Status; got != "approved" {
		t.Errorf("order is %s, want approved", got)
	}
	o.assertReconciled()
}
