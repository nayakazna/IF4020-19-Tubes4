package e2e

import (
	"math"
	"strconv"
	"testing"

	"nkashop/internal/proto"
)

type purchase struct {
	name                  string
	productID, discountID int
	quantity              float64
}

// U05: every discount kind gives the plaintext bill, the balance falls by
// exactly that bill, and GetTransact returns the whole history.
func TestU05TransactAndHistory(t *testing.T) {
	cat := loadCatalog(t)
	u := newUser(t, "u05")
	u.activate()

	const initial = 200000.0
	u.topup(initial)

	purchases := []purchase{
		{"tanpa diskon", 1, 0, 2},
		{"diskon persentase", 2, 1, 3},
		{"potongan tetap", 3, 2, 1},
		{"kombinasi", 1, 3, 4},
		{"kombinasi, kuantitas besar", 2, 3, 10},
	}

	balance := initial
	results := make([]proto.TransactResult, len(purchases))
	for i, p := range purchases {
		bill := referenceBill(t, cat, p.productID, p.discountID, p.quantity)
		balance -= bill

		res := u.transact(p.productID, p.discountID, p.quantity)
		if res.TransactionID == "" {
			t.Fatalf("%s: transaction_id kosong", p.name)
		}
		results[i] = res
		assertNear(t, "tagihan "+p.name, u.decryptMoney(res.Total), bill)
		assertNear(t, "saldo setelah "+p.name, u.decryptMoney(res.Balance), balance)
	}

	assertNear(t, "saldo akhir lewat CheckBalance", u.decryptMoney(u.balance().Balance), balance)

	history := u.transactions()
	if len(history) != len(purchases) {
		t.Fatalf("riwayat berisi %d transaksi, want %d", len(history), len(purchases))
	}
	// GetTransact lists the newest first.
	for i, tx := range history {
		k := len(purchases) - 1 - i
		p, res := purchases[k], results[k]
		label := "riwayat[" + strconv.Itoa(i) + "] " + p.name

		if tx.TransactionID != res.TransactionID {
			t.Errorf("%s: transaction_id %q, want %q", label, tx.TransactionID, res.TransactionID)
		}
		if tx.ProductID != p.productID || tx.DiscountID != p.discountID {
			t.Errorf("%s: produk/diskon %d/%d, want %d/%d", label, tx.ProductID, tx.DiscountID, p.productID, p.discountID)
		}
		assertNear(t, label+" kuantitas", u.decryptMoney(tx.Quantity), p.quantity)
		assertNear(t, label+" tagihan", u.decryptMoney(tx.Total), referenceBill(t, cat, p.productID, p.discountID, p.quantity))
		checkMetadata(t, u, label, tx, p)
	}
}

// checkMetadata applies the client's rule: round each slot to the nearest
// integer and reject a slot that strays more than Tolerance from it.
func checkMetadata(t *testing.T, u *user, label string, tx proto.Transaction, p purchase) {
	t.Helper()
	if len(tx.Metadata) == 0 {
		t.Errorf("%s: metadata kosong", label)
		return
	}
	meta, err := u.keys.DecryptVector(tx.Metadata, 3)
	if err != nil {
		t.Fatalf("%s: metadata: %v", label, err)
	}
	want := []float64{float64(p.productID), p.quantity, float64(p.discountID)}
	for j, name := range []string{"ID produk", "kuantitas", "ID diskon"} {
		rounded := math.Round(meta[j])
		if math.Abs(meta[j]-rounded) > Tolerance || rounded != want[j] {
			t.Errorf("%s: metadata %s = %.6f, want %.0f", label, name, meta[j], want[j])
		}
	}
	t.Logf("%s: metadata terdekripsi %.6f", label, meta)
}

// U06: the server cannot see that the balance is short, so it subtracts the
// bill anyway and the client finds a negative balance after decryption.
func TestU06InsufficientBalance(t *testing.T) {
	cat := loadCatalog(t)
	u := newUser(t, "u06")
	u.activate()

	const initial = 10000.0
	u.topup(initial)

	bill := referenceBill(t, cat, 3, 0, 2) // 30000, above the balance
	if bill <= initial {
		t.Fatalf("tagihan acuan %.2f tidak melebihi saldo %.2f; ubah katalog atau kuantitas", bill, initial)
	}

	res := u.transact(3, 0, 2)
	assertNear(t, "tagihan", u.decryptMoney(res.Total), bill)

	short := initial - bill
	got := u.decryptMoney(res.Balance)
	assertNear(t, "saldo setelah transaksi", got, short)
	if got >= 0 {
		t.Errorf("saldo terdekripsi %.6f, klien seharusnya mendeteksi saldo negatif", got)
	}
	assertNear(t, "saldo negatif lewat CheckBalance", u.decryptMoney(u.balance().Balance), short)

	if history := u.transactions(); len(history) != 1 || history[0].TransactionID != res.TransactionID {
		t.Errorf("riwayat %d transaksi; transaksi saldo kurang harus tetap tercatat", len(history))
	}

	t.Run("topup menutup kekurangan", func(t *testing.T) {
		const more = 25000.0
		assertNear(t, "saldo setelah topup", u.decryptMoney(u.topup(more).Balance), short+more)
	})
}
