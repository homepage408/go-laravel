package feature_test

import (
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
)

func TestDashboardSummarizesOnlyTheActiveCompanysStock(t *testing.T) {
	stock := newStockFixture(t)
	empty, _ := createStockRecords(stock.client, stock.product.CompanyID)

	stock.move("a", "in", "10", "100.25").AssertValid()
	stock.move("b", "out", "4", "").AssertValid()

	other := stock.client.Create(factories.Company)
	foreignProduct, foreignWarehouse := createStockRecords(stock.client, other.ID)
	if err := model.Create(stock.client.Context(), &models.StockBalance{
		CompanyID:   other.ID,
		ProductID:   foreignProduct.ID,
		WarehouseID: foreignWarehouse.ID,
		QtyOnHand:   numeric.MustParse("1"),
		TotalValue:  numeric.MustParse("999"),
		CreatedAt:   date.Now(stock.client.Context()),
	}); err != nil {
		t.Fatal(err)
	}

	page := stock.client.Get("/dashboard").AssertOK().AssertInertia("Dashboard")

	if value := page.Prop[numeric.Decimal]("stockValue"); !value.Equal(numeric.MustParse("601.50")) {
		t.Errorf("stock value = %s, want 601.50", value)
	}
	if products := page.Prop[[]models.Product]("outOfStock"); len(products) != 1 || products[0].ID != empty.ID {
		t.Errorf("out of stock = %+v, want only product %d", products, empty.ID)
	}
	if entries := page.Prop[[]models.StockLedgerEntry]("entries"); len(entries) != 2 {
		t.Errorf("got %d entries, want 2", len(entries))
	}
}
