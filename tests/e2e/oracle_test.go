package e2e

import (
	"path/filepath"
	"testing"

	"nkashop/internal/catalog"
)

func loadCatalog(t *testing.T) *catalog.Catalog {
	t.Helper()
	c, err := catalog.Load(filepath.Join(repoRoot, "data", "catalog.json"))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// referenceBill is the spec's t = p × q × (1 − d) − k in plaintext rupiah.
func referenceBill(t *testing.T, c *catalog.Catalog, productID, discountID int, quantity float64) float64 {
	t.Helper()
	p, ok := c.Product(productID)
	if !ok {
		t.Fatalf("produk %d tidak ada di katalog", productID)
	}
	d, ok := c.Discount(discountID)
	if !ok {
		t.Fatalf("diskon %d tidak ada di katalog", discountID)
	}
	return float64(p.Price)*quantity*(1-d.Rate) - float64(d.FixedCut)
}
