package e2e

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"nkashop/internal/he"
	"nkashop/internal/proto"
)

// Tolerance is the largest absolute error, in rupiah, between a decrypted
// amount and its plaintext reference. The report cites this one number.
const Tolerance = 0.01

// The server encrypts money in sen until he.Bill multiplies ciphertexts;
// after that this returns 1.
func moneyScale() float64 { return he.SenPerRupiah }

type user struct {
	t    *testing.T
	id   string
	keys *he.Keys
}

var userSeq atomic.Int64

func newUser(t *testing.T, prefix string) *user {
	t.Helper()
	params, err := he.LoadProfile(filepath.Join(repoRoot, "configs", "profiles.json"), profile)
	if err != nil {
		t.Fatal(err)
	}
	return &user{t: t, id: uniqueID(prefix), keys: he.Generate(params)}
}

// The time in the ID keeps a reused NKASHOP_SERVER from seeing it twice.
func uniqueID(prefix string) string {
	return fmt.Sprintf("%s-%d-%d", prefix, time.Now().UnixMilli()%1e8, userSeq.Add(1))
}

func (u *user) encryptMoney(rupiah float64) []byte {
	u.t.Helper()
	raw, err := u.keys.Encrypt(rupiah * moneyScale())
	if err != nil {
		u.t.Fatal(err)
	}
	return raw
}

func (u *user) decryptMoney(raw []byte) float64 {
	u.t.Helper()
	v, err := u.keys.Decrypt(raw)
	if err != nil {
		u.t.Fatal(err)
	}
	return v / moneyScale()
}

func (u *user) activateRequest(initial float64) proto.Activate {
	u.t.Helper()
	f, err := u.keys.File(u.id)
	if err != nil {
		u.t.Fatal(err)
	}
	return proto.Activate{
		UserID:         u.id,
		Params:         f.Params,
		PublicKey:      f.Public,
		RelinKey:       f.Relin,
		InitialBalance: u.encryptMoney(initial),
	}
}

// activate opens the account with an encrypted zero balance.
func (u *user) activate() proto.Balance {
	u.t.Helper()
	var out proto.Balance
	mustOK(u.t, postJSON(u.t, "/activate", u.activateRequest(0)), &out)
	return out
}

func (u *user) balance() proto.Balance {
	u.t.Helper()
	var out proto.Balance
	mustOK(u.t, get(u.t, "/balance/"+u.id), &out)
	return out
}

func (u *user) topup(rupiah float64) proto.Balance {
	u.t.Helper()
	var out proto.Balance
	mustOK(u.t, postJSON(u.t, "/topup", proto.Topup{UserID: u.id, Amount: u.encryptMoney(rupiah)}), &out)
	return out
}

// Quantity is not money, so it skips moneyScale.
func (u *user) transactRequest(productID, discountID int, quantity float64) proto.Transact {
	u.t.Helper()
	q, err := u.keys.Encrypt(quantity)
	if err != nil {
		u.t.Fatal(err)
	}
	meta, err := u.keys.EncryptVector([]float64{float64(productID), quantity, float64(discountID)})
	if err != nil {
		u.t.Fatal(err)
	}
	return proto.Transact{UserID: u.id, ProductID: productID, DiscountID: discountID, Quantity: q, Metadata: meta}
}

func (u *user) transact(productID, discountID int, quantity float64) proto.TransactResult {
	u.t.Helper()
	var out proto.TransactResult
	mustOK(u.t, postJSON(u.t, "/transact", u.transactRequest(productID, discountID, quantity)), &out)
	return out
}

func (u *user) transactions() []proto.Transaction {
	u.t.Helper()
	var out []proto.Transaction
	mustOK(u.t, get(u.t, "/transactions/"+u.id), &out)
	return out
}

type response struct {
	status int
	body   []byte
}

func get(t *testing.T, path string) response {
	t.Helper()
	resp, err := http.Get(serverURL + path)
	if err != nil {
		t.Fatal(err)
	}
	return read(t, resp)
}

func postJSON(t *testing.T, path string, body any) response {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	return postRaw(t, path, raw)
}

// postRaw is for deliberately malformed payloads.
func postRaw(t *testing.T, path string, body []byte) response {
	t.Helper()
	resp, err := http.Post(serverURL+path, "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	return read(t, resp)
}

func read(t *testing.T, resp *http.Response) response {
	t.Helper()
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response{status: resp.StatusCode, body: body}
}

func mustOK(t *testing.T, r response, out any) {
	t.Helper()
	if r.status != http.StatusOK {
		t.Fatalf("status %d, want 200: %s", r.status, r.body)
	}
	if err := json.Unmarshal(r.body, out); err != nil {
		t.Fatalf("respons bukan JSON yang diharapkan: %v\n%s", err, r.body)
	}
}

// The GUI shows Problem.Message as is, so every failure must carry one.
func mustFail(t *testing.T, r response, want int) {
	t.Helper()
	if r.status != want {
		t.Fatalf("status %d, want %d: %s", r.status, want, r.body)
	}
	var p proto.Problem
	if err := json.Unmarshal(r.body, &p); err != nil || p.Message == "" {
		t.Fatalf("galat tanpa pesan: %s", r.body)
	}
}

func assertNear(t *testing.T, what string, got, want float64) {
	t.Helper()
	diff := got - want
	if diff < 0 {
		diff = -diff
	}
	if diff > Tolerance {
		t.Errorf("%s = %.6f, want %.6f (galat %.3g > %g)", what, got, want, diff, Tolerance)
	}
	t.Logf("%s: dekripsi %.10f, acuan %.2f, galat absolut %.3g", what, got, want, diff)
}
