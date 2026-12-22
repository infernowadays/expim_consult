// Package analytics builds a financial report from the journal, without write access.
package analytics

import (
	"context"
	"errors"
	"math"
	"time"

	"expim/internal/inventory"
)

// JSON numbers must preserve whole kopecks in the browser. Each movement
// fits this range by construction, but the accumulated totals may exceed it.
const maxKopecks = 1<<53 - 1

var ErrAmountRange = errors.New("сумма отчёта слишком велика для точного отображения в копейках. Выберите другой период")

// Reader returns a consistent snapshot with its own entries, ordered by day,
// receipts before sales, then ID. Earlier movements determine the opening stock.
type Reader interface {
	ReadSnapshot(context.Context, string) (inventory.Snapshot, error)
}

type Service struct{ Reader Reader }

type Row struct {
	inventory.Entry
	Profit int64 `json:"profit"`
}

type Summary struct {
	Qty        int64    `json:"qty"`
	Amount     int64    `json:"amount"`
	Cost       int64    `json:"cost"`
	Commission int64    `json:"commission"`
	Logistics  int64    `json:"logistics"`
	Ads        int64    `json:"ads"`
	Expenses   int64    `json:"expenses"`
	Profit     int64    `json:"profit"`
	Margin     *float64 `json:"margin"`
}

type Group struct {
	Label     string `json:"label"`
	ProductID int64  `json:"product_id,omitempty"`
	Summary
}

type Stock struct {
	inventory.Product
	Lots  []inventory.Lot `json:"lots"`
	Qty   int64           `json:"qty"`
	Value int64           `json:"value"`
}

type Report struct {
	Start      string             `json:"start"`
	End        string             `json:"end"`
	Revision   int64              `json:"revision"`
	Markets    []inventory.Market `json:"markets"`
	Total      Summary            `json:"total"`
	Operations []Row              `json:"operations"`
	Groups     map[string][]Group `json:"groups"`
	Stock      []Stock            `json:"stock"`
	StockQty   int64              `json:"stock_qty"`
	StockValue int64              `json:"stock_value"`
}

func (t *Summary) add(s Row) {
	t.Qty += s.Qty
	t.Amount += s.Amount
	t.Cost += s.Cost
	t.Expenses += s.Expenses
	t.Commission += s.Commission
	t.Logistics += s.Logistics
	t.Ads += s.Ads
	t.Profit += s.Profit
}

func (t *Summary) finish() {
	if t.Amount > 0 {
		v := math.Round(10000*float64(t.Profit)/float64(t.Amount)) / 100
		t.Margin = &v
	}
}

// Keep first-seen order for the chart and the tables.
type breakdown[K comparable] struct {
	index map[K]int
	rows  []Group
}

func newBreakdown[K comparable]() breakdown[K] {
	return breakdown[K]{index: make(map[K]int), rows: []Group{}}
}

func (b *breakdown[K]) add(key K, group Group, sale Row) {
	i, ok := b.index[key]
	if !ok {
		i = len(b.rows)
		b.index[key] = i
		b.rows = append(b.rows, group)
	}
	b.rows[i].add(sale)
}

func (b breakdown[K]) finish() []Group {
	for i := range b.rows {
		b.rows[i].finish()
	}
	return b.rows
}

func (s Service) Report(ctx context.Context, start, end string) (Report, error) {
	through := end
	if through == "" {
		through = "9999-12-31"
	}
	snapshot, err := s.Reader.ReadSnapshot(ctx, through)
	if err != nil {
		return Report{}, err
	}
	lots, err := inventory.ApplyFIFO(snapshot.Entries)
	if err != nil {
		return Report{}, err
	}
	if start == "" {
		start = time.Now().UTC().Format(time.DateOnly)
		end = start
		if len(snapshot.Entries) > 0 {
			start = snapshot.Entries[0].Day
			end = snapshot.Entries[len(snapshot.Entries)-1].Day
		}
	}
	r := Report{
		Start: start, End: end, Revision: snapshot.Revision, Markets: snapshot.Markets,
		Operations: []Row{}, Stock: []Stock{},
	}
	products := newBreakdown[int64]()
	markets := newBreakdown[string]()
	days := newBreakdown[string]()
	for _, e := range snapshot.Entries {
		if e.Day < start {
			continue
		}
		row := Row{Entry: e}
		if e.Kind == inventory.Sale {
			row.Profit = e.Amount - e.Cost - e.Expenses
			r.Total.add(row)
			// Nonnegative revenue and charges bound every subtotal and absolute profit.
			if r.Total.Amount > maxKopecks || r.Total.Cost+r.Total.Expenses > maxKopecks {
				return Report{}, ErrAmountRange
			}
			products.add(e.ProductID, Group{ProductID: e.ProductID, Label: e.Name}, row)
			markets.add(e.Market, Group{Label: e.Market}, row)
			days.add(e.Day, Group{Label: e.Day}, row)
		} else {
			row.Parts = []inventory.Lot{}
		}
		r.Operations = append(r.Operations, row)
	}
	r.Total.finish()
	r.Groups = map[string][]Group{
		"name":   products.finish(),
		"market": markets.finish(),
		"day":    days.finish(),
	}
	for _, p := range snapshot.Products {
		item := Stock{Product: p, Lots: lots[p.ID]}
		if item.Lots == nil {
			item.Lots = []inventory.Lot{}
		}
		for _, l := range item.Lots {
			item.Qty += l.Qty
			item.Value += l.Qty * l.Price
			if r.StockValue+item.Value > maxKopecks {
				return Report{}, ErrAmountRange
			}
		}
		r.Stock = append(r.Stock, item)
		r.StockQty += item.Qty
		r.StockValue += item.Value
	}
	return r, nil
}
