package inventory

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

var (
	ErrDuplicateSKU  = errors.New("товар с таким артикулом уже есть")
	ErrDuplicateName = errors.New("товар с таким названием уже есть")
	ErrStaleProduct  = errors.New("карточка изменилась. Обновите отчёт и откройте товар заново")
)

type Product struct {
	ID      int64    `json:"id"`
	Name    string   `json:"name"`
	SKU     string   `json:"sku"`
	Version int64    `json:"version"`
	Codes   []string `json:"codes,omitempty"`
}

type Market struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type ProductChange struct {
	ID      int64  `json:"-"`
	Name    string `json:"name"`
	SKU     string `json:"sku"`
	Version *int64 `json:"version"`
}

func (c *ProductChange) Validate() error {
	c.Name = strings.Join(strings.Fields(c.Name), " ")
	c.SKU = strings.TrimSpace(c.SKU)
	if c.Name == "" || utf8.RuneCountInString(c.Name) > 100 || strings.IndexFunc(c.Name, unicode.IsControl) >= 0 {
		return fmt.Errorf("%w: укажите название до 100 символов", ErrInvalid)
	}
	if c.SKU == "" || utf8.RuneCountInString(c.SKU) > 48 || strings.IndexFunc(c.SKU, unicode.IsControl) >= 0 {
		return fmt.Errorf("%w: укажите артикул до 48 символов", ErrInvalid)
	}
	if (c.ID > 0) != (c.Version != nil) || (c.Version != nil && *c.Version < 0) {
		return fmt.Errorf("%w: проверьте версию товара", ErrInvalid)
	}
	return nil
}
