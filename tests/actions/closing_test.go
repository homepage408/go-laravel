package actions_test

import (
	"encoding/xml"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"

	"app/actions"
	"app/reports"
	"app/table"
)

// inJanuary is an office that trades in January 2026.
func inJanuary(t *testing.T) *office {
	t.Helper()
	o := newOffice(t)
	o.travel(2026, time.January, 20)

	return o
}

func (o *office) travel(year int, month time.Month, day int) {
	o.client.TravelTo(time.Date(year, month, day, 5, 0, 0, 0, time.UTC))
	o.day = date.Date{Year: year, Month: month, Day: day}
}

func (o *office) month(month time.Month) date.Date {
	return date.Date{Year: 2026, Month: month, Day: 1}
}

func (o *office) period(month time.Month, status, reason string) error {
	return actions.SetPeriodStatus(o.as("accountant"), o.month(month), status, reason)
}

func (o *office) report(slug string, params reports.Params) reports.Result {
	o.t.Helper()

	return must(reports.Named(slug).Build(o.as("accountant"), params))(o.t)
}

func total(rows []table.Row, key string) numeric.Decimal {
	var sum numeric.Decimal
	for _, row := range rows {
		sum = sum.Add(row.Decimal(key))
	}

	return sum
}

func TestAMonthClosesInSteps(t *testing.T) {
	t.Parallel()
	o := inJanuary(t)
	o.receive(o.order("10", "10000"), "10")

	o.assertProblem(o.period(time.January, "closing", ""), "period")
	o.travel(2026, time.February, 3)
	o.assertProblem(o.period(time.January, "locked", ""), "period")
	if err := o.period(time.January, "closing", ""); err != nil {
		t.Fatal(err)
	}

	order := o.order("10", "10000")
	late := actions.DocumentForm{
		DocDate: date.Date{Year: 2026, Month: time.January, Day: 31}, Sources: []int64{order.ID}, WarehouseID: &o.warehouse.ID, Lines: o.from(order, "10"),
	}
	if _, err := o.try("warehouse", "goods_receipt", late); err == nil {
		t.Error("the warehouse posted into a month that is closing")
	}

	if err := o.period(time.January, "locked", ""); err != nil {
		t.Fatal(err)
	}
	o.assertProblem(o.period(time.January, "open", " "), "reason")
	if err := o.period(time.January, "open", "faktur terlambat"); err != nil {
		t.Fatal(err)
	}
	if _, err := o.try("warehouse", "goods_receipt", late); err != nil {
		t.Errorf("posting into the reopened month: %v", err)
	}
	o.client.AssertDatabaseHas("audit_logs", db.Values{"entity_type": "period", "action": "open", "reason": "faktur terlambat"})
}

func TestUnbilledDeliveriesAreAccruedOnce(t *testing.T) {
	t.Parallel()
	o := inJanuary(t)
	o.receive(o.order("10", "10000"), "10")
	delivery := o.deliver(o.sell("4", "15000"), "4")
	o.invoice(delivery, "1")
	o.travel(2026, time.February, 2)
	if err := o.period(time.January, "closing", ""); err != nil {
		t.Fatal(err)
	}

	for range 2 {
		if amount := must(actions.AccrueUnbilled(o.as("accountant"), o.month(time.January)))(t); !amount.Equal(num("45000")) {
			t.Errorf("accrued %s, want 45000", amount)
		}
	}
	january := o.report("profit-loss", reports.Params{From: new(o.month(time.January)), To: new(actions.PeriodEnd(o.month(time.January)))})
	if !found(january.Rows, "60000") {
		t.Errorf("January's revenue isn't 60000: %v", january.Rows)
	}
	// The next month takes it back, so invoicing the rest doesn't count twice.
	o.invoice(delivery, "3")
	o.assertBalances(map[string]string{"4101": "-60000"})
}

func found(rows []table.Row, amount string) bool {
	for _, row := range rows {
		for _, value := range row {
			if number, ok := value.(numeric.Decimal); ok && number.Equal(num(amount)) {
				return true
			}
		}
	}

	return false
}

func TestClosingTheYearMovesTheProfit(t *testing.T) {
	t.Parallel()
	o := newOffice(t)
	o.travel(2026, time.December, 10)
	o.receive(o.order("10", "10000"), "10")
	o.invoice(o.deliver(o.sell("4", "15000"), "4"), "4")
	o.travel(2027, time.January, 5)
	if err := o.period(time.December, "closing", ""); err != nil {
		t.Fatal(err)
	}
	if err := actions.CloseYear(o.as("accountant"), 2026); err != nil {
		t.Fatal(err)
	}

	o.assertBalances(map[string]string{"4101": "0", "5101": "0"})
	retained := must(db.SelectOne[numeric.Decimal](o.client.Context(), `
		SELECT SUM(lines.credit - lines.debit) FROM journal_lines AS lines JOIN journal_entries ON journal_entries.id = journal_entry_id
		JOIN chart_of_accounts AS accounts ON accounts.id = account_id WHERE is_closing AND account_type = 'equity'
	`))(t)
	if !retained.Equal(num("20000")) {
		t.Errorf("retained earnings got %s, want 20000", retained)
	}
	o.assertProblem(actions.CloseYear(o.as("accountant"), 2026), "period")
	// The year's own report still shows what was earned.
	report := o.report("profit-loss", reports.Params{From: &date.Date{Year: 2026, Month: 1, Day: 1}, To: &date.Date{Year: 2026, Month: 12, Day: 31}})
	if !found(report.Rows, "20000") {
		t.Errorf("the profit of 2026 vanished from its report: %v", report.Rows)
	}
}

func TestReportsAgreeWithTheLedger(t *testing.T) {
	t.Parallel()
	o := newOffice(t)
	bill := o.bill(o.receive(o.order("100", "10000"), "100"), "INV-1", "60", "10000")
	o.approve("accountant", o.pay("finance", "vendor_payment", bill, "300000"))
	invoice := o.invoice(o.deliver(o.sell("40", "15000"), "40"), "30")
	o.pay("finance", "customer_receipt", invoice, "100000")

	equal := func(name string, got, want numeric.Decimal) {
		t.Helper()
		if !got.Equal(want) || want.IsZero() {
			t.Errorf("%s: report %s, ledger %s", name, got, want)
		}
	}
	params := reports.Params{}
	equal("receivables", o.report("receivables", params).Totals.Decimal("open"), o.balance("1201"))
	equal("payables", o.report("payables", params).Totals.Decimal("open"), o.balance("2101").Neg())
	equal("stock value", o.report("stock-value", params).Totals.Decimal("value"), o.balance("1301"))
	trial := o.report("trial-balance", params)
	equal("trial balance", trial.Totals.Decimal("debit"), trial.Totals.Decimal("credit"))
	for _, row := range o.report("reconciliation", params).Rows {
		if !row.Decimal("difference").IsZero() {
			t.Errorf("reconciliation: %v", row)
		}
	}
	o.assertReconciled()
}

func TestABankStatementIsMatchedWithTheLedger(t *testing.T) {
	t.Parallel()
	o := newOffice(t)
	bill := o.bill(o.receive(o.order("10", "10000"), "10"), "INV-1", "10", "10000")
	o.approve("accountant", o.pay("finance", "vendor_payment", bill, "111000"))
	day := time.Date(o.day.Year, o.day.Month, o.day.Day, 0, 0, 0, 0, time.UTC).Format("02/01/2006")
	read := func() int64 {
		t.Helper()
		sheet := must(table.Read("csv", strings.NewReader("Tanggal,Keterangan,Jumlah\n"+day+",Transfer pemasok,\"-111.000,00\"\n"+day+",Biaya admin,-6500\n")))(t)

		return must(actions.ImportStatement(o.as("accountant"), o.bank, sheet))(t)
	}

	if added := read(); added != 2 {
		t.Fatalf("%d lines were read, want 2", added)
	}
	if added := read(); added != 0 {
		t.Errorf("reading the same file again added %d lines", added)
	}
	if matched := must(actions.MatchObvious(o.as("accountant"), o.bank))(t); matched != 1 {
		t.Errorf("%d lines matched, want 1", matched)
	}

	fee := must(db.SelectOne[int64](o.client.Context(), `SELECT id FROM bank_statement_lines WHERE journal_line_id IS NULL`))(t)
	account := must(db.SelectOne[int64](o.client.Context(), `SELECT id FROM chart_of_accounts WHERE company_id = ? AND code = '6103'`, o.company.ID))(t)
	journal := must(actions.DraftFromStatement(o.as("accountant"), o.bank, fee, account))(t)
	if err := actions.Submit(o.as("accountant"), journal.ID); err != nil {
		t.Fatal(err)
	}
	o.approve("executive", journal)
	if matched := must(actions.MatchObvious(o.as("accountant"), o.bank))(t); matched != 1 {
		t.Errorf("the bank fee's journal didn't match its line")
	}
}

func TestTheCoretaxFileHoldsTheCompleteInvoices(t *testing.T) {
	t.Parallel()
	o := newOffice(t)
	o.receive(o.order("10", "10000"), "10")
	invoice := o.invoice(o.deliver(o.sell("4", "15000"), "4"), "4")
	list := func() []actions.TaxInvoice {
		return must(actions.TaxInvoices(o.as("accountant"), actions.PeriodStart(o.day), actions.PeriodEnd(o.day)))(t)
	}

	if incomplete := list(); len(incomplete) != 1 || len(incomplete[0].Problems) == 0 {
		t.Fatalf("an invoice without tax numbers passed the check: %+v", incomplete)
	}
	_, _, err := actions.CoretaxFile(o.as("accountant"), list())
	o.assertProblem(err, "period")

	for _, query := range []string{
		`UPDATE companies SET tax_id = '1234567890123456'`,
		`UPDATE customers SET tax_id = '6543210987654321', address = 'Jl. Merdeka & Co'`,
	} {
		if _, err := db.Exec(o.client.Context(), query); err != nil {
			t.Fatal(err)
		}
	}
	content, count, err := actions.CoretaxFile(o.as("accountant"), list())
	if err != nil || count != 1 {
		t.Fatalf("%d invoices, %v", count, err)
	}
	var file struct {
		TIN      string
		Invoices []struct {
			TrxCode, RefDesc, BuyerTin, BuyerCountry, BuyerAdress, SellerIDTKU string
			Lines                                                              []struct {
				Qty, TaxBase, OtherTaxBase, VATRate, VAT string
			} `xml:"ListOfGoodService>GoodService"`
		} `xml:"ListOfTaxInvoice>TaxInvoice"`
	}
	if err := xml.Unmarshal(content, &file); err != nil {
		t.Fatal(err)
	}
	got := file.Invoices[0]
	// 12% of 11/12 of the price is what a non-luxury good pays.
	if got.TrxCode != "04" || got.RefDesc != *invoice.Number || got.BuyerTin != "6543210987654321" || got.BuyerCountry != "IND" ||
		got.BuyerAdress != "Jl. Merdeka & Co" || got.SellerIDTKU != "1234567890123456000000" ||
		got.Lines[0].TaxBase != "60000.00" || got.Lines[0].OtherTaxBase != "55000.00" || got.Lines[0].VATRate != "12" || got.Lines[0].VAT != "6600.00" {
		t.Errorf("file = %+v", got)
	}
}
