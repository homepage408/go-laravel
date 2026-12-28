package migrations

import (
	"context"
	_ "embed"

	"go.laravel.com/db"
)

// The checks, composite foreign keys, and triggers here have no schema builder equivalent.
//
//go:embed 2026_12_29_000001_create_document_tables.sql
var documentTables string

func createDocumentTables(ctx context.Context) error {
	_, err := db.Unprepared(ctx, documentTables)

	return err
}
