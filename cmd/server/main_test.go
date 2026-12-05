package main

import (
	"bytes"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"nkashop/internal/catalog"
	"nkashop/internal/he"
	"nkashop/internal/proto"
)

type shop struct {
	t    *testing.T
	h    http.Handler
	dir  string
	keys *he.Keys
}

func newShop(t *testing.T) *shop {
	t.Helper()
	c, err := catalog.Load("../../data/catalog.json")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	st, err := openStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	return &shop{t: t, h: (&server{catalog: c, store: st}).routes(), dir: dir, keys: newKeys(t, "kecil")}
}

func newKeys(t *testing.T, profile string) *he.Keys {
	t.Helper()
	params, err := he.LoadProfile("../../configs/profiles.json", profile)
	if err != nil {
		t.Fatal(err)
	}
	return he.Generate(params)
}

func (s *shop) encrypt(values ...float64) []byte {
	s.t.Helper()
	raw, err := s.keys.EncryptVector(values)
	if err != nil {
		s.t.Fatal(err)
	}
	return raw
}

func (s *shop) activation(id string) proto.Activate {
	s.t.Helper()
	f, err := s.keys.File(id)
	if err != nil {
		s.t.Fatal(err)
	}
	return proto.Activate{UserID: id, Params: f.Params, PublicKey: f.Public, RelinKey: f.Relin, InitialBalance: s.encrypt(0)}
}

// call sends one request and, on the wanted status, decodes a 200 body into out.
func (s *shop) call(method, path string, body any, want int, out any) {
	s.t.Helper()
	var raw []byte
	if b, ok := body.([]byte); ok {
		raw = b
	} else if body != nil {
		var err error
		if raw, err = json.Marshal(body); err != nil {
			s.t.Fatal(err)
		}
	}
	w := httptest.NewRecorder()
	s.h.ServeHTTP(w, httptest.NewRequest(method, path, bytes.NewReader(raw)))
	if w.Code != want {
		s.t.Fatalf("%s %s: status %d, want %d: %.200s", method, path, w.Code, want, w.Body)
	}
	if out != nil {
		if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
			s.t.Fatal(err)
		}
	}
}

func TestActivateKeepsPublicKeys(t *testing.T) {
	s := newShop(t)
	req := s.activation("alice")
	s.call("POST", "/activate", req, http.StatusOK, nil)

	for ext, want := range map[string][]byte{".pk": req.PublicKey, ".rlk": req.RelinKey} {
		got, err := os.ReadFile(filepath.Join(s.dir, "alice"+ext))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s yang disimpan berbeda dari yang dikirim", ext)
		}
	}
}

func TestActivateRejectsBadKeys(t *testing.T) {
	s := newShop(t)
	other, err := newKeys(t, "besar").File("x")
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]func(*proto.Activate){
		"public key kosong":      func(r *proto.Activate) { r.PublicKey = nil },
		"public key sampah":      func(r *proto.Activate) { r.PublicKey = []byte("bukan kunci") },
		"public key profil lain": func(r *proto.Activate) { r.PublicKey = other.Public },
		"relin key kosong":       func(r *proto.Activate) { r.RelinKey = nil },
		"relin key sampah":       func(r *proto.Activate) { r.RelinKey = []byte("bukan kunci") },
		"relin key profil lain":  func(r *proto.Activate) { r.RelinKey = other.Relin },
		"relin key diisi publik": func(r *proto.Activate) { r.RelinKey = r.PublicKey },
	}
	for name, breakIt := range cases {
		t.Run(name, func(t *testing.T) {
			s.t = t
			req := s.activation("bob")
			breakIt(&req)
			s.call("POST", "/activate", req, http.StatusBadRequest, nil)
			s.call("GET", "/balance/bob", nil, http.StatusNotFound, nil)
		})
	}
}

func (s *shop) money(raw []byte) float64 {
	s.t.Helper()
	v, err := s.keys.Decrypt(raw)
	if err != nil {
		s.t.Fatal(err)
	}
	return v
}

func (s *shop) near(what string, raw []byte, want float64) {
	s.t.Helper()
	if got := s.money(raw); math.Abs(got-want) > 0.01 {
		s.t.Errorf("%s = %.8f, want %v", what, got, want)
	}
}

func (s *shop) activate(id string) {
	s.t.Helper()
	s.call("POST", "/activate", s.activation(id), http.StatusOK, nil)
}

func (s *shop) topup(id string, amount float64) proto.Balance {
	s.t.Helper()
	var out proto.Balance
	s.call("POST", "/topup", proto.Topup{UserID: id, Amount: s.encrypt(amount)}, http.StatusOK, &out)
	return out
}

func (s *shop) purchase(id string, product, discount int, quantity float64) proto.Transact {
	s.t.Helper()
	return proto.Transact{
		UserID: id, ProductID: product, DiscountID: discount,
		Quantity: s.encrypt(quantity),
		Metadata: s.encrypt(float64(product), quantity, float64(discount)),
	}
}

func TestTransactUpdatesEncryptedBalance(t *testing.T) {
	s := newShop(t)
	s.activate("alice")
	s.topup("alice", 100000)

	var out proto.TransactResult
	s.call("POST", "/transact", s.purchase("alice", 1, 3, 2), http.StatusOK, &out)
	s.near("tagihan", out.Total, 22000)
	s.near("saldo", out.Balance, 78000)

	// The balance now sits two levels down; fresh amounts must still add to it.
	s.near("saldo setelah topup", s.topup("alice", 500.5).Balance, 78500.5)
	s.call("POST", "/transact", s.purchase("alice", 2, 0, 1), http.StatusOK, &out)
	s.near("saldo setelah beli lagi", out.Balance, 70500.5)

	var stored proto.Balance
	s.call("GET", "/balance/alice", nil, http.StatusOK, &stored)
	s.near("saldo tersimpan", stored.Balance, 70500.5)
}

func TestTransactKeepsMetadata(t *testing.T) {
	s := newShop(t)
	s.activate("alice")
	req := s.purchase("alice", 3, 1, 4)
	s.call("POST", "/transact", req, http.StatusOK, nil)

	var history []proto.Transaction
	s.call("GET", "/transactions/alice", nil, http.StatusOK, &history)
	if len(history) != 1 || !bytes.Equal(history[0].Metadata, req.Metadata) {
		t.Fatal("riwayat tidak mengembalikan ciphertext metadata yang dikirim")
	}
	got, err := s.keys.DecryptVector(history[0].Metadata, 3)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []float64{3, 4, 1} {
		if math.Abs(got[i]-want) > 0.01 {
			t.Errorf("slot %d = %v, want %v", i, got[i], want)
		}
	}
}

func TestTransactRequiresMetadata(t *testing.T) {
	s := newShop(t)
	s.activate("alice")
	before := s.topup("alice", 1000).Balance
	for name, metadata := range map[string][]byte{"tidak ada": nil, "sampah": []byte("bukan ciphertext")} {
		t.Run(name, func(t *testing.T) {
			s.t = t
			req := s.purchase("alice", 1, 0, 1)
			req.Metadata = metadata
			s.call("POST", "/transact", req, http.StatusBadRequest, nil)
		})
	}
	s.t = t
	var after proto.Balance
	s.call("GET", "/balance/alice", nil, http.StatusOK, &after)
	if !bytes.Equal(after.Balance, before) {
		t.Error("saldo berubah setelah transaksi ditolak")
	}
}

// A truncated object must be refused, not crash the server, and must leave
// balance and history alone.
func TestTruncatedCiphertextsChangeNothing(t *testing.T) {
	s := newShop(t)
	s.activate("alice")
	before := s.topup("alice", 1000).Balance
	amount := s.encrypt(5)
	cut := amount[:len(amount)-5]

	s.call("POST", "/topup", proto.Topup{UserID: "alice", Amount: cut}, http.StatusBadRequest, nil)
	req := s.purchase("alice", 1, 0, 1)
	req.Quantity = cut
	s.call("POST", "/transact", req, http.StatusBadRequest, nil)
	req = s.purchase("alice", 1, 0, 1)
	req.Metadata = cut
	s.call("POST", "/transact", req, http.StatusBadRequest, nil)
	s.call("POST", "/transact/batch", proto.Batch{UserID: "alice", Items: []proto.BillLine{{ProductID: 1}}, Quantities: cut}, http.StatusBadRequest, nil)
	s.call("POST", "/topup", []byte(`{"user_id":"alice","amount":"!!!"}`), http.StatusBadRequest, nil)

	var after proto.Balance
	s.call("GET", "/balance/alice", nil, http.StatusOK, &after)
	if !bytes.Equal(after.Balance, before) {
		t.Error("saldo berubah")
	}
	var history []proto.Transaction
	s.call("GET", "/transactions/alice", nil, http.StatusOK, &history)
	if len(history) != 0 {
		t.Errorf("%d riwayat tercatat", len(history))
	}
}
