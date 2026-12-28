package actions

import (
	"context"
	"encoding/xml"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/access"
	"app/table"
)

// The element names and their order follow the sample that DJP publishes with its converter (Faktur PK v1.4).
// "BuyerAdress" is misspelled there too.
type taxInvoiceBulk struct {
	XMLName  xml.Name     `xml:"TaxInvoiceBulk"`
	XSI      string       `xml:"xmlns:xsi,attr"`
	Schema   string       `xml:"xsi:noNamespaceSchemaLocation,attr"`
	TIN      string       `xml:"TIN"`
	Invoices []taxInvoice `xml:"ListOfTaxInvoice>TaxInvoice"`
}

type taxInvoice struct {
	TaxInvoiceDate      string
	TaxInvoiceOpt       string
	TrxCode             string
	AddInfo             string
	CustomDoc           string
	CustomDocMonthYear  string
	RefDesc             string
	FacilityStamp       string
	SellerIDTKU         string
	BuyerTin            string
	BuyerDocument       string
	BuyerCountry        string
	BuyerDocumentNumber string
	BuyerName           string
	BuyerAdress         string
	BuyerEmail          string
	BuyerIDTKU          string
	Goods               []taxInvoiceLine `xml:"ListOfGoodService>GoodService"`
}

type taxInvoiceLine struct {
	Opt           string
	Code          string
	Name          string
	Unit          string
	Price         string
	Qty           string
	TotalDiscount string
	TaxBase       string
	OtherTaxBase  string
	VATRate       string
	VAT           string
	STLGRate      string
	STLG          string
}

// TaxInvoice is a sales invoice on its way to Coretax. Problems lists what keeps it out of the file.
type TaxInvoice struct {
	ID           int64           `json:"id"`
	Number       string          `json:"number"`
	Date         string          `json:"doc_date"`
	Customer     string          `json:"customer"`
	TaxAmount    numeric.Decimal `json:"tax_amount"`
	TaxInvoiceNo any             `json:"tax_invoice_no"`
	Problems     []string        `json:"problems"`

	xml taxInvoice
}

// The country and unit codes follow DJP's sample file (template 1.4). Nobody has uploaded this file to Coretax yet,
// so docs/panduan.md tells the user to try one invoice first.
const (
	homeCountry = "IND"
	otherUnit   = "UM.0033"
)

// TaxInvoices prepares the invoices with VAT of a period, and checks what Coretax needs.
func TaxInvoices(ctx context.Context, from, to date.Date) ([]TaxInvoice, error) {
	active := access.From(ctx)
	rows, err := table.Query(ctx, `
		SELECT documents.id, documents.number, documents.doc_date, documents.tax_amount, documents.tax_invoice_no,
			customers.name, customers.address, customers.email, customers.tax_id, customers.nitku
		FROM documents JOIN customers ON customers.id = documents.customer_id
		WHERE documents.company_id = ? AND documents.kind = 'customer_invoice' AND documents.status IN ('posted', 'partial', 'paid')
			AND documents.tax_amount > 0 AND documents.doc_date BETWEEN ? AND ? AND (?::bigint IS NULL OR documents.branch_id = ?)
		ORDER BY documents.doc_date, documents.id
	`, active.Company.ID, from, to, active.BranchID(), active.BranchID())
	if err != nil {
		return nil, err
	}
	lines, err := table.Query(ctx, `
		SELECT lines.document_id, COALESCE(lines.description, products.name) AS name, products.type, uoms.coretax_code AS unit, tax_codes.coretax_code AS code,
			lines.qty, lines.unit_price, lines.amount, lines.tax_base, lines.tax_rate, lines.tax_amount
		FROM document_lines AS lines JOIN documents ON documents.id = lines.document_id
		LEFT JOIN products ON products.id = lines.product_id LEFT JOIN uoms ON uoms.id = lines.uom_id LEFT JOIN tax_codes ON tax_codes.id = lines.tax_code_id
		WHERE documents.company_id = ? AND documents.kind = 'customer_invoice' AND documents.doc_date BETWEEN ? AND ?
			AND (lines.product_id IS NOT NULL OR lines.account_id IS NOT NULL)
		ORDER BY lines.document_id, lines.position
	`, active.Company.ID, from, to)
	if err != nil {
		return nil, err
	}
	linesOf := map[any][]table.Row{}
	for _, line := range lines {
		linesOf[line["document_id"]] = append(linesOf[line["document_id"]], line)
	}

	seller := ""
	if active.Company.TaxID != nil {
		seller = *active.Company.TaxID
	}
	sellerPlace := placeOf(seller, active.Company.NITKU)

	invoices := make([]TaxInvoice, len(rows))
	for i, row := range rows {
		id, _ := row["id"].(int64)
		buyer := row.Text("tax_id")
		var nitku *string
		if text := row.Text("nitku"); text != "" {
			nitku = &text
		}
		invoice := TaxInvoice{
			ID: id, Number: row.Text("number"), Date: row.Text("doc_date"), Customer: row.Text("name"), TaxAmount: row.Decimal("tax_amount"),
			TaxInvoiceNo: row["tax_invoice_no"], Problems: []string{},
			xml: taxInvoice{
				TaxInvoiceDate: row.Text("doc_date"), TaxInvoiceOpt: "Normal", RefDesc: row.Text("number"), SellerIDTKU: sellerPlace,
				BuyerTin: buyer, BuyerDocument: "TIN", BuyerCountry: homeCountry, BuyerName: row.Text("name"), BuyerAdress: row.Text("address"),
				BuyerEmail: row.Text("email"), BuyerIDTKU: placeOf(buyer, nitku),
			},
		}
		lack := func(missing bool, message string) {
			if missing {
				invoice.Problems = append(invoice.Problems, message)
			}
		}
		lack(seller == "", "NPWP perusahaan belum diisi")
		lack(buyer == "", "NPWP pelanggan belum diisi")
		lack(row.Text("address") == "", "Alamat pelanggan belum diisi")

		codes := map[string]bool{}
		for _, line := range linesOf[row["id"]] {
			if line.Decimal("tax_amount").IsZero() {
				lack(true, "Ada baris tanpa PPN. Pisahkan ke faktur lain")
				continue
			}
			codes[line.Text("code")] = true
			invoice.xml.TrxCode = line.Text("code")

			unit := line.Text("unit")
			if unit == "" {
				unit = otherUnit
			}
			kind := "B"
			if line.Text("type") == "goods" {
				kind = "A"
			}
			gross := line.Decimal("qty").Mul(line.Decimal("unit_price")).Round(2)
			invoice.xml.Goods = append(invoice.xml.Goods, taxInvoiceLine{
				Opt: kind, Code: "000000", Name: line.Text("name"), Unit: unit,
				Price: fixed(line.Decimal("unit_price")), Qty: fixed(line.Decimal("qty")), TotalDiscount: fixed(gross.Sub(line.Decimal("amount"))),
				TaxBase: fixed(line.Decimal("amount")), OtherTaxBase: fixed(line.Decimal("tax_base")), VATRate: trim(line.Decimal("tax_rate")),
				VAT: fixed(line.Decimal("tax_amount")), STLGRate: "0", STLG: "0.00",
			})
		}
		lack(codes[""], "Kode transaksi Coretax belum diisi di Kode Pajak")
		lack(len(codes) > 1, "Memakai lebih dari satu kode transaksi. Pisahkan fakturnya")
		invoices[i] = invoice
	}

	return invoices, nil
}

// placeOf is the 22-digit identity of a place of business. The head office is the tax number followed by zeros.
func placeOf(taxID string, nitku *string) string {
	if nitku != nil && *nitku != "" {
		return *nitku
	}
	if taxID == "" {
		return ""
	}

	return taxID + "000000"
}

func fixed(value numeric.Decimal) string {
	text := value.Round(2).String()
	whole, fraction, _ := strings.Cut(text, ".")

	return whole + "." + (fraction + "00")[:2]
}

// CoretaxFile writes the invoices without problems as XML for the import in Coretax.
func CoretaxFile(ctx context.Context, invoices []TaxInvoice) ([]byte, int, error) {
	company := access.From(ctx).Company
	file := taxInvoiceBulk{XSI: "http://www.w3.org/2001/XMLSchema-instance", Schema: "TaxInvoice.xsd"}
	if company.TaxID != nil {
		file.TIN = *company.TaxID
	}
	for _, invoice := range invoices {
		if len(invoice.Problems) == 0 {
			file.Invoices = append(file.Invoices, invoice.xml)
		}
	}
	if len(file.Invoices) == 0 {
		return nil, 0, problem("period", "Belum ada faktur yang lengkap untuk diekspor.")
	}

	body, err := xml.MarshalIndent(file, "", "  ")

	return append([]byte(xml.Header), body...), len(file.Invoices), err
}
