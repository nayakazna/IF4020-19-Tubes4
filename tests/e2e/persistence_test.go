package e2e

import (
	"bytes"
	"encoding/json"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"nkashop/internal/he"
)

// sealed mirrors cmd/client's Sealed for a money value.
type sealed struct {
	Value      float64 `json:"value"`
	Ciphertext []byte  `json:"ciphertext"`
}

type localTransaction struct {
	TransactionID string `json:"transaction_id"`
	Metadata      struct {
		Value struct {
			ProductID  int     `json:"product_id"`
			Quantity   float64 `json:"quantity"`
			DiscountID int     `json:"discount_id"`
		} `json:"value"`
		Ciphertext []byte `json:"ciphertext"`
	} `json:"metadata"`
	Total sealed `json:"total"`
}

// localCall talks to cmd/client and unwraps its {data, wire} envelope.
func localCall(t *testing.T, client *process, method, path string, body any, wantStatus int, out any) []byte {
	t.Helper()
	var reader io.Reader
	if body != nil {
		raw, ok := body.([]byte)
		if !ok {
			raw = mustJSON(t, body)
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, client.url+"/api"+path, reader)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	r := read(t, resp)
	if r.status != wantStatus {
		t.Fatalf("%s %s: status %d, want %d: %s", method, path, r.status, wantStatus, r.body)
	}
	if out != nil {
		var envelope struct {
			Data json.RawMessage `json:"data"`
		}
		if err := json.Unmarshal(r.body, &envelope); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(envelope.Data, out); err != nil {
			t.Fatalf("%s %s: %v\n%s", method, path, err, envelope.Data)
		}
	}
	return r.body
}

// U02: after both programs restart and the device loses its key store, the
// exported key file alone recovers the balance and history.
func TestU02KeyAndSessionPersistence(t *testing.T) {
	dir := t.TempDir()
	dataDir := filepath.Join(dir, "server")
	id := uniqueID("u02")
	cat := loadCatalog(t)

	srv := serverFor(t, dataDir)
	cli := clientFor(t, srv.url, filepath.Join(dir, "device-1"))

	localCall(t, cli, "POST", "/accounts", map[string]string{"user_id": id}, http.StatusOK, nil)
	var bal sealed
	localCall(t, cli, "POST", "/accounts/"+id+"/topup", map[string]float64{"amount": 75000}, http.StatusOK, &bal)
	localCall(t, cli, "POST", "/accounts/"+id+"/transact",
		map[string]any{"product_id": 1, "discount_id": 3, "quantity": 2}, http.StatusOK, nil)
	localCall(t, cli, "POST", "/accounts/"+id+"/topup", map[string]float64{"amount": 1234.5}, http.StatusOK, nil)

	bill := referenceBill(t, cat, 1, 3, 2)
	wantBalance := 75000 - bill + 1234.5

	var before sealed
	localCall(t, cli, "GET", "/accounts/"+id+"/balance", nil, http.StatusOK, &before)
	var historyBefore []localTransaction
	localCall(t, cli, "GET", "/accounts/"+id+"/transactions", nil, http.StatusOK, &historyBefore)
	exported := localCall(t, cli, "GET", "/accounts/"+id+"/keys", nil, http.StatusOK, nil)
	exportPath := filepath.Join(dir, id+"-kunci.json")
	if err := os.WriteFile(exportPath, exported, 0o600); err != nil {
		t.Fatal(err)
	}

	cli.stop()
	srv.stop()

	srv = serverFor(t, dataDir)
	device2 := filepath.Join(dir, "device-2")
	cli = clientFor(t, srv.url, device2)

	t.Run("tanpa kunci saldo tidak bisa dibaca", func(t *testing.T) {
		localCall(t, cli, "GET", "/accounts/"+id+"/balance", nil, http.StatusNotFound, nil)
	})

	keyFile, err := os.ReadFile(exportPath)
	if err != nil {
		t.Fatal(err)
	}
	var account struct {
		HasSecretKey bool `json:"has_secret_key"`
	}
	localCall(t, cli, "POST", "/accounts/"+id+"/keys", keyFile, http.StatusOK, &account)
	if !account.HasSecretKey {
		t.Fatal("impor tidak membawa kunci rahasia")
	}

	t.Run("kunci tidak dibangkitkan ulang", func(t *testing.T) {
		var exportedFile, storedFile he.KeyFile
		stored, err := os.ReadFile(filepath.Join(device2, id+".json"))
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(exported, &exportedFile); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(stored, &storedFile); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(exportedFile.Secret, storedFile.Secret) || !bytes.Equal(exportedFile.Public, storedFile.Public) ||
			!bytes.Equal(exportedFile.Params, storedFile.Params) {
			t.Error("kunci atau parameter di perangkat baru berbeda dari berkas ekspor")
		}
	})

	t.Run("saldo tetap", func(t *testing.T) {
		var after sealed
		localCall(t, cli, "GET", "/accounts/"+id+"/balance", nil, http.StatusOK, &after)
		if !bytes.Equal(after.Ciphertext, before.Ciphertext) {
			t.Error("ciphertext saldo berubah setelah restart")
		}
		assertNear(t, "saldo setelah restart", after.Value, wantBalance)
	})

	t.Run("riwayat tetap", func(t *testing.T) {
		var history []localTransaction
		localCall(t, cli, "GET", "/accounts/"+id+"/transactions", nil, http.StatusOK, &history)
		if len(history) != len(historyBefore) || len(history) != 1 {
			t.Fatalf("%d transaksi setelah restart, sebelumnya %d, want 1", len(history), len(historyBefore))
		}
		got := history[0]
		if got.TransactionID != historyBefore[0].TransactionID {
			t.Errorf("ID transaksi %s, sebelumnya %s", got.TransactionID, historyBefore[0].TransactionID)
		}
		if m := got.Metadata.Value; m.ProductID != 1 || m.Quantity != 2 || m.DiscountID != 3 {
			t.Errorf("metadata %+v, want produk 1, jumlah 2, diskon 3", m)
		}
		if !bytes.Equal(got.Total.Ciphertext, historyBefore[0].Total.Ciphertext) {
			t.Error("ciphertext tagihan berubah setelah restart")
		}
		assertNear(t, "tagihan setelah restart", got.Total.Value, bill)
	})

	t.Run("sesi berlanjut", func(t *testing.T) {
		var after sealed
		localCall(t, cli, "POST", "/accounts/"+id+"/topup", map[string]float64{"amount": 100}, http.StatusOK, &after)
		assertNear(t, "saldo setelah topup pascarestart", after.Value, wantBalance+100)
	})
}

// U03: two accounts with their own keys stay apart, and one account's key
// does not recover the other's values.
func TestU03UserIsolation(t *testing.T) {
	cat := loadCatalog(t)
	a, b := newUser(t, "u03a"), newUser(t, "u03b")
	a.activate()
	b.activate()

	a.topup(40000)
	b.topup(90000)
	aBill := a.transact(1, 1, 3)
	b.transact(2, 2, 1)

	wantA := 40000 - referenceBill(t, cat, 1, 1, 3)
	wantB := 90000 - referenceBill(t, cat, 2, 2, 1)
	aBalance := a.balance().Balance

	t.Run("saldo masing-masing benar", func(t *testing.T) {
		assertNear(t, "saldo A", a.decryptMoney(aBalance), wantA)
		assertNear(t, "saldo B", b.decryptMoney(b.balance().Balance), wantB)
	})

	t.Run("riwayat terpisah", func(t *testing.T) {
		ta, tb := a.transactions(), b.transactions()
		if len(ta) != 1 || len(tb) != 1 {
			t.Fatalf("A punya %d transaksi, B punya %d, want masing-masing 1", len(ta), len(tb))
		}
		if ta[0].ProductID != 1 || tb[0].ProductID != 2 {
			t.Errorf("produk A %d, B %d, want 1 dan 2", ta[0].ProductID, tb[0].ProductID)
		}
	})

	t.Run("transaksi B tidak menyentuh A", func(t *testing.T) {
		b.topup(5000)
		if !bytes.Equal(a.balance().Balance, aBalance) {
			t.Error("saldo A berubah karena aktivitas B")
		}
	})

	// Nothing stops B from fetching A's ciphertexts by ID; the key is what
	// keeps the values private.
	t.Run("kunci B tidak memulihkan nilai A", func(t *testing.T) {
		for _, c := range []struct {
			name string
			raw  []byte
			want float64
		}{
			{"saldo A", aBalance, wantA},
			{"tagihan A", aBill.Total, referenceBill(t, cat, 1, 1, 3)},
		} {
			got := b.decryptMoney(c.raw)
			if math.Abs(got-c.want) <= 1 {
				t.Errorf("%s terbaca dengan kunci B: %.6f, acuan %.2f", c.name, got, c.want)
			}
			t.Logf("%s didekripsi dengan kunci B: %.6g (acuan %.2f)", c.name, got, c.want)
		}
	})

	t.Run("kunci B tidak memulihkan metadata A", func(t *testing.T) {
		rawMeta := a.transactions()[0].Metadata
		if len(rawMeta) == 0 {
			t.Skip("server belum menyimpan metadata transaksi")
		}
		meta, err := b.keys.DecryptVector(rawMeta, 3)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("metadata A didekripsi dengan kunci B: %.6g (acuan [1 3 1])", meta)
		if math.Abs(meta[0]-1) < 0.5 && math.Abs(meta[1]-3) < 0.5 && math.Abs(meta[2]-1) < 0.5 {
			t.Error("metadata A terbaca dengan kunci B")
		}
	})
}
