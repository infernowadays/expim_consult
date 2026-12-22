// Package stubs contains deterministic local examples. Supplier rows are
// illustrative and do not claim to reproduce any public API.
package stubs

import (
	"context"

	"expim/internal/integrations"
)

type Ozon struct{}
type Wildberries struct{}

func (Ozon) Report(ctx context.Context) (integrations.MarketReport, error) {
	if err := ctx.Err(); err != nil {
		return integrations.MarketReport{}, err
	}
	// The sample uses a unit price in whole rubles.
	rows := []struct {
		line, day, offer                       string
		qty, rubles, commission, delivery, ads int64
	}{
		{"oz-101/1", "2026-12-05", "OZ-A", 2, 1500, 300, 100, 150},
		{"oz-102/1", "2026-12-07", "OZ-B", 2, 1200, 240, 120, 80},
	}
	report := integrations.MarketReport{
		SKUs:    []string{"OZ-A", "OZ-B"},
		Payouts: []integrations.Payout{{ID: "oz-pay-1", Day: "2026-12-08", Amount: 441000}},
		Returns: []integrations.Return{{ID: "oz-ret-1", Day: "2026-12-09", SaleID: "oz-101/1", Qty: 1, Refund: 150000}},
	}
	for _, row := range rows {
		report.Sales = append(report.Sales, integrations.Sale{
			ID: row.line, Day: row.day, Market: "Ozon", SKU: row.offer, Qty: row.qty, Price: row.rubles * 100,
			Commission: row.commission * 100, Logistics: row.delivery * 100, Ads: row.ads * 100,
		})
	}
	return report, nil
}

func (Wildberries) Report(ctx context.Context) (integrations.MarketReport, error) {
	if err := ctx.Err(); err != nil {
		return integrations.MarketReport{}, err
	}
	// This fixture identifies the line within a report and uses kopecks.
	row := struct {
		report, line, code                string
		price, commission, logistics, ads int64
	}{"wb-2026-49", "14", "WB-A", 150000, 15000, 5000, 10000}
	sale := integrations.Sale{
		ID: row.report + "/" + row.line, Market: "WB", SKU: row.code, Day: "2026-12-06", Qty: 1,
		Price: row.price, Commission: row.commission, Logistics: row.logistics, Ads: row.ads,
	}
	return integrations.MarketReport{
		SKUs:    []string{"WB-A", "WB-B"},
		Sales:   []integrations.Sale{sale},
		Payouts: []integrations.Payout{{ID: "wb-pay-1", Day: "2026-12-08", Amount: 120000}},
		Returns: []integrations.Return{{ID: "wb-ret-1", Day: "2026-12-09", SaleID: sale.ID, Qty: 1, Refund: sale.Price}},
	}, nil
}
