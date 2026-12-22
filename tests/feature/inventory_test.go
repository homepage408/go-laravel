package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

type stockFixture struct {
	client    *laraveltest.Client
	product   models.Product
	warehouse models.Warehouse
}

func newStockFixture(t *testing.T) stockFixture {
	t.Helper()

	client := tests.New(t).Seed("erp")
	user := client.Create(factories.User)

	company, err := model.Query[models.Company]().WhereEq("code", "DEFAULT").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	product, warehouse := createStockRecords(client, company.ID)

	return stockFixture{client: client.ActingAs(&user), product: product, warehouse: warehouse}
}

func createStockRecords(client *laraveltest.Client, companyID int64) (models.Product, models.Warehouse) {
	uom := client.Create(factories.UOM, func(uom *models.UOM) { uom.CompanyID = companyID })
	product := client.Create(factories.Product, func(product *models.Product) {
		product.CompanyID = companyID
		product.UOMID = uom.ID
	})
	warehouse := client.Create(factories.Warehouse, func(warehouse *models.Warehouse) { warehouse.CompanyID = companyID })

	return product, warehouse
}

func (f stockFixture) form(key, direction, qty, unitCost string) url.Values {
	return url.Values{
		"idempotency_key": {key},
		"product_id":      {strconv.FormatInt(f.product.ID, 10)},
		"warehouse_id":    {strconv.FormatInt(f.warehouse.ID, 10)},
		"direction":       {direction},
		"qty":             {qty},
		"unit_cost":       {unitCost},
	}
}

func (f stockFixture) move(key, direction, qty, unitCost string) *webtest.Response {
	return f.client.From("/inventory").Post("/inventory", f.form(key, direction, qty, unitCost))
}

func (f stockFixture) assertBalance(t *testing.T, qty, avgCost, totalValue string) {
	t.Helper()

	balance, err := model.Query[models.StockBalance]().WhereEq("product_id", f.product.ID).First(f.client.Context())
	if err != nil {
		t.Fatal(err)
	}

	for _, check := range []struct {
		name string
		got  numeric.Decimal
		want string
	}{
		{"qty_on_hand", balance.QtyOnHand, qty},
		{"avg_cost", balance.AvgCost, avgCost},
		{"total_value", balance.TotalValue, totalValue},
	} {
		if !check.got.Equal(numeric.MustParse(check.want)) {
			t.Errorf("%s = %s, want %s", check.name, check.got, check.want)
		}
	}
}

func TestIncomingStockUpdatesTheMovingAverage(t *testing.T) {
	stock := newStockFixture(t)

	stock.move("a", "in", "10", "100").AssertValid().AssertRedirect("/inventory")
	stock.move("b", "in", "10", "200").AssertValid()
	stock.assertBalance(t, "20", "150", "3000")

	stock.move("c", "out", "5", "").AssertValid()
	stock.assertBalance(t, "15", "150", "2250")

	stock.client.AssertDatabaseCount("stock_ledger_entries", 3)
	stock.client.Get("/inventory").AssertOK().AssertInertia("Inventory/Index").AssertSee(stock.product.SKU)
}

func TestEmptyingStockLeavesNoValueBehind(t *testing.T) {
	stock := newStockFixture(t)

	stock.move("a", "in", "2", "10")
	stock.move("b", "in", "1", "0")
	stock.assertBalance(t, "3", "6.666667", "20")

	for _, key := range []string{"c", "d", "e"} {
		stock.move(key, "out", "1", "").AssertValid()
	}
	stock.assertBalance(t, "0", "6.666667", "0")
}

func TestStockCannotGoNegative(t *testing.T) {
	stock := newStockFixture(t)
	stock.move("a", "in", "20", "100")

	stock.move("b", "out", "50", "").AssertInvalid("qty")

	stock.assertBalance(t, "20", "100", "2000")
	stock.client.AssertDatabaseCount("stock_ledger_entries", 1)
}

func TestSubmittingAMovementTwiceRecordsItOnce(t *testing.T) {
	stock := newStockFixture(t)

	stock.move("same", "in", "10", "100").AssertValid()
	stock.move("same", "in", "10", "100").AssertValid()

	stock.assertBalance(t, "10", "100", "1000")
	stock.client.AssertDatabaseCount("stock_ledger_entries", 1)
}

func TestInvalidMovementsAreRejected(t *testing.T) {
	stock := newStockFixture(t)

	stock.move("a", "sideways", "5", "100").AssertInvalid("direction")
	stock.move("a", "in", "-5", "100").AssertInvalid("qty")
	stock.move("a", "in", "0", "100").AssertInvalid("qty")
	stock.move("a", "in", "5", "").AssertInvalid("unit_cost")
	stock.move("a", "in", "5", "-1").AssertInvalid("unit_cost")

	stock.client.AssertDatabaseEmpty("stock_ledger_entries")
}

func TestMovementsCannotUseAnotherCompanysRecords(t *testing.T) {
	stock := newStockFixture(t)
	other := stock.client.Create(factories.Company)
	product, warehouse := createStockRecords(stock.client, other.ID)

	foreignProduct := stock
	foreignProduct.product = product
	foreignProduct.move("a", "in", "5", "100").AssertInvalid("product_id")

	foreignWarehouse := stock
	foreignWarehouse.warehouse = warehouse
	foreignWarehouse.move("a", "in", "5", "100").AssertInvalid("warehouse_id")

	stock.client.AssertDatabaseEmpty("stock_ledger_entries")
}
