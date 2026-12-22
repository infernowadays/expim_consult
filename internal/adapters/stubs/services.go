package stubs

import (
	"context"
	"fmt"

	"expim/internal/integrations"
)

type YandexMetrika struct{}
type YandexDirect struct{}
type Assistant struct{}
type IdentityProvider struct{}

func (YandexMetrika) Visits(ctx context.Context) ([]integrations.Traffic, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return []integrations.Traffic{{Campaign: "site-12", Visits: 180, Conversions: 4}}, nil
}

func (YandexDirect) Spend(ctx context.Context) ([]integrations.AdSpend, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return []integrations.AdSpend{{Campaign: "site-12", Amount: 9000}}, nil
}

func (Assistant) Explain(ctx context.Context, r integrations.ReportSummary) (integrations.Explanation, error) {
	if err := ctx.Err(); err != nil {
		return integrations.Explanation{}, err
	}
	if !r.Verified {
		return integrations.Explanation{Text: "Период ещё не сверён. Дождитесь сверки перед разбором прибыли."}, nil
	}
	return integrations.Explanation{
		Text:    fmt.Sprintf("Прибыль за %s составляет %d коп. В расчёте учтены себестоимость и расходы площадок.", r.Period, r.Profit),
		SaleIDs: r.SaleIDs,
	}, nil
}

func (IdentityProvider) Profile(ctx context.Context) (integrations.Identity, error) {
	if err := ctx.Err(); err != nil {
		return integrations.Identity{}, err
	}
	return integrations.Identity{Issuer: "https://idp.example.invalid", Subject: "demo-42", Name: "Демо-сотрудник"}, nil
}
