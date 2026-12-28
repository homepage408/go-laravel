package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_21_000001_create_foundation_tables", Run: createFoundationTables},
	{Name: "2026_12_21_000002_create_master_data_tables", Run: createMasterDataTables},
	{Name: "2026_12_21_000003_create_inventory_tables", Run: createInventoryTables},
	{Name: "2026_12_21_000004_create_procurement_sales_tables", Run: createProcurementSalesTables},
	{Name: "2026_12_21_000005_create_finance_tables", Run: createFinanceTables},
	{Name: "2026_12_23_000001_add_valuation_to_stock_tables", Run: addValuationToStockTables},
	{Name: "2026_12_29_000001_create_document_tables", Run: createDocumentTables},
}
