package bank

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/access"
	"app/actions"
	"app/handlers/documents"
	"app/models"
	"app/table"
)

const listed = 300

type query struct {
	Account int64 `json:"account"`
}

func Index(r *web.Request) *web.Response {
	company := access.From(r).Company.ID
	filter, err := r.Query[query]()
	if err != nil {
		return web.Fail(err)
	}
	accounts, err := model.Query[models.BankAccount]().WhereEq("company_id", company).WhereEq("is_active", true).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if len(accounts) == 0 {
		return web.Redirect("/master/bank-accounts").With("status", "Tambahkan rekening dulu.")
	}
	bank := accounts[0]
	for _, account := range accounts {
		if account.ID == filter.Account {
			bank = account
		}
	}

	statement, err := table.Query(r, `
		SELECT id, entry_date, description, amount FROM bank_statement_lines
		WHERE bank_account_id = ? AND journal_line_id IS NULL ORDER BY entry_date, id LIMIT ?
	`, bank.ID, listed)
	if err != nil {
		return web.Fail(err)
	}
	ledger, err := table.Query(r, `
		SELECT lines.id, entries.entry_date, COALESCE(documents.number, entries.number) AS number, entries.description, lines.debit - lines.credit AS amount
		FROM journal_lines AS lines JOIN journal_entries AS entries ON entries.id = lines.journal_entry_id
		LEFT JOIN documents ON documents.id = entries.document_id
		WHERE lines.account_id = ? AND NOT EXISTS (SELECT 1 FROM bank_statement_lines WHERE journal_line_id = lines.id)
		ORDER BY entries.entry_date, lines.id LIMIT ?
	`, bank.AccountID, listed)
	if err != nil {
		return web.Fail(err)
	}
	matched, err := table.Query(r, `
		SELECT statement.id, statement.entry_date, statement.description, statement.amount, COALESCE(documents.number, entries.number) AS number
		FROM bank_statement_lines AS statement JOIN journal_lines AS lines ON lines.id = statement.journal_line_id
		JOIN journal_entries AS entries ON entries.id = lines.journal_entry_id LEFT JOIN documents ON documents.id = entries.document_id
		WHERE statement.bank_account_id = ? ORDER BY statement.updated_at DESC, statement.id DESC LIMIT 20
	`, bank.ID)
	if err != nil {
		return web.Fail(err)
	}
	summary, err := table.Query(r, `
		SELECT (SELECT COALESCE(SUM(debit - credit), 0) FROM journal_lines WHERE account_id = ?) AS ledger,
			(SELECT COALESCE(SUM(amount), 0) FROM bank_statement_lines WHERE bank_account_id = ?) AS statement
	`, bank.AccountID, bank.ID)
	if err != nil {
		return web.Fail(err)
	}
	others, err := table.Query(r, `
		SELECT id AS value, code || ' - ' || name AS label FROM chart_of_accounts
		WHERE company_id = ? AND is_active AND NOT is_group AND NOT is_control AND id <> ? ORDER BY code
	`, company, bank.AccountID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Bank", inertia.Props{
		"accounts": accounts, "bank": bank, "statement": statement, "ledger": ledger, "matched": matched, "summary": summary[0], "others": others,
	})
}

func find(r *web.Request) (models.BankAccount, error) {
	id, err := r.PathInt("bank")
	if err != nil {
		return models.BankAccount{}, err
	}

	return model.Query[models.BankAccount]().WhereEq("id", id).WhereEq("company_id", access.From(r).Company.ID).First(r)
}

func url(bank models.BankAccount) string { return fmt.Sprintf("/bank?account=%d", bank.ID) }

type StatementForm struct {
	File *web.Upload `json:"file"`
}

func (f *StatementForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.File, rule.Required, rule.Extensions("csv", "xlsx"), rule.Max(5<<10)))
}

func StoreStatement(r *web.Request) *web.Response {
	bank, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[StatementForm]()
	if err != nil {
		return web.Fail(err)
	}
	sheet, err := ReadUpload(form.File)
	if err != nil {
		return web.Invalid("file", err.Error())
	}
	added, err := actions.ImportStatement(r, bank, sheet)
	if err != nil {
		return documents.Failed(err)
	}
	matched, err := actions.MatchObvious(r, bank)
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(url(bank)).With("status", fmt.Sprintf("%d baris baru dibaca, %d langsung cocok.", added, matched))
}

// ReadUpload reads an uploaded spreadsheet.
func ReadUpload(upload *web.Upload) (table.Sheet, error) {
	file, err := upload.Open()
	if err != nil {
		return table.Sheet{}, err
	}
	defer file.Close()

	return table.Read(upload.Extension(), file)
}

type MatchForm struct {
	JournalLineID int64 `json:"journal_line_id"`
}

func UpdateLine(r *web.Request) *web.Response {
	bank, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	line, err := r.PathInt("line")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Bind[MatchForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.MatchStatement(r, bank, line, form.JournalLineID); err != nil {
		return documents.Failed(err)
	}

	return web.Redirect(url(bank)).With("status", map[bool]string{true: "Pencocokan dilepas.", false: "Baris dicocokkan."}[form.JournalLineID == 0])
}

type JournalForm struct {
	AccountID int64 `json:"account_id"`
}

func (f *JournalForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.AccountID, rule.Required))
}

// StoreJournal drafts a journal from a line and opens it, so the accountant can check and submit it.
func StoreJournal(r *web.Request) *web.Response {
	bank, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	line, err := r.PathInt("line")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[JournalForm]()
	if err != nil {
		return web.Fail(err)
	}
	doc, err := actions.DraftFromStatement(r, bank, line, form.AccountID)
	if err != nil {
		return documents.Failed(err)
	}

	return web.Redirect(fmt.Sprintf("/documents/journal/%d", doc.ID)).
		With("status", "Draf jurnal dibuat. Setelah disetujui, cocokkan di halaman rekonsiliasi bank.")
}
