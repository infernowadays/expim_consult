package postgres

import (
	"context"
	"errors"

	"expim/internal/inventory"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func (s Store) SaveProduct(ctx context.Context, c inventory.ProductChange) (inventory.Product, error) {
	if err := c.Validate(); err != nil {
		return inventory.Product{}, err
	}
	var row pgx.Row
	if c.ID == 0 {
		row = s.DB.QueryRow(ctx, `INSERT INTO products(name,sku) VALUES($1,$2)
            RETURNING id,name,sku,version`, c.Name, c.SKU)
	} else {
		row = s.DB.QueryRow(ctx, `UPDATE products SET name=$1,sku=$2,version=version+1
            WHERE id=$3 AND version=$4 RETURNING id,name,sku,version`, c.Name, c.SKU, c.ID, c.Version)
	}
	var p inventory.Product
	err := row.Scan(&p.ID, &p.Name, &p.SKU, &p.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return p, inventory.ErrStaleProduct
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		if pgErr.ConstraintName == "products_sku_unique" {
			return p, inventory.ErrDuplicateSKU
		}
		return p, inventory.ErrDuplicateName
	}
	return p, err
}
