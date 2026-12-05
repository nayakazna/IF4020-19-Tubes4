package e2e

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"path/filepath"
	"strconv"
	"testing"

	"nkashop/internal/he"
	"nkashop/internal/proto"
)

// U01: activate with an encrypted zero, then CheckBalance decrypts to ~0.
func TestU01ActivateAndInitialBalance(t *testing.T) {
	u := newUser(t, "u01")
	activated := u.activate()
	if activated.UserID != u.id {
		t.Fatalf("user_id %q, want %q", activated.UserID, u.id)
	}

	got := u.balance()
	if !bytes.Equal(got.Balance, activated.Balance) {
		t.Error("CheckBalance mengembalikan ciphertext berbeda dari yang disimpan saat Activate")
	}
	assertNear(t, "saldo awal", u.decryptMoney(got.Balance), 0)
	t.Logf("ukuran ciphertext saldo: %d byte biner, %d byte Base64",
		len(got.Balance), base64.StdEncoding.EncodedLen(len(got.Balance)))

	t.Run("aktivasi ulang ditolak", func(t *testing.T) {
		mustFail(t, postJSON(t, "/activate", u.activateRequest(0)), http.StatusConflict)
	})
}

// U04: repeated whole and fractional top-ups match the plaintext sum.
func TestU04RepeatedTopup(t *testing.T) {
	u := newUser(t, "u04")
	u.activate()

	amounts := []float64{50000, 12345.67, 0.5, 100000, 0.01, 7500.25}
	want := 0.0
	for i, amount := range amounts {
		want += amount
		reply := u.topup(amount)
		assertNear(t, "saldo setelah topup ke-"+strconv.Itoa(i+1), u.decryptMoney(reply.Balance), want)

		if stored := u.balance(); !bytes.Equal(stored.Balance, reply.Balance) {
			t.Fatalf("topup ke-%d: CheckBalance berbeda dari balasan Topup", i+1)
		}
	}
}

// U08: malformed payloads get 400 and leave the account untouched.
func TestU08InvalidPayload(t *testing.T) {
	u := newUser(t, "u08")
	u.activate()
	u.topup(10000)
	before := u.balance().Balance

	valid := u.transactRequest(1, 0, 1)
	notCiphertext := base64.StdEncoding.EncodeToString([]byte("bukan ciphertext"))

	cases := []struct {
		name, path string
		body       []byte
	}{
		{"topup: bukan JSON", "/topup", []byte(`{"user_id":`)},
		{"topup: user_id bertipe angka", "/topup", []byte(`{"user_id": 42, "amount": ""}`)},
		{"topup: Base64 tidak valid", "/topup", []byte(`{"user_id":"` + u.id + `","amount":"!!!tidak-base64!!!"}`)},
		{"topup: biner gagal dimuat", "/topup", []byte(`{"user_id":"` + u.id + `","amount":"` + notCiphertext + `"}`)},
		{"topup: nominal kosong", "/topup", []byte(`{"user_id":"` + u.id + `"}`)},
		{"transact: bukan JSON", "/transact", []byte(`[1,2,3`)},
		{"transact: product_id bertipe string", "/transact", []byte(`{"user_id":"` + u.id + `","product_id":"satu"}`)},
		{"transact: produk tidak ada", "/transact", mustJSON(t, withProduct(valid, 999))},
		{"transact: diskon tidak ada", "/transact", mustJSON(t, withDiscount(valid, 999))},
		{"transact: kuantitas gagal dimuat", "/transact", []byte(`{"user_id":"` + u.id + `","product_id":1,"discount_id":0,"quantity":"` + notCiphertext + `"}`)},
		{"activate: bukan JSON", "/activate", []byte(`nope`)},
		{"activate: parameter tidak valid", "/activate", mustJSON(t, withParams(u.activateRequest(0), []byte("x")))},
		{"activate: ID tidak valid", "/activate", mustJSON(t, withUserID(u.activateRequest(0), "Bukan ID!"))},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mustFail(t, postRaw(t, c.path, c.body), http.StatusBadRequest)
		})
	}

	t.Run("ciphertext dari profil lain", func(t *testing.T) {
		other := "besar"
		if profile == "besar" {
			other = "kecil"
		}
		params, err := he.LoadProfile(filepath.Join(repoRoot, "configs", "profiles.json"), other)
		if err != nil {
			t.Fatal(err)
		}
		foreign, err := he.Generate(params).Encrypt(1000)
		if err != nil {
			t.Fatal(err)
		}
		mustFail(t, postJSON(t, "/topup", proto.Topup{UserID: u.id, Amount: foreign}), http.StatusBadRequest)
	})

	if after := u.balance().Balance; !bytes.Equal(after, before) {
		t.Error("saldo berubah setelah permintaan yang ditolak")
	}
	if n := len(u.transactions()); n != 0 {
		t.Errorf("ada %d transaksi setelah permintaan yang ditolak", n)
	}
}

// U08, tampered half: a bit flip still loads and the server cannot notice, so
// this logs the outcome. Own account, because the balance may end up ruined.
func TestU08TamperedCiphertext(t *testing.T) {
	u := newUser(t, "u08t")
	u.activate()

	amount := u.encryptMoney(1000)
	tampered := bytes.Clone(amount)
	tampered[len(tampered)-1] ^= 0x01 // lowest byte of one coefficient

	r := postJSON(t, "/topup", proto.Topup{UserID: u.id, Amount: tampered})
	switch r.status {
	case http.StatusBadRequest:
		t.Log("server menolak ciphertext yang diubah (400)")
	case http.StatusOK:
		var out proto.Balance
		mustOK(t, r, &out)
		got := u.decryptMoney(out.Balance)
		t.Logf("server menerima ciphertext yang diubah; saldo terdekripsi %.6f, acuan 1000, galat %.3g",
			got, got-1000)
	default:
		t.Fatalf("status %d, want 200 atau 400: %s", r.status, r.body)
	}
}

// U10: every per-account service answers 404 for an ID never activated.
func TestU10InactiveAccount(t *testing.T) {
	ghost := newUser(t, "u10") // keys only, never activated

	cases := []struct {
		name string
		do   func() response
	}{
		{"CheckBalance", func() response { return get(t, "/balance/"+ghost.id) }},
		{"Topup", func() response {
			return postJSON(t, "/topup", proto.Topup{UserID: ghost.id, Amount: ghost.encryptMoney(1000)})
		}},
		{"Transact", func() response { return postJSON(t, "/transact", ghost.transactRequest(1, 0, 1)) }},
		{"GetTransact", func() response { return get(t, "/transactions/"+ghost.id) }},
		{"CheckBalance dengan ID tidak valid", func() response { return get(t, "/balance/..%2Fetc") }},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			mustFail(t, c.do(), http.StatusNotFound)
		})
	}
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func withProduct(r proto.Transact, id int) proto.Transact   { r.ProductID = id; return r }
func withDiscount(r proto.Transact, id int) proto.Transact  { r.DiscountID = id; return r }
func withParams(r proto.Activate, p []byte) proto.Activate  { r.Params = p; return r }
func withUserID(r proto.Activate, id string) proto.Activate { r.UserID = id; return r }
