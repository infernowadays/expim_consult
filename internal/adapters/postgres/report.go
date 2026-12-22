package postgres

import (
	"context"
	_ "embed"

	"expim/internal/inventory"
	"github.com/jackc/pgx/v5"
)

//go:embed report.sql
var reportSQL string

func readEntries(ctx context.Context, tx pgx.Tx, through string) ([]inventory.Entry, error) {
	rows, err := tx.Query(ctx, reportSQL, through)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (inventory.Entry, error) {
		var e inventory.Entry
		err := row.Scan(&e.ID, &e.Day, &e.ProductID, &e.Name, &e.Kind, &e.Market, &e.Qty, &e.Price, &e.Commission, &e.Logistics, &e.Ads)
		return e, err
	})
}

// Each appended operation and each catalog change increases this snapshot revision.
const revisionSQL = "SELECT (SELECT count(*) FROM operations) + (SELECT coalesce(sum(version),0)::bigint FROM products)"

func (s Store) Revision(ctx context.Context) (int64, error) {
	var rev int64
	err := s.DB.QueryRow(ctx, revisionSQL).Scan(&rev)
	return rev, err
}

func (s Store) ReadSnapshot(ctx context.Context, through string) (inventory.Snapshot, error) {
	var snapshot inventory.Snapshot
	opts := pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}
	err := pgx.BeginTxFunc(ctx, s.DB, opts, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, revisionSQL).Scan(&snapshot.Revision); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			SELECT p.id, p.name, p.sku, p.version,
			       coalesce(array_agg(DISTINCT pc.sku ORDER BY pc.sku)
			           FILTER (WHERE pc.sku IS NOT NULL), '{}') AS codes
			FROM products p LEFT JOIN product_codes pc ON pc.product_id = p.id
			GROUP BY p.id ORDER BY p.id`)
		if err != nil {
			return err
		}
		snapshot.Products, err = pgx.CollectRows(rows, pgx.RowToStructByName[inventory.Product])
		if err != nil {
			return err
		}
		rows, err = tx.Query(ctx, "SELECT code,name FROM markets ORDER BY code")
		if err != nil {
			return err
		}
		snapshot.Markets, err = pgx.CollectRows(rows, pgx.RowToStructByPos[inventory.Market])
		if err != nil {
			return err
		}
		snapshot.Entries, err = readEntries(ctx, tx, through)
		return err
	})
	return snapshot, err
}
