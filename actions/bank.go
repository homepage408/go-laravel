package actions

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/access"
	"app/models"
	"app/table"
)

// ImportStatement reads a bank statement with the columns date, description, and either amount or debit and credit.
// Lines that were imported before are skipped, so overlapping downloads do no harm.
func ImportStatement(ctx context.Context, bank models.BankAccount, sheet table.Sheet) (added int64, err error) {
	if len(sheet.Rows) < 2 {
		return 0, problem("file", "File ini kosong.")
	}
	columns := map[string]int{}
	for i, name := range sheet.Rows[0] {
		switch strings.ToLower(name) {
		case "tanggal", "date", "tgl":
			columns["date"] = i
		case "keterangan", "description", "uraian", "deskripsi":
			columns["description"] = i
		case "jumlah", "amount", "nominal", "mutasi":
			columns["amount"] = i
		case "masuk", "kredit", "credit", "cr":
			columns["in"] = i
		case "keluar", "debit", "debet", "db":
			columns["out"] = i
		}
	}
	_, hasAmount := columns["amount"]
	_, hasIn := columns["in"]
	_, hasOut := columns["out"]
	_, hasDate := columns["date"]
	_, hasDescription := columns["description"]
	if !hasDate || !hasDescription || (!hasAmount && (!hasIn || !hasOut)) {
		return 0, problem("file", "Baris pertama harus berisi judul kolom: Tanggal, Keterangan, dan Jumlah (atau Masuk dan Keluar).")
	}

	seen := map[string]int{}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		for i, cells := range sheet.Rows[1:] {
			cell := func(name string) string {
				if index, ok := columns[name]; ok && index < len(cells) {
					return cells[index]
				}

				return ""
			}
			number := func(name string) (numeric.Decimal, error) {
				text := sheet.Number(cell(name))
				if text == "" || text == "-" {
					return numeric.Decimal{}, nil
				}

				return numeric.Parse(text)
			}

			day, err := date.Parse(sheet.Date(cell("date")))
			if err != nil {
				return problem("file", "Tanggal di baris %d tidak dikenali: \"%s\".", i+2, cell("date"))
			}
			amount, err := number("amount")
			if !hasAmount {
				var in, out numeric.Decimal
				if in, err = number("in"); err == nil {
					out, err = number("out")
				}
				amount = in.Sub(out.Abs())
			}
			if err != nil {
				return problem("file", "Jumlah di baris %d bukan angka.", i+2)
			}
			amount = amount.Round(2)
			if amount.IsZero() {
				continue
			}
			description := cell("description")
			if description == "" {
				description = "-"
			}
			if runes := []rune(description); len(runes) > 500 {
				description = string(runes[:500])
			}

			// Two equal lines in one file are two transactions, so they are told apart by their order.
			key := fmt.Sprintf("%s|%s|%s", day, description, amount.String())
			seen[key]++
			hash := sha256.Sum256(fmt.Appendf(nil, "%s|%d", key, seen[key]))
			result, err := db.Exec(ctx, `
				INSERT INTO bank_statement_lines (company_id, bank_account_id, entry_date, description, amount, fingerprint, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, ?, NOW(), NOW()) ON CONFLICT (bank_account_id, fingerprint) DO NOTHING
			`, bank.CompanyID, bank.ID, day, description, amount, hex.EncodeToString(hash[:]))
			if err != nil {
				return err
			}
			count, err := result.RowsAffected()
			if err != nil {
				return err
			}
			added += count
		}

		return Audit(ctx, Change{Action: "imported", Entity: "bank_statement", ID: bank.ID, New: map[string]any{"lines": added}})
	})

	return added, err
}

// MatchStatement ties a statement line to the ledger line of the same amount. A journal line of 0 removes the match.
func MatchStatement(ctx context.Context, bank models.BankAccount, lineID, journalLineID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		line, err := model.Query[models.BankStatementLine]().WhereEq("id", lineID).WhereEq("bank_account_id", bank.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}

		line.JournalLineID = nil
		if journalLineID != 0 {
			posted, err := model.Query[models.JournalLine]().
				WhereEq("id", journalLineID).WhereEq("company_id", bank.CompanyID).WhereEq("account_id", bank.AccountID).First(ctx)
			if err != nil {
				return err
			}
			if !posted.Debit.Sub(posted.Credit).Equal(line.Amount) {
				return problem("journal_line_id", "Jumlahnya berbeda, jadi tidak dapat dicocokkan.")
			}
			taken, err := model.Query[models.BankStatementLine]().WhereEq("journal_line_id", journalLineID).Where("id", "<>", line.ID).Exists(ctx)
			if err != nil {
				return err
			}
			if taken {
				return problem("journal_line_id", "Transaksi ini sudah dicocokkan dengan baris lain.")
			}
			line.JournalLineID = &journalLineID
		}
		if err := model.Save(ctx, &line); err != nil {
			return err
		}

		return Audit(ctx, Change{Action: "matched", Entity: "bank_statement_line", ID: line.ID, New: map[string]any{"journal_line_id": line.JournalLineID}})
	})
}

// MatchObvious matches lines with exactly one ledger line of the same amount within three days.
func MatchObvious(ctx context.Context, bank models.BankAccount) (int64, error) {
	result, err := db.Exec(ctx, `
		WITH pairs AS (
			SELECT statement.id AS statement_id, posted.id AS posted_id,
				COUNT(*) OVER (PARTITION BY statement.id) AS choices, COUNT(*) OVER (PARTITION BY posted.id) AS rivals
			FROM bank_statement_lines AS statement
			JOIN journal_lines AS posted ON posted.account_id = ? AND posted.debit - posted.credit = statement.amount
			JOIN journal_entries ON journal_entries.id = posted.journal_entry_id
				AND journal_entries.entry_date BETWEEN statement.entry_date - 3 AND statement.entry_date + 3
			WHERE statement.bank_account_id = ? AND statement.journal_line_id IS NULL
				AND NOT EXISTS (SELECT 1 FROM bank_statement_lines WHERE journal_line_id = posted.id)
		)
		UPDATE bank_statement_lines SET journal_line_id = pairs.posted_id, updated_at = NOW()
		FROM pairs WHERE pairs.statement_id = bank_statement_lines.id AND choices = 1 AND rivals = 1
	`, bank.AccountID, bank.ID)
	if err != nil {
		return 0, err
	}

	return result.RowsAffected()
}

// DraftFromStatement drafts a journal for something only the bank knew about, such as a fee or interest.
func DraftFromStatement(ctx context.Context, bank models.BankAccount, lineID, accountID int64) (*models.Document, error) {
	line, err := model.Query[models.BankStatementLine]().WhereEq("id", lineID).WhereEq("bank_account_id", bank.ID).WhereNull("journal_line_id").First(ctx)
	if err != nil {
		return nil, err
	}
	bankSide, otherSide := LineForm{AccountID: &bank.AccountID}, LineForm{AccountID: &accountID}
	if line.Amount.Sign() > 0 {
		bankSide.Debit, otherSide.Credit = line.Amount, line.Amount
	} else {
		bankSide.Credit, otherSide.Debit = line.Amount.Neg(), line.Amount.Neg()
	}

	return SaveDocument(ctx, KindNamed("journal"), 0, DocumentForm{
		Key: fmt.Sprintf("statement:%d:%d", line.ID, access.From(ctx).User.ID), DocDate: line.EntryDate, Notes: line.Description, Lines: []LineForm{bankSide, otherSide},
	})
}
