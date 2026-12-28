package table

import (
	"encoding/csv"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
	"go.laravel.com/numeric"
)

const maxRows = 5000

// Sheet is a spreadsheet that someone uploaded.
type Sheet struct {
	Rows [][]string
	// typed reports whether numbers and dates arrive in the file's own format, as in Excel, instead of as typed text.
	typed bool
}

// Read reads a CSV or XLSX file. The error message is meant for the person who uploaded it.
func Read(extension string, file io.Reader) (Sheet, error) {
	sheet := Sheet{typed: strings.EqualFold(extension, "xlsx")}

	if sheet.typed {
		// The limits keep a small file from unpacking into a huge one.
		book, err := excelize.OpenReader(file, excelize.Options{RawCellValue: true, UnzipSizeLimit: 64 << 20, UnzipXMLSizeLimit: 32 << 20})
		if err != nil {
			return sheet, fmt.Errorf("File Excel ini tidak dapat dibaca.")
		}
		defer book.Close()

		rows, err := book.Rows(book.GetSheetName(0))
		if err != nil {
			return sheet, fmt.Errorf("File Excel ini tidak dapat dibaca.")
		}
		defer rows.Close()
		for rows.Next() {
			cells, err := rows.Columns()
			if err != nil {
				return sheet, fmt.Errorf("File Excel ini tidak dapat dibaca.")
			}
			if err := sheet.add(cells); err != nil {
				return sheet, err
			}
		}

		return sheet, nil
	}

	content, err := io.ReadAll(file)
	if err != nil {
		return sheet, err
	}
	body := strings.TrimPrefix(string(content), "\ufeff")
	reader := csv.NewReader(strings.NewReader(body))
	header, _, _ := strings.Cut(body, "\n")
	if strings.Count(header, ";") > strings.Count(header, ",") {
		reader.Comma = ';'
	}
	reader.FieldsPerRecord = -1
	reader.LazyQuotes = true
	for {
		cells, err := reader.Read()
		if err == io.EOF {
			return sheet, nil
		}
		if err != nil {
			return sheet, fmt.Errorf("File CSV ini tidak dapat dibaca.")
		}
		if err := sheet.add(cells); err != nil {
			return sheet, err
		}
	}
}

func (s *Sheet) add(cells []string) error {
	empty := true
	for i := range cells {
		cells[i] = strings.TrimSpace(cells[i])
		empty = empty && cells[i] == ""
	}
	if empty {
		return nil
	}
	if len(s.Rows) > maxRows {
		return fmt.Errorf("File ini punya lebih dari %d baris. Bagi menjadi beberapa file.", maxRows)
	}
	s.Rows = append(s.Rows, cells)

	return nil
}

var (
	thousands = regexp.MustCompile(`^-?\d{1,3}(\.\d{3})+(,\d+)?$`)
	comma     = regexp.MustCompile(`^-?\d+,\d+$`)
	english   = regexp.MustCompile(`^-?\d{1,3}(,\d{3})+(\.\d+)?$`)
)

// Number reads a number the way it is written in Indonesia, so "1.500,25" is 1500.25.
func (s Sheet) Number(text string) string {
	text = strings.TrimSpace(strings.TrimPrefix(text, "Rp"))
	if s.typed {
		if decimal, err := numeric.Parse(text); err == nil {
			// Excel stores 0.1 as 0.10000000000000001...
			return decimal.Round(4).String()
		}
	}

	switch {
	case thousands.MatchString(text), comma.MatchString(text):
		return strings.ReplaceAll(strings.ReplaceAll(text, ".", ""), ",", ".")
	case english.MatchString(text):
		return strings.ReplaceAll(text, ",", "")
	}

	return text
}

// Date reads a date written as 2026-12-31 or 31/12/2026, or an Excel date.
func (s Sheet) Date(text string) string {
	if s.typed {
		if serial, err := numeric.Parse(text); err == nil {
			if moment, err := excelize.ExcelDateToTime(serial.Float64(), false); err == nil {
				return moment.Format(time.DateOnly)
			}
		}
	}
	for _, layout := range []string{time.DateOnly, "02/01/2006", "2/1/2006", "02-01-2006", "02.01.2006"} {
		if day, err := time.Parse(layout, text); err == nil {
			return day.Format(time.DateOnly)
		}
	}

	return text
}
