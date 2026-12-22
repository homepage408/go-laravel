package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Company = factory.New(func(fake *factory.Faker) models.Company {
	return models.Company{
		Code:     fake.Unique().Alphanumeric(8),
		Name:     fake.Name(),
		Currency: "IDR",
		IsActive: true,
	}
})

var UOM = factory.New(func(fake *factory.Faker) models.UOM {
	return models.UOM{Code: fake.Unique().Alphanumeric(8), Name: "Pieces", IsActive: true}
})

var Product = factory.New(func(fake *factory.Faker) models.Product {
	return models.Product{SKU: fake.Unique().Alphanumeric(8), Name: "Product", IsActive: true}
})

var Warehouse = factory.New(func(fake *factory.Faker) models.Warehouse {
	return models.Warehouse{Code: fake.Unique().Alphanumeric(8), Name: "Warehouse", IsActive: true}
})
