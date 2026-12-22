package integrations

import (
	"context"

	"expim/internal/inventory"
)

// Resolve and RecordOperation share the transaction opened by the caller.
type Journal interface {
	inventory.Journal
	Resolve(ctx context.Context, source, sku string) (int64, error)
}

func ImportReceipts(ctx context.Context, j Journal, source string, receipts []Receipt) error {
	for _, r := range receipts {
		op := inventory.Operation{Kind: inventory.Receipt, Day: r.Day, Qty: r.Qty, Price: r.Price}
		if err := record(ctx, j, source, r.ID, r.SKU, op); err != nil {
			return err
		}
	}
	return nil
}

func ImportSales(ctx context.Context, j Journal, source string, sales []Sale) error {
	for _, s := range sales {
		op := inventory.Operation{
			Kind: inventory.Sale, Day: s.Day, Market: s.Market, Qty: s.Qty, Price: s.Price,
			Commission: s.Commission, Logistics: s.Logistics, Ads: s.Ads,
		}
		if err := record(ctx, j, source, s.ID, s.SKU, op); err != nil {
			return err
		}
	}
	return nil
}

func record(ctx context.Context, j Journal, source, key, sku string, op inventory.Operation) error {
	id, err := j.Resolve(ctx, source, sku)
	if err != nil {
		return err
	}
	op.ProductID = id
	_, err = inventory.RecordOperation(ctx, j, inventory.RecordRequest{Source: source, Key: key, Operation: op})
	return err
}
