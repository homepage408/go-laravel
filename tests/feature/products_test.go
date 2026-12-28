package feature_test

import (
	"maps"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func productForm(t *testing.T, client *laraveltest.Client, changes url.Values) url.Values {
	t.Helper()

	uom, err := model.Query[models.UOM]().WhereEq("code", "PCS").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	form := url.Values{
		"sku":           {"sku-1"},
		"name":          {"Kopi"},
		"uom_id":        {strconv.FormatInt(uom.ID, 10)},
		"standard_cost": {"10000.10"},
		"selling_price": {"15000"},
	}
	maps.Copy(form, changes)

	return form
}

func TestUsersCanCreateAndListProducts(t *testing.T) {
	client := tests.New(t).Seed("erp")
	user := client.Create(factories.User)
	client = client.ActingAs(&user)

	client.Post("/products", productForm(t, client, nil)).AssertRedirect("/products")

	product, err := model.Query[models.Product]().WhereEq("sku", "SKU-1").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !product.StandardCost.Equal(numeric.MustParse("10000.10")) {
		t.Errorf("standard cost = %s, want 10000.10", product.StandardCost)
	}

	client.Get("/products").AssertOK().AssertInertia("Master/Products").AssertSee("SKU-1")
}

func TestInvalidProductsAreRejected(t *testing.T) {
	client := tests.New(t).Seed("erp")
	user := client.Create(factories.User)
	client = client.ActingAs(&user)

	other := client.Create(factories.Company)
	foreignUOM := client.Create(factories.UOM, func(uom *models.UOM) { uom.CompanyID = other.ID })

	for field, value := range map[string]string{
		"standard_cost": "-1",
		"selling_price": "10.555",
		"uom_id":        strconv.FormatInt(foreignUOM.ID, 10),
	} {
		client.From("/products").
			Post("/products", productForm(t, client, url.Values{field: {value}})).
			AssertInvalid(field)
	}

	client.AssertDatabaseEmpty("products")
}

func TestDuplicateMasterCodesAreRejected(t *testing.T) {
	client := tests.New(t).Seed("erp")
	user := client.Create(factories.User)
	client = client.ActingAs(&user)

	client.Post("/products", productForm(t, client, nil)).AssertValid()
	client.From("/products").Post("/products", productForm(t, client, nil)).AssertInvalid("sku")

	for _, path := range []string{"/warehouses", "/customers", "/vendors"} {
		form := url.Values{"code": {"a-1"}, "name": {"Contoh"}}
		client.Post(path, form).AssertValid()
		client.From(path).Post(path, form).AssertInvalid("code")
	}
}

func TestCustomersCannotHaveANegativeCreditLimit(t *testing.T) {
	client := tests.New(t).Seed("erp")
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/customers").Post("/customers", url.Values{
		"code":         {"c-1"},
		"name":         {"Toko Contoh"},
		"credit_limit": {"-1"},
	}).AssertInvalid("credit_limit")
}

func TestProductsAndWarehousesWithStockCannotBeDeleted(t *testing.T) {
	stock := newStockFixture(t)
	stock.move("a", "in", "1", "100").AssertValid()

	for path, id := range map[string]int64{"/products": stock.product.ID, "/warehouses": stock.warehouse.ID} {
		stock.client.From(path).Delete(path + "/" + strconv.FormatInt(id, 10)).AssertInvalid("delete")
	}

	stock.client.AssertDatabaseHas("products", db.Values{"id": stock.product.ID})
}
