// Package table describes tabular data once, for the screen, Excel, and PDF.
package table

import (
	"bytes"
	"context"
	"encoding/json"
	"regexp"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/numeric"
)

// Types of columns.
const (
	Text     = "text"
	Code     = "code"
	Money    = "money"
	Qty      = "qty"
	Percent  = "percent"
	Date     = "date"
	DateTime = "datetime"
	Status   = "status"
	Bool     = "bool"
)

type Column struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Type  string `json:"type"`
	// Secondary columns are hidden on narrow screens.
	Secondary bool `json:"secondary,omitempty"`
}

// Row holds one value per column. The keys "id", "href", "level", and "strong" steer how a row looks.
type Row map[string]any

type Table struct {
	Columns []Column `json:"columns"`
	Rows    []Row    `json:"rows"`
	Totals  Row      `json:"totals,omitempty"`
}

var timestamp = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?$`)

// Query reads rows whose columns are only known to the query. Decimals stay exact, as strings.
func Query(ctx context.Context, query string, args ...any) ([]Row, error) {
	encoded, err := db.Select[string](ctx, `SELECT row_to_json(result)::text FROM (`+query+`) AS result`, args...)
	if err != nil {
		return nil, err
	}

	rows := make([]Row, len(encoded))
	for i, text := range encoded {
		decoder := json.NewDecoder(bytes.NewReader([]byte(text)))
		decoder.UseNumber()
		if err := decoder.Decode(&rows[i]); err != nil {
			return nil, err
		}
		for key, value := range rows[i] {
			switch value := value.(type) {
			case json.Number:
				if whole, err := value.Int64(); err == nil {
					rows[i][key] = whole
				} else {
					rows[i][key] = value.String()
				}
			case map[string]any:
				for inner, number := range value {
					if number, ok := number.(json.Number); ok {
						value[inner] = number.String()
					}
				}
			case string:
				// The database keeps UTC without saying so...
				if timestamp.MatchString(value) {
					rows[i][key] = value + "Z"
				}
			}
		}
	}

	return rows, nil
}

// Decimal reads a number from a row, whatever its form.
func (r Row) Decimal(key string) numeric.Decimal {
	switch value := r[key].(type) {
	case numeric.Decimal:
		return value
	case int64:
		return numeric.FromInt(value)
	case int:
		return numeric.FromInt(int64(value))
	case string:
		decimal, _ := numeric.Parse(value)

		return decimal
	}

	return numeric.Decimal{}
}

func (r Row) Text(key string) string {
	text, _ := r[key].(string)

	return text
}

// Sum adds up money columns into the totals row.
func (t *Table) Sum(label string, keys ...string) {
	t.Totals = Row{}
	if len(t.Columns) > 0 {
		t.Totals[t.Columns[0].Key] = label
	}
	for _, key := range keys {
		var total numeric.Decimal
		for _, row := range t.Rows {
			total = total.Add(row.Decimal(key))
		}
		t.Totals[key] = total
	}
}

// Like turns what someone typed into a pattern for ILIKE.
func Like(text string) string {
	text = strings.TrimSpace(text)

	return "%" + strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(text) + "%"
}
