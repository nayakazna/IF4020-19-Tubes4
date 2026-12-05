package main

import (
	"bytes"
	"fmt"
	"math"
	"net/http"
	"testing"

	"nkashop/internal/proto"
)

func TestBatchMatchesOneByOne(t *testing.T) {
	// product, discount, quantity, expected bill
	rows := [][4]float64{
		{1, 3, 2, 22000},
		{2, 0, 1, 8000},
		{3, 1, 4, 54000},
		{1, 2, 3, 37000},
		{2, 3, 5, 35500},
		{3, 0, 1, 15000},
		{1, 1, 10, 112500},
		{2, 2, 7, 55500},
	}
	for _, n := range []int{2, 8} {
		t.Run(fmt.Sprintf("%d tagihan", n), func(t *testing.T) {
			s := newShop(t)
			s.activate("alice")
			before := s.topup("alice", 1000000).Balance

			var items []proto.BillLine
			var quantities []float64
			for _, r := range rows[:n] {
				items = append(items, proto.BillLine{ProductID: int(r[0]), DiscountID: int(r[1])})
				quantities = append(quantities, r[2])
			}
			// A slot past the last item must not show up in the bills.
			quantities = append(quantities, 99)

			var out proto.BatchResult
			s.call("POST", "/transact/batch", proto.Batch{UserID: "alice", Items: items, Quantities: s.encrypt(quantities...)}, http.StatusOK, &out)
			if out.Count != n {
				t.Fatalf("count %d, want %d", out.Count, n)
			}
			totals, err := s.keys.DecryptVector(out.Totals, n+1)
			if err != nil {
				t.Fatal(err)
			}

			var stored proto.Balance
			s.call("GET", "/balance/alice", nil, http.StatusOK, &stored)
			if !bytes.Equal(stored.Balance, before) {
				t.Error("batch mengubah saldo")
			}
			var history []proto.Transaction
			s.call("GET", "/transactions/alice", nil, http.StatusOK, &history)
			if len(history) != 0 {
				t.Errorf("batch menambah %d riwayat", len(history))
			}

			for i, r := range rows[:n] {
				var single proto.TransactResult
				s.call("POST", "/transact", s.purchase("alice", int(r[0]), int(r[1]), r[2]), http.StatusOK, &single)
				if one := s.money(single.Total); math.Abs(totals[i]-r[3]) > 0.01 || math.Abs(totals[i]-one) > 0.01 {
					t.Errorf("slot %d = %.6f, satuan %.6f, acuan %v", i, totals[i], one, r[3])
				}
			}
			if math.Abs(totals[n]) > 0.01 {
				t.Errorf("slot kosong = %.6f, want 0", totals[n])
			}
		})
	}
}

func TestBatchRejects(t *testing.T) {
	s := newShop(t)
	s.activate("alice")
	q := s.encrypt(1)
	line := proto.BillLine{ProductID: 1}
	tooMany := make([]proto.BillLine, s.keys.Params.MaxSlots()+1)
	for i := range tooMany {
		tooMany[i] = line
	}
	for name, c := range map[string]struct {
		req  proto.Batch
		want int
	}{
		"akun belum aktif":    {proto.Batch{UserID: "bob", Items: []proto.BillLine{line}, Quantities: q}, http.StatusNotFound},
		"tanpa item":          {proto.Batch{UserID: "alice", Quantities: q}, http.StatusBadRequest},
		"melebihi kapasitas":  {proto.Batch{UserID: "alice", Items: tooMany, Quantities: q}, http.StatusBadRequest},
		"produk tidak ada":    {proto.Batch{UserID: "alice", Items: []proto.BillLine{{ProductID: 999}}, Quantities: q}, http.StatusBadRequest},
		"diskon tidak ada":    {proto.Batch{UserID: "alice", Items: []proto.BillLine{{ProductID: 1, DiscountID: 999}}, Quantities: q}, http.StatusBadRequest},
		"kuantitas tidak ada": {proto.Batch{UserID: "alice", Items: []proto.BillLine{line}}, http.StatusBadRequest},
	} {
		t.Run(name, func(t *testing.T) {
			s.t = t
			s.call("POST", "/transact/batch", c.req, c.want, nil)
		})
	}
}
