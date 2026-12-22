package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUsersCanCreateAndListProducts(t *testing.T) {
	client := tests.New(t).Seed("erp")
	user := client.Create(factories.User)
	client = client.ActingAs(&user)

	uom, err := model.Query[models.UOM]().WhereEq("code", "PCS").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.Post("/products", url.Values{
		"sku":           {"sku-1"},
		"name":          {"Coffee"},
		"uom_id":        {strconv.FormatInt(uom.ID, 10)},
		"standard_cost": {"10000"},
		"selling_price": {"15000"},
	}).AssertRedirect("/products")

	client.AssertDatabaseHas("products", db.Values{"sku": "SKU-1", "uom_id": uom.ID})
	client.Get("/products").AssertOK().AssertInertia("Master/Products").AssertSee("SKU-1")
}
