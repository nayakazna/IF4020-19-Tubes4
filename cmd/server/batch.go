package main

import (
	"fmt"
	"net/http"

	"nkashop/internal/he"
	"nkashop/internal/proto"
)

// batch computes several bills in the slots of one ciphertext. It only reads
// the account: balance and history stay as they are.
//
// @Summary     Tagihan batch (SIMD)
// @Description Menghitung beberapa tagihan sekaligus di slot satu ciphertext. Slot ke-i pada quantities adalah jumlah untuk items[i]; slot ke-i pada totals adalah tagihannya.
// @Description Jumlah item 1 sampai jumlah slot (4096 pada profil kecil, 8192 pada besar). Lebih dari itu ditolak dengan 400.
// @Description Padding: server mengisi harga, (1 - d), dan potongan slot sisa dengan nol, sehingga slot sisa terdekripsi mendekati nol.
// @Description Tidak mengubah saldo dan tidak menambah riwayat.
// @Tags        transaksi
// @Accept      json
// @Produce     json
// @Param       request body proto.Batch true "Daftar item dan satu ciphertext jumlah"
// @Success     200 {object} proto.BatchResult "Satu ciphertext berisi semua tagihan"
// @Failure     400 {object} proto.Problem "Muatan tidak valid, jumlah item di luar batas, produk atau diskon tidak ada"
// @Failure     404 {object} proto.Problem "Akun belum diaktifkan"
// @Failure     500 {object} proto.Problem "Galat server, data tidak berubah"
// @Router      /transact/batch [post]
func (s *server) batch(w http.ResponseWriter, r *http.Request) {
	var req proto.Batch
	if !decode(w, r, &req) {
		return
	}
	prices := make([]float64, len(req.Items))
	keeps := make([]float64, len(req.Items))
	cuts := make([]float64, len(req.Items))
	for i, item := range req.Items {
		product, discount, err := s.lookup(item.ProductID, item.DiscountID)
		if err != nil {
			fail(w, http.StatusBadRequest, fmt.Sprintf("item %d: %v", i, err))
			return
		}
		prices[i], keeps[i], cuts[i] = float64(product.Price), discount.Keep(), float64(discount.FixedCut)
	}

	// The evaluation runs outside the store lock: nothing is written, and the
	// account's parameters and keys never change.
	found, err := s.store.view(req.UserID, func(a *account) any { return a })
	if err != nil {
		s.respond(w, req.UserID, nil, err)
		return
	}
	out, err := s.bills(found.(*account), req.Quantities, prices, keeps, cuts)
	s.respond(w, req.UserID, out, err)
}

func (s *server) bills(a *account, quantities []byte, prices, keeps, cuts []float64) (any, error) {
	if n := len(prices); n == 0 || n > a.params.MaxSlots() {
		return nil, badRequest(fmt.Sprintf("jumlah item harus 1 sampai %d", a.params.MaxSlots()))
	}
	quantity, err := he.ParseCiphertext(a.params, quantities)
	if err != nil {
		return nil, badRequest("kuantitas: " + err.Error())
	}
	pk, rlk, err := s.store.keys(a)
	if err != nil {
		return nil, err
	}
	totals, err := he.Bill(a.params, pk, rlk, quantity, prices, keeps, cuts)
	if err != nil {
		return nil, err
	}
	raw, err := totals.MarshalBinary()
	if err != nil {
		return nil, err
	}
	return proto.BatchResult{UserID: a.UserID, Count: len(prices), Totals: raw}, nil
}
