// Package catalog reads the public product and discount list. Both the
// server and the client see it in plaintext; only quantities and money are
// encrypted.
package catalog

import (
	"encoding/json"
	"fmt"
	"os"
)

// Product is one item for sale.
type Product struct {
	// ID produk.
	ID int `json:"id" example:"1"`
	// Nama produk.
	Name string `json:"name" example:"Kopi Arabika 250g"`
	// Harga satuan p dalam rupiah.
	Price int64 `json:"price" example:"12500"`
}

// Discount is a discount code: the bill is price × quantity × (1 − Rate) − FixedCut.
type Discount struct {
	// ID diskon; 0 berarti tanpa diskon.
	ID int `json:"id" example:"3"`
	// Kode diskon yang dilihat pengguna.
	Code string `json:"code" example:"KOMBO"`
	// Diskon persentase d, antara 0 dan 1.
	Rate float64 `json:"rate" example:"0.1"`
	// Potongan tetap k dalam rupiah.
	FixedCut int64 `json:"fixed_cut" example:"500"`
}

// Keep is the share of the price left after the discount, 1 − d.
func (d Discount) Keep() float64 {
	return 1 - d.Rate
}

// Catalog is the public product and discount list.
type Catalog struct {
	// Daftar produk.
	Products []Product `json:"products"`
	// Daftar diskon.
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
		if d.Rate < 0 || d.Rate > 1 {
			return nil, fmt.Errorf("%s: diskon %d harus antara 0 dan 1", path, d.ID)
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
