// Package integrations defines the normalised inputs and previews for EXPIM.
// Prices and amounts are in kopecks, charges cover the whole sale.
package integrations

import "context"

type Marketplace interface {
	Report(context.Context) (MarketReport, error)
}

type MarketReport struct {
	SKUs    []string `json:"skus"`
	Sales   []Sale   `json:"sales"`
	Returns []Return `json:"returns"`
	Payouts []Payout `json:"payouts"`
}

type Sale struct {
	ID         string `json:"id"`
	Day        string `json:"day"`
	SKU        string `json:"sku"`
	Market     string `json:"market"`
	Qty        int64  `json:"qty"`
	Price      int64  `json:"price"`
	Commission int64  `json:"commission"`
	Logistics  int64  `json:"logistics"`
	Ads        int64  `json:"ads"`
}

type Return struct {
	ID     string `json:"id"`
	Day    string `json:"day"`
	SaleID string `json:"sale_id"`
	Qty    int64  `json:"qty"`
	Refund int64  `json:"refund"`
}

type Payout struct {
	ID     string `json:"id"`
	Day    string `json:"day"`
	Amount int64  `json:"amount"`
}

// ID identifies one line of a receipt, not the whole purchase order.
type Receipt struct {
	ID    string `json:"id"`
	Day   string `json:"day"`
	SKU   string `json:"sku"`
	Qty   int64  `json:"qty"`
	Price int64  `json:"price"`
}

type BankEntry struct {
	ID       string `json:"id"`
	Day      string `json:"day"`
	PayoutID string `json:"payout_id"`
	Amount   int64  `json:"amount"`
}

type ReportSummary struct {
	Period   string   `json:"period"`
	Revenue  int64    `json:"revenue"`
	Cost     int64    `json:"cost"`
	Expenses int64    `json:"expenses"`
	Profit   int64    `json:"profit"`
	Verified bool     `json:"verified"`
	SaleIDs  []string `json:"sale_ids"`
}

// FinancialExport prepares a local draft. There is deliberately no send method.
type FinancialExport interface {
	Draft(ReportSummary) []FinanceLine
}

type FinanceLine struct {
	Period   string `json:"period"`
	Category string `json:"category"`
	Amount   int64  `json:"amount"`
}

type Traffic struct {
	Campaign    string `json:"campaign"`
	Visits      int64  `json:"visits"`
	Conversions int64  `json:"conversions"`
}

type AdSpend struct {
	Campaign string `json:"campaign"`
	Amount   int64  `json:"amount"`
}

type Explanation struct {
	Text    string   `json:"text"`
	SaleIDs []string `json:"sale_ids"`
}

type Identity struct {
	Issuer  string `json:"issuer"`
	Subject string `json:"subject"`
	Name    string `json:"name"`
}

type Example struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Kind   string `json:"kind"`
	Mode   string `json:"mode"`
	Sample any    `json:"sample,omitempty"`
	Error  string `json:"error,omitempty"`
}
