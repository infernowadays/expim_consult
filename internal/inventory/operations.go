// Package inventory owns the inventory journal and stock valuation. Money is in kopecks.
package inventory

import (
	"context"
	"errors"
	"fmt"
	"time"
)

const (
	Receipt  = "receipt"
	Sale     = "sale"
	maxMoney = 999_999_999
)

var (
	ErrInvalid  = errors.New("некорректная операция")
	ErrConflict = errors.New("с этим ключом уже сохранена другая операция")
	ErrShortage = errors.New("недостаточно товара")
)

type Operation struct {
	Day        string `json:"day"`
	ProductID  int64  `json:"product_id"`
	Kind       string `json:"kind"`
	Market     string `json:"market"`
	Qty        int64  `json:"qty"`
	Price      int64  `json:"price"`
	Commission int64  `json:"commission"`
	Logistics  int64  `json:"logistics"`
	Ads        int64  `json:"ads"`
}

type RecordRequest struct {
	Source, Key string
	Operation
}

func (c RecordRequest) Validate() error {
	if _, err := time.Parse(time.DateOnly, c.Day); err != nil || c.Day < "0001-01-01" {
		return fmt.Errorf("%w: проверьте дату", ErrInvalid)
	}
	if c.Source == "" || c.Key == "" || c.ProductID < 1 || c.Qty < 1 || c.Qty > 999999 {
		return ErrInvalid
	}
	for _, v := range []int64{c.Price, c.Commission, c.Logistics, c.Ads} {
		if v < 0 || v > maxMoney {
			return fmt.Errorf("%w: проверьте сумму", ErrInvalid)
		}
	}
	switch c.Kind {
	case Receipt:
		if c.Market != "" || c.Commission+c.Logistics+c.Ads > 0 {
			return ErrInvalid
		}
	case Sale:
		if c.Market == "" {
			return fmt.Errorf("%w: выберите площадку", ErrInvalid)
		}
	default:
		return ErrInvalid
	}
	return nil
}

type Entry struct {
	Operation
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Amount   int64  `json:"amount"`
	Expenses int64  `json:"expenses"`
	Cost     int64  `json:"cost"`
	Parts    []Lot  `json:"parts"`
}

type Lot struct {
	ID    int64  `json:"id"`
	Day   string `json:"day"`
	Qty   int64  `json:"qty"`
	Price int64  `json:"price"`
}

type Snapshot struct {
	Products []Product
	Markets  []Market
	Entries  []Entry
	Revision int64
}

type RecordResult struct {
	ID      int64 `json:"id"`
	Created bool  `json:"created"`
}

type Shortage struct {
	Product string
	Day     string
	Missing int64
}

// Journal is scoped to one transaction. Append locks the product until commit.
// FirstShortage checks closing quantities including later sales of this product.
type Journal interface {
	Append(context.Context, RecordRequest) (RecordResult, error)
	FirstShortage(context.Context, int64) (*Shortage, error)
}

// RecordOperation validates and appends one movement. The caller must roll back on error.
func RecordOperation(ctx context.Context, j Journal, c RecordRequest) (RecordResult, error) {
	if err := c.Validate(); err != nil {
		return RecordResult{}, err
	}
	result, err := j.Append(ctx, c)
	// A receipt can change costs, but it can never cause a shortage.
	if err != nil || !result.Created || c.Kind == Receipt {
		return result, err
	}
	// A backdated sale may leave a later sale short.
	shortage, err := j.FirstShortage(ctx, c.ProductID)
	if err != nil {
		return RecordResult{}, err
	}
	if shortage != nil {
		return RecordResult{}, fmt.Errorf("%s · %s · %w: не хватает %d шт.", shortage.Product, shortage.Day, ErrShortage, shortage.Missing)
	}
	return result, nil
}
