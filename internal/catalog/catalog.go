// Package catalog reads the public product and discount list. Both the
// server and the client see it in plaintext; only quantities and money are
// encrypted.
package catalog

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
)

type Product struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Price int64  `json:"price"`
}

type Discount struct {
	ID       int     `json:"id"`
	Code     string  `json:"code"`
	Rate     float64 `json:"rate"`
	FixedCut int64   `json:"fixed_cut"`
}

// KeepPercent is the share of the price left after the discount, in whole
// percent, so the bill can multiply by an integer.
func (d Discount) KeepPercent() int64 {
	return 100 - int64(math.Round(d.Rate*100))
}

type Catalog struct {
	Products  []Product  `json:"products"`
	Discounts []Discount `json:"discounts"`
}

func Load(path string) (*Catalog, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var c Catalog
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	for _, p := range c.Products {
		if p.Price <= 0 {
			return nil, fmt.Errorf("%s: produk %d harus berharga positif", path, p.ID)
		}
	}
	for _, d := range c.Discounts {
		percent := d.Rate * 100
		if d.Rate < 0 || d.Rate > 1 || math.Abs(percent-math.Round(percent)) > 1e-9 {
			return nil, fmt.Errorf("%s: diskon %d harus persen bulat antara 0 dan 100", path, d.ID)
		}
		if d.FixedCut < 0 {
			return nil, fmt.Errorf("%s: potongan diskon %d tidak boleh negatif", path, d.ID)
		}
	}
	return &c, nil
}

func (c *Catalog) Product(id int) (Product, bool) {
	for _, p := range c.Products {
		if p.ID == id {
			return p, true
		}
	}
	return Product{}, false
}

func (c *Catalog) Discount(id int) (Discount, bool) {
	for _, d := range c.Discounts {
		if d.ID == id {
			return d, true
		}
	}
	return Discount{}, false
}
