package postgres

import (
	"context"
	_ "embed"
	"errors"
	"fmt"

	"expim/internal/inventory"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

//go:embed shortage.sql
var shortageSQL string

// Journal binds inventory writes and SKU resolution to the same transaction.
type Journal struct{ Tx pgx.Tx }

func (s Store) Record(ctx context.Context, c inventory.RecordRequest) (inventory.RecordResult, error) {
	var result inventory.RecordResult
	err := pgx.BeginTxFunc(ctx, s.DB, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, func(tx pgx.Tx) error {
		var err error
		result, err = inventory.RecordOperation(ctx, Journal{tx}, c)
		return err
	})
	if err != nil {
		return inventory.RecordResult{}, err
	}
	return result, nil
}

func (j Journal) Append(ctx context.Context, c inventory.RecordRequest) (inventory.RecordResult, error) {
	// At READ COMMITTED, a later statement sees the previous writer's commit.
	var id int64
	if err := j.Tx.QueryRow(ctx, "SELECT id FROM products WHERE id=$1 FOR UPDATE", c.ProductID).Scan(&id); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return inventory.RecordResult{}, fmt.Errorf("%w: неизвестный товар", inventory.ErrInvalid)
		}
		return inventory.RecordResult{}, err
	}
	err := j.Tx.QueryRow(ctx, `
		INSERT INTO operations
		    (source, command_key, day, product_id, kind, market, qty, price, commission, logistics, ads)
		VALUES ($1, $2, $3::date, $4, $5, NULLIF($6, ''), $7, $8, $9, $10, $11)
		ON CONFLICT (source, command_key) DO NOTHING
		RETURNING id`,
		c.Source, c.Key, c.Day, c.ProductID, c.Kind, c.Market, c.Qty,
		c.Price, c.Commission, c.Logistics, c.Ads,
	).Scan(&id)
	if err == nil {
		return inventory.RecordResult{ID: id, Created: true}, nil
	}
	var pgerr *pgconn.PgError
	if errors.As(err, &pgerr) && pgerr.Code == "23503" {
		return inventory.RecordResult{}, fmt.Errorf("%w: неизвестная площадка", inventory.ErrInvalid)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return inventory.RecordResult{}, err
	}
	return j.replay(ctx, c)
}

func (j Journal) replay(ctx context.Context, c inventory.RecordRequest) (inventory.RecordResult, error) {
	var id int64
	var old inventory.Operation
	err := j.Tx.QueryRow(ctx, `
		SELECT id, to_char(day, 'YYYY-MM-DD'), product_id, kind, COALESCE(market, ''),
		       qty, price, commission, logistics, ads
		FROM operations
		WHERE source = $1 AND command_key = $2`, c.Source, c.Key,
	).Scan(&id, &old.Day, &old.ProductID, &old.Kind, &old.Market, &old.Qty,
		&old.Price, &old.Commission, &old.Logistics, &old.Ads)
	if err != nil {
		return inventory.RecordResult{}, err
	}
	if old != c.Operation {
		return inventory.RecordResult{}, inventory.ErrConflict
	}
	return inventory.RecordResult{ID: id}, nil
}

func (j Journal) FirstShortage(ctx context.Context, id int64) (*inventory.Shortage, error) {
	var shortage inventory.Shortage
	err := j.Tx.QueryRow(ctx, shortageSQL, id).Scan(&shortage.Product, &shortage.Day, &shortage.Missing)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &shortage, nil
}

func (j Journal) Resolve(ctx context.Context, source, sku string) (int64, error) {
	var id int64
	err := j.Tx.QueryRow(ctx, "SELECT product_id FROM product_codes WHERE source=$1 AND sku=$2", source, sku).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, fmt.Errorf("%w: нет привязки %s/%s", inventory.ErrInvalid, source, sku)
	}
	return id, err
}
