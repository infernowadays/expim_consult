package stubs

import (
	"context"

	"expim/internal/integrations"
)

// Catalog renders detached examples. Only local adapters are registered here.
func Catalog() []integrations.Example {
	summary := integrations.ReportSummary{
		Period: "01–07.12.2026", Revenue: 690000, Cost: 400000, Expenses: 129000, Profit: 161000,
		Verified: true, SaleIDs: []string{"oz-101/1", "wb-2026-49/14", "oz-102/1"},
	}
	return []integrations.Example{
		preview("ozon", "Ozon", "marketplace", Ozon{}.Report),
		preview("wb", "Wildberries", "marketplace", Wildberries{}.Report),
		preview("1c", "1С", "procurement", OneC{}.Receipts),
		preview("moysklad", "МойСклад", "procurement", MoySklad{}.Receipts),
		preview("custom-erp", "Собственная ERP", "procurement", CustomERP{}.Receipts),
		preview("bank", "Банковская выписка", "bank", Bank{}.Statement),
		draft("fintablo", "Финтабло", Fintablo{}, summary),
		draft("planfact", "ПланФакт", PlanFact{}, summary),
		preview("yandex-metrika", "Яндекс Метрика", "traffic", YandexMetrika{}.Visits),
		preview("yandex-direct", "Яндекс Директ", "ads", YandexDirect{}.Spend),
		preview("ai", "ИИ-помощник", "assistant", func(ctx context.Context) (integrations.Explanation, error) {
			return Assistant{}.Explain(ctx, summary)
		}),
		preview("idp", "Корпоративный IdP", "identity", IdentityProvider{}.Profile),
	}
}

func preview[T any](id, name, kind string, read func(context.Context) (T, error)) integrations.Example {
	example := integrations.Example{ID: id, Name: name, Kind: kind, Mode: "stub"}
	sample, err := read(context.Background())
	if err != nil {
		example.Error = err.Error()
	} else {
		example.Sample = sample
	}
	return example
}

func draft(id, name string, exporter integrations.FinancialExport, r integrations.ReportSummary) integrations.Example {
	return integrations.Example{ID: id, Name: name, Kind: "finance", Mode: "stub", Sample: exporter.Draft(r)}
}
