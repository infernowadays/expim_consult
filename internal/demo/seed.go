// Package demo initializes an empty local installation using only in-memory stubs.
package demo

import (
	"context"
	_ "embed"

	"expim/internal/adapters/postgres"
	"expim/internal/adapters/stubs"
	"expim/internal/integrations"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed catalog.sql
var catalog string

func Seed(ctx context.Context, db *pgxpool.Pool) error {
	return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		// Serialize first starts. Existing installations may have different source keys.
		if _, err := tx.Exec(ctx, "LOCK TABLE products IN SHARE ROW EXCLUSIVE MODE"); err != nil {
			return err
		}
		var initialized bool
		if err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT FROM products)").Scan(&initialized); err != nil || initialized {
			return err
		}
		if _, err := tx.Exec(ctx, catalog); err != nil {
			return err
		}
		journal := postgres.Journal{Tx: tx}
		receipts, err := (stubs.OneC{}).Receipts(ctx)
		if err != nil {
			return err
		}
		if err := integrations.ImportReceipts(ctx, journal, "1c", receipts); err != nil {
			return err
		}
		for _, source := range []struct {
			id      string
			adapter integrations.Marketplace
		}{{"ozon", stubs.Ozon{}}, {"wb", stubs.Wildberries{}}} {
			report, err := source.adapter.Report(ctx)
			if err != nil {
				return err
			}
			if err := integrations.ImportSales(ctx, journal, source.id, report.Sales); err != nil {
				return err
			}
		}
		return nil
	})
}
