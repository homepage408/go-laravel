package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
)

// demo is the app with the demo company, which has a user per role and two months of trade.
type demo struct {
	*laraveltest.Client
	t       *testing.T
	company int64
}

func newDemo(t *testing.T) *demo {
	t.Helper()
	client := tests.New(t)
	client.Command("erp:demo").AssertSuccessful()
	d := &demo{Client: client, t: t}
	d.company = d.id(`SELECT id FROM companies WHERE code = 'DEMO'`)

	return d
}

// as signs in as the demo user with the role.
func (d *demo) as(role string) *demo {
	d.t.Helper()
	user, err := model.Query[models.User]().WhereEq("email", role+"@demo.test").First(d.Context())
	if err != nil {
		d.t.Fatal(err)
	}
	d.Client = d.ActingAs(&user)

	return d
}

func (d *demo) id(query string, args ...any) int64 {
	d.t.Helper()
	id, err := db.SelectOne[int64](d.Context(), query, args...)
	if err != nil {
		d.t.Fatalf("%s: %v", query, err)
	}

	return id
}

func (d *demo) exec(query string, args ...any) {
	d.t.Helper()
	if _, err := db.Exec(d.Context(), query, args...); err != nil {
		d.t.Fatal(err)
	}
}

// document finds the first document of a kind.
func (d *demo) document(kind string) int64 {
	d.t.Helper()

	return d.id(`SELECT id FROM documents WHERE company_id = ? AND kind = ? ORDER BY id LIMIT 1`, d.company, kind)
}

func (d *demo) path(kind string) string {
	d.t.Helper()

	return fmt.Sprintf("/documents/%s/%d", kind, d.document(kind))
}

// accepted checks that a form was saved, which ends in a redirect.
func (d *demo) accepted(res *webtest.Response) {
	d.t.Helper()
	if len(res.Redirects) == 0 && (res.Status < 300 || res.Status >= 400) || res.Status >= 400 {
		d.t.Fatalf("the form was refused with status %d: %.400s", res.Status, res.Body)
	}
}
