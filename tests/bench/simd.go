package main

import (
	"fmt"
	"math/big"
	"strconv"

	"github.com/tuneinsight/lattigo/v6/core/rlwe"

	"nkashop/internal/he"
	"nkashop/internal/proto"
)

// simdSizes are the bill counts compared between one batch and one request
// per bill. Each slot cycles through the products and discounts, so every
// batch mixes discount kinds.
var simdSizes = []int{2, 8}

// simd compares /transact/batch with n separate /transact calls: evaluation
// time, end-to-end time, ciphertext bytes moved, and the largest bill error.
func (b *bench) simd() error {
	params, k := b.params, b.keys
	for _, n := range simdSizes {
		prices, keeps, cuts, qs := b.batchLines(n)
		items := b.batchItems(n)
		want := make([]*big.Rat, n)
		for i, it := range items {
			bill, err := b.referenceBill(step{product: it.ProductID, discount: it.DiscountID, quantity: int(qs[i])})
			if err != nil {
				return err
			}
			want[i] = bill
		}

		quantities, err := k.EncryptVector(qs)
		if err != nil {
			return err
		}
		qct, err := he.ParseCiphertext(params, quantities)
		if err != nil {
			return err
		}
		if err := b.measure(fmt.Sprintf("server_batch_%d", n), fmt.Sprintf("SIMD: %d tagihan dalam satu ciphertext (he.Bill)", n), same(func() error {
			_, err := he.Bill(params, k.Public, k.Relin, qct, prices, keeps, cuts)
			return err
		})); err != nil {
			return err
		}

		singles := make([]*rlwe.Ciphertext, n)
		for i := range n {
			if singles[i], err = encryptCt(k, qs[i]); err != nil {
				return err
			}
		}
		if err := b.measure(fmt.Sprintf("server_single_%d", n), fmt.Sprintf("%d tagihan satu per satu (he.Bill per tagihan)", n), same(func() error {
			for i := range n {
				if _, err := he.Bill(params, k.Public, k.Relin, singles[i], prices[i:i+1], keeps[i:i+1], cuts[i:i+1]); err != nil {
					return err
				}
			}
			return nil
		})); err != nil {
			return err
		}

		batchUser, err := b.activate()
		if err != nil {
			return err
		}
		var batchBytes int
		var batchErr float64
		batchOnce := func() error {
			quantities, err := k.EncryptVector(qs)
			if err != nil {
				return err
			}
			var out proto.BatchResult
			if err := b.post("/transact/batch", proto.Batch{UserID: batchUser, Items: items, Quantities: quantities}, &out); err != nil {
				return err
			}
			got, err := k.DecryptVector(out.Totals, out.Count)
			if err != nil {
				return err
			}
			batchBytes = len(quantities) + len(out.Totals)
			batchErr = maxError(got, want)
			return nil
		}
		if err := b.measure(fmt.Sprintf("e2e_batch_%d", n), fmt.Sprintf("SIMD: enkripsi, POST /transact/batch dengan %d item, dekripsi", n), same(batchOnce)); err != nil {
			return err
		}

		var singleBytes int
		var singleErr float64
		if err := b.measure(fmt.Sprintf("e2e_single_%d", n), fmt.Sprintf("%d kali enkripsi, POST /transact, penyimpanan, dekripsi", n), func() (func() error, error) {
			user, err := b.activate()
			if err != nil {
				return nil, err
			}
			return func() error {
				bytes := 0
				got := make([]float64, n)
				for i, it := range items {
					q, err := k.Encrypt(qs[i])
					if err != nil {
						return err
					}
					meta, err := k.EncryptVector([]float64{float64(it.ProductID), qs[i], float64(it.DiscountID)})
					if err != nil {
						return err
					}
					var out proto.TransactResult
					if err := b.post("/transact", proto.Transact{UserID: user, ProductID: it.ProductID, DiscountID: it.DiscountID, Quantity: q, Metadata: meta}, &out); err != nil {
						return err
					}
					if got[i], err = k.Decrypt(out.Total); err != nil {
						return err
					}
					if _, err := k.Decrypt(out.Balance); err != nil {
						return err
					}
					bytes += len(q) + len(meta) + len(out.Total) + len(out.Balance)
				}
				singleBytes = bytes
				singleErr = maxError(got, want)
				return nil
			}, nil
		}); err != nil {
			return err
		}

		b.simdRows = append(b.simdRows,
			simdRow(b, n, "simd", "server_batch", "e2e_batch", batchBytes, batchErr),
			simdRow(b, n, "satu_per_satu", "server_single", "e2e_single", singleBytes, singleErr))
	}
	return nil
}

func (b *bench) batchItems(n int) []proto.BillLine {
	items := make([]proto.BillLine, n)
	for i := range items {
		items[i] = proto.BillLine{
			ProductID:  b.cat.Products[i%len(b.cat.Products)].ID,
			DiscountID: b.cat.Discounts[i%len(b.cat.Discounts)].ID,
		}
	}
	return items
}

func maxError(got []float64, want []*big.Rat) float64 {
	worst := 0.0
	for i, w := range want {
		diff := new(big.Rat).Sub(new(big.Rat).SetFloat64(got[i]), w)
		d, _ := diff.Abs(diff).Float64()
		worst = max(worst, d)
	}
	return worst
}

func simdRow(b *bench, n int, mode, server, e2e string, bytes int, maxErr float64) []string {
	find := func(prefix string) string {
		name := fmt.Sprintf("%s_%d", prefix, n)
		for _, m := range b.metrics {
			if m.name == name {
				return ms(median(m.samples))
			}
		}
		return ""
	}
	return []string{
		b.profile, strconv.Itoa(n), mode, find(server), find(e2e),
		strconv.FormatFloat(float64(bytes)/1024, 'f', 2, 64),
		strconv.FormatFloat(maxErr, 'e', 3, 64),
	}
}
