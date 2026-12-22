package stubs

import (
	"context"

	"expim/internal/integrations"
)

type Bank struct{}
type Fintablo struct{}
type PlanFact struct{}

func (Bank) Statement(ctx context.Context) ([]integrations.BankEntry, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	// Deliberate gap: WB paid 59,000 of the expected 120,000 kopecks.
	return []integrations.BankEntry{
		{ID: "bank-1", Day: "2026-12-08", PayoutID: "oz-pay-1", Amount: 441000},
		{ID: "bank-2", Day: "2026-12-08", PayoutID: "wb-pay-1", Amount: 59000},
	}, nil
}

func (Fintablo) Draft(r integrations.ReportSummary) []integrations.FinanceLine {
	return []integrations.FinanceLine{
		{Period: r.Period, Category: "Выручка", Amount: r.Revenue},
		{Period: r.Period, Category: "Себестоимость", Amount: -r.Cost},
		{Period: r.Period, Category: "Расходы площадок", Amount: -r.Expenses},
	}
}

func (PlanFact) Draft(r integrations.ReportSummary) []integrations.FinanceLine {
	return []integrations.FinanceLine{
		{Period: r.Period, Category: "Продажи", Amount: r.Revenue},
		{Period: r.Period, Category: "Прямые затраты", Amount: -(r.Cost + r.Expenses)},
	}
}
