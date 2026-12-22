package inventory

import "fmt"

func takeFIFO(lots []Lot, qty int64) ([]Lot, []Lot, error) {
	var used []Lot
	for qty > 0 {
		if len(lots) == 0 {
			return nil, nil, fmt.Errorf("%w: не хватает %d шт.", ErrShortage, qty)
		}
		part := lots[0]
		part.Qty = min(qty, part.Qty)
		used = append(used, part)
		qty -= part.Qty
		lots[0].Qty -= part.Qty
		if lots[0].Qty == 0 {
			lots = lots[1:]
		}
	}
	return lots, used, nil
}

// ApplyFIFO prices ordered movements in place and returns the unsold lots per product.
// For each sale, Parts identifies the receipts that contributed to its cost.
func ApplyFIFO(entries []Entry) (map[int64][]Lot, error) {
	stock := make(map[int64][]Lot)
	for i := range entries {
		row := &entries[i]
		id := row.ProductID
		row.Amount = row.Qty * row.Price
		row.Expenses = row.Commission + row.Logistics + row.Ads
		if row.Kind == Receipt {
			stock[id] = append(stock[id], Lot{ID: row.ID, Day: row.Day, Qty: row.Qty, Price: row.Price})
			continue
		}
		if row.Kind != Sale {
			return nil, fmt.Errorf("%w: неизвестный тип %q", ErrInvalid, row.Kind)
		}
		remaining, used, err := takeFIFO(stock[id], row.Qty)
		if err != nil {
			return nil, fmt.Errorf("%s · %s · %w", row.Name, row.Day, err)
		}
		stock[id] = remaining
		row.Parts = used
		row.Cost = 0
		for _, part := range used {
			row.Cost += part.Qty * part.Price
		}
	}
	return stock, nil
}
