package table

import (
	"bytes"
	"fmt"
	"strings"
	"time"

	"codeberg.org/go-pdf/fpdf"
	"github.com/xuri/excelize/v2"
	"go.laravel.com/numeric"
)

var months = []string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"}

// Jakarta is where the application's days begin.
var Jakarta = time.FixedZone("WIB", 7*60*60)

// Format writes a value the way it is read in Indonesia.
func Format(kind string, value any) string {
	if value == nil {
		return ""
	}

	text := fmt.Sprint(value)
	switch kind {
	case Money:
		return grouped(text, 2)
	case Qty, Percent:
		return grouped(text, 4)
	case Date:
		if day, err := time.Parse(time.DateOnly, text); err == nil {
			return fmt.Sprintf("%d %s %d", day.Day(), months[day.Month()-1], day.Year())
		}
	case DateTime:
		if moment, err := time.Parse(time.RFC3339, text); err == nil {
			moment = moment.In(Jakarta)

			return fmt.Sprintf("%d %s %d %s", moment.Day(), months[moment.Month()-1], moment.Year(), moment.Format("15.04"))
		}
	case Bool:
		if text == "true" {
			return "Ya"
		}

		return "Tidak"
	}

	return text
}

func grouped(text string, places int) string {
	decimal, err := numeric.Parse(text)
	if err != nil {
		return text
	}

	whole, fraction, _ := strings.Cut(decimal.Round(places).Abs().String(), ".")
	for i := len(whole) - 3; i > 0; i -= 3 {
		whole = whole[:i] + "." + whole[i:]
	}
	if fraction = strings.TrimRight(fraction, "0"); fraction != "" {
		if places == 2 && len(fraction) == 1 {
			fraction += "0"
		}
		whole += "," + fraction
	}
	if decimal.Sign() < 0 {
		return "-" + whole
	}

	return whole
}

// Labels translates status codes for exports. The screen has its own copy in resources/js/lib/status.ts.
var Labels = map[string]string{
	"draft": "Draf", "submitted": "Menunggu persetujuan", "held": "Tertahan", "rejected": "Ditolak", "cancelled": "Dibatalkan",
	"approved": "Disetujui", "partial": "Sebagian", "ordered": "Sudah dipesan", "received": "Diterima", "closed": "Ditutup",
	"posted": "Diposting", "paid": "Lunas", "reversed": "Dibalik", "sent": "Terkirim", "accepted": "Diterima pelanggan",
	"declined": "Ditolak pelanggan", "confirmed": "Dikonfirmasi", "delivered": "Terkirim penuh", "shipped": "Dalam perjalanan",
	"open": "Terbuka", "closing": "Sedang ditutup", "locked": "Dikunci", "pending": "Menunggu", "active": "Aktif", "replaced": "Diganti",
	"void": "Batal",
}

func label(column Column, value any) string {
	text := Format(column.Type, value)
	if column.Type == Status && Labels[text] != "" {
		return Labels[text]
	}

	return text
}

// Excel writes the table with real numbers and dates, so people can calculate with it.
func (t Table) Excel(title string) ([]byte, error) {
	file := excelize.NewFile()
	defer file.Close()

	const sheet = "Laporan"
	if err := file.SetSheetName("Sheet1", sheet); err != nil {
		return nil, err
	}
	bold, err := file.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true}})
	if err != nil {
		return nil, err
	}
	styles := map[string]int{}
	for kind, format := range map[string]string{Money: "#,##0.00", Qty: "#,##0.####", Percent: "#,##0.####", Date: "dd/mm/yyyy"} {
		if styles[kind], err = file.NewStyle(&excelize.Style{CustomNumFmt: &format}); err != nil {
			return nil, err
		}
	}

	writer, err := file.NewStreamWriter(sheet)
	if err != nil {
		return nil, err
	}
	for i := range t.Columns {
		if err := writer.SetColWidth(i+1, i+1, 20); err != nil {
			return nil, err
		}
	}

	header := make([]any, len(t.Columns))
	for i, column := range t.Columns {
		header[i] = excelize.Cell{StyleID: bold, Value: column.Label}
	}
	if err := writer.SetRow("A1", []any{excelize.Cell{StyleID: bold, Value: title}}); err != nil {
		return nil, err
	}
	if err := writer.SetRow("A3", header); err != nil {
		return nil, err
	}

	rows := t.Rows
	if t.Totals != nil {
		rows = append(rows[:len(rows):len(rows)], t.Totals)
	}
	for i, row := range rows {
		cells := make([]any, len(t.Columns))
		for j, column := range t.Columns {
			cells[j] = excelize.Cell{StyleID: styles[column.Type], Value: excelValue(column, row[column.Key])}
		}
		if err := writer.SetRow(fmt.Sprintf("A%d", i+4), cells); err != nil {
			return nil, err
		}
	}
	if err := writer.Flush(); err != nil {
		return nil, err
	}

	buffer, err := file.WriteToBuffer()
	if err != nil {
		return nil, err
	}

	return buffer.Bytes(), nil
}

func excelValue(column Column, value any) any {
	if value == nil {
		return nil
	}

	text := fmt.Sprint(value)
	switch column.Type {
	case Money, Qty, Percent:
		if decimal, err := numeric.Parse(text); err == nil {
			return decimal.Float64()
		}
	case Date:
		if day, err := time.Parse(time.DateOnly, text); err == nil {
			return day
		}
	}

	return label(column, value)
}

// PDF writes the table on A4, sideways when it has many columns.
func (t Table) PDF(title, company string, filters []string) ([]byte, error) {
	orientation := "P"
	if len(t.Columns) > 6 {
		orientation = "L"
	}
	page := NewPage(orientation, company)
	page.Heading(title, filters)
	page.Table(t)

	return page.Bytes()
}

// Page draws documents and reports in one style.
type Page struct {
	*fpdf.Fpdf
	text func(string) string
}

func NewPage(orientation, company string) *Page {
	pdf := fpdf.New(orientation, "mm", "A4", "")
	page := &Page{Fpdf: pdf, text: pdf.UnicodeTranslatorFromDescriptor("")}
	pdf.SetMargins(14, 14, 14)
	pdf.SetAutoPageBreak(true, 16)
	pdf.AliasNbPages("")
	pdf.SetFooterFunc(func() {
		pdf.SetY(-11)
		pdf.SetFont("Helvetica", "", 8)
		pdf.SetTextColor(86, 98, 122)
		pdf.CellFormat(0, 5, page.text(fmt.Sprintf("%s  |  Halaman %d dari {nb}", company, pdf.PageNo())), "", 0, "L", false, 0, "")
	})
	pdf.AddPage()

	return page
}

func (p *Page) Width() float64 {
	width, _ := p.GetPageSize()

	return width - 28
}

func (p *Page) Heading(title string, details []string) {
	p.SetTextColor(36, 56, 184)
	p.SetFont("Helvetica", "B", 16)
	p.MultiCell(0, 8, p.text(title), "", "L", false)
	p.SetTextColor(86, 98, 122)
	p.SetFont("Helvetica", "", 9)
	for _, detail := range details {
		p.MultiCell(0, 4.6, p.text(detail), "", "L", false)
	}
	p.Ln(4)
}

func (p *Page) Paragraph(text string, bold bool) {
	style := ""
	if bold {
		style = "B"
	}
	p.SetTextColor(19, 27, 42)
	p.SetFont("Helvetica", style, 9)
	p.MultiCell(0, 4.8, p.text(text), "", "L", false)
}

func (p *Page) Table(t Table) {
	widths := p.widths(t)
	header := func() {
		p.SetFont("Helvetica", "B", 8)
		p.SetTextColor(86, 98, 122)
		p.SetDrawColor(131, 144, 163)
		for i, column := range t.Columns {
			p.CellFormat(widths[i], 6.5, p.fit(column.Label, widths[i]), "B", 0, align(column), false, 0, "")
		}
		p.Ln(-1)
		p.SetFont("Helvetica", "", 8)
		p.SetTextColor(19, 27, 42)
		p.SetDrawColor(220, 226, 232)
	}
	header()

	draw := func(row Row, border string) {
		height := 5.6
		_, pageHeight := p.GetPageSize()
		if p.GetY()+height > pageHeight-16 {
			p.AddPage()
			header()
		}
		for i, column := range t.Columns {
			text := label(column, row[column.Key])
			if i == 0 {
				if level, ok := row["level"].(int); ok {
					text = strings.Repeat("    ", level) + text
				}
			}
			p.CellFormat(widths[i], height, p.fit(text, widths[i]), border, 0, align(column), false, 0, "")
		}
		p.Ln(-1)
	}
	for _, row := range t.Rows {
		if strong, _ := row["strong"].(bool); strong {
			p.SetFont("Helvetica", "B", 8)
		}
		draw(row, "B")
		p.SetFont("Helvetica", "", 8)
	}
	if t.Totals != nil {
		p.SetFont("Helvetica", "B", 8)
		draw(t.Totals, "T")
	}
	p.Ln(4)
}

func align(column Column) string {
	switch column.Type {
	case Money, Qty, Percent:
		return "R"
	}

	return "L"
}

// widths shares the page between columns by how much text they hold.
func (p *Page) widths(t Table) []float64 {
	p.SetFont("Helvetica", "B", 8)
	wanted := make([]float64, len(t.Columns))
	total := 0.0
	for i, column := range t.Columns {
		wanted[i] = p.GetStringWidth(p.text(column.Label)) + 4
		for _, row := range append(t.Rows[:min(len(t.Rows), 200):min(len(t.Rows), 200)], t.Totals) {
			wanted[i] = max(wanted[i], min(80, p.GetStringWidth(p.text(label(column, row[column.Key])))+4))
		}
		total += wanted[i]
	}
	for i := range wanted {
		wanted[i] *= p.Width() / total
	}

	return wanted
}

// fit shortens text that is wider than its cell.
func (p *Page) fit(text string, width float64) string {
	encoded := p.text(text)
	if p.GetStringWidth(encoded) <= width-2 {
		return encoded
	}
	runes := []rune(text)
	for len(runes) > 1 && p.GetStringWidth(p.text(string(runes)+"..")) > width-2 {
		runes = runes[:len(runes)-1]
	}

	return p.text(string(runes) + "..")
}

func (p *Page) Bytes() ([]byte, error) {
	var buffer bytes.Buffer
	err := p.Output(&buffer)

	return buffer.Bytes(), err
}

// Template is an empty sheet with only the headers, for people to fill in.
func (t Table) Template() ([]byte, error) {
	file := excelize.NewFile()
	defer file.Close()

	header := make([]any, len(t.Columns))
	for i, column := range t.Columns {
		header[i] = column.Label
	}
	if err := file.SetSheetRow("Sheet1", "A1", &header); err != nil {
		return nil, err
	}
	last, err := excelize.ColumnNumberToName(len(t.Columns))
	if err != nil {
		return nil, err
	}
	if err := file.SetColWidth("Sheet1", "A", last, 22); err != nil {
		return nil, err
	}
	buffer, err := file.WriteToBuffer()
	if err != nil {
		return nil, err
	}

	return buffer.Bytes(), nil
}
