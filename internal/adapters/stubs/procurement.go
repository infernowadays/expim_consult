package stubs

import (
	"context"

	"expim/internal/integrations"
)

type OneC struct{}
type MoySklad struct{}
type CustomERP struct{}

func (OneC) Receipts(ctx context.Context) ([]integrations.Receipt, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	rows := []struct {
		doc, line, day, article string
		units, rubles           int64
		posted                  bool
	}{
		{"001", "1", "2026-12-01", "ERP-A", 1, 800, true},
		{"002", "1", "2026-12-03", "ERP-A", 3, 1000, true},
		{"003", "1", "2026-12-04", "ERP-B", 5, 600, true},
		{"004", "1", "2026-12-04", "ERP-B", 2, 620, false},
	}
	var receipts []integrations.Receipt
	for _, r := range rows {
		if !r.posted {
			continue
		}
		receipts = append(receipts, integrations.Receipt{
			ID: r.doc + "/" + r.line, Day: r.day, SKU: r.article, Qty: r.units, Price: r.rubles * 100,
		})
	}
	return receipts, nil
}

func (MoySklad) Receipts(ctx context.Context) ([]integrations.Receipt, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	// Resolve an assortment reference separately from the receipt position.
	articles := map[string]string{"item-1": "ERP-A", "item-2": "ERP-B"}
	positions := []struct {
		id, day, item    string
		units, unitPrice int64
	}{
		{"ms-01", "2026-12-01", "item-1", 1, 80000},
		{"ms-02", "2026-12-03", "item-1", 3, 100000},
		{"ms-03", "2026-12-04", "item-2", 5, 60000},
	}
	var receipts []integrations.Receipt
	for _, p := range positions {
		receipts = append(receipts, integrations.Receipt{
			ID: p.id, Day: p.day, SKU: articles[p.item], Qty: p.units, Price: p.unitPrice,
		})
	}
	return receipts, nil
}

func (CustomERP) Receipts(ctx context.Context) ([]integrations.Receipt, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return []integrations.Receipt{
		{ID: "erp-1", Day: "2026-12-01", SKU: "ERP-A", Qty: 1, Price: 80000},
		{ID: "erp-2", Day: "2026-12-03", SKU: "ERP-A", Qty: 3, Price: 100000},
		{ID: "erp-3", Day: "2026-12-04", SKU: "ERP-B", Qty: 5, Price: 60000},
	}, nil
}
