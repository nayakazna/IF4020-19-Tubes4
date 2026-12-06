// Package proto holds the JSON bodies exchanged between the client's local
// service and the server. Byte fields travel as standard Base64.
package proto

import "regexp"

var userID = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{0,31}$`)

// ValidUserID reports whether id is safe to use as an account name and a
// file name: lowercase letters, digits, '-' and '_', at most 32 characters.
func ValidUserID(id string) bool {
	return userID.MatchString(id)
}

// Activate opens an account.
type Activate struct {
	// ID akun: huruf kecil, angka, - dan _, 1 sampai 32 karakter.
	UserID string `json:"user_id" example:"alice"`
	// Parameter CKKS publik (ckks.Parameters, serialisasi biner).
	Params []byte `json:"params" swaggertype:"string" format:"base64" example:"eyJMb2dOIjox..."`
	// Kunci publik pk (rlwe.PublicKey).
	PublicKey []byte `json:"public_key" swaggertype:"string" format:"base64" example:"AgAAAAAAAAA..."`
	// Relinearization key rk (rlwe.RelinearizationKey).
	RelinKey []byte `json:"relin_key" swaggertype:"string" format:"base64" example:"AAAAAAAAAAA..."`
	// Enkripsi saldo awal 0 di slot 0 (rlwe.Ciphertext segar).
	InitialBalance []byte `json:"initial_balance" swaggertype:"string" format:"base64" example:"AXsiUGxhaW50ZXh0..."`
}

// Balance is an account and its encrypted balance.
type Balance struct {
	// ID akun.
	UserID string `json:"user_id" example:"alice"`
	// Saldo terenkripsi dalam rupiah di slot 0 (rlwe.Ciphertext).
	Balance []byte `json:"balance" swaggertype:"string" format:"base64" example:"AXsiUGxhaW50ZXh0..."`
}

// Topup asks to add an encrypted amount to the balance.
type Topup struct {
	// ID akun yang sudah aktif.
	UserID string `json:"user_id" example:"alice"`
	// Nominal pengisian terenkripsi dalam rupiah di slot 0 (rlwe.Ciphertext segar).
	Amount []byte `json:"amount" swaggertype:"string" format:"base64" example:"AXsiUGxhaW50ZXh0..."`
}

// Transact asks to buy a product.
type Transact struct {
	// ID akun yang sudah aktif.
	UserID string `json:"user_id" example:"alice"`
	// ID produk pada katalog (terbuka).
	ProductID int `json:"product_id" example:"1"`
	// ID diskon pada katalog; 0 berarti tanpa diskon (terbuka).
	DiscountID int `json:"discount_id" example:"3"`
	// Jumlah barang terenkripsi di slot 0 (rlwe.Ciphertext segar).
	Quantity []byte `json:"quantity" swaggertype:"string" format:"base64" example:"AXsiUGxhaW50ZXh0..."`
	// Vektor [ID produk, jumlah, ID diskon] terenkripsi di slot 0 sampai 2.
	Metadata []byte `json:"metadata" swaggertype:"string" format:"base64" example:"AXsiUGxhaW50ZXh0..."`
}

// TransactResult is the outcome of a purchase.
type TransactResult struct {
	// ID transaksi baru (terbuka).
	TransactionID string `json:"transaction_id" example:"trx-0001"`
	// Tagihan terenkripsi di slot 0, dua level di bawah ciphertext segar.
	Total []byte `json:"total" swaggertype:"string" format:"base64" example:"AXsiUGxhaW50ZXh0..."`
	// Saldo setelah dikurangi tagihan, terenkripsi di slot 0.
	Balance []byte `json:"balance" swaggertype:"string" format:"base64" example:"AXsiUGxhaW50ZXh0..."`
}

// Transaction is one history record.
type Transaction struct {
	// ID transaksi.
	TransactionID string `json:"transaction_id" example:"trx-0001"`
	// ID produk pada katalog.
	ProductID int `json:"product_id" example:"1"`
	// ID diskon pada katalog.
	DiscountID int `json:"discount_id" example:"3"`
	// Jumlah barang terenkripsi, sama dengan yang dikirim saat Transact.
	Quantity []byte `json:"quantity" swaggertype:"string" format:"base64" example:"AXsiUGxhaW50ZXh0..."`
	// Vektor [ID produk, jumlah, ID diskon] terenkripsi.
	Metadata []byte `json:"metadata,omitempty" swaggertype:"string" format:"base64" example:"AXsiUGxhaW50ZXh0..."`
	// Tagihan terenkripsi di slot 0.
	Total []byte `json:"total" swaggertype:"string" format:"base64" example:"AXsiUGxhaW50ZXh0..."`
}

// Problem is the body of every failed request.
type Problem struct {
	// Penjelasan galat untuk manusia.
	Message string `json:"message" example:"akun bob belum diaktifkan"`
}

// BillLine is one item of a batch: which catalog product and discount fill the
// slot with the same index.
type BillLine struct {
	// ID produk pada katalog untuk slot ini.
	ProductID int `json:"product_id" example:"1"`
	// ID diskon pada katalog untuk slot ini.
	DiscountID int `json:"discount_id" example:"3"`
}

// Batch asks for several bills at once. Quantities is a single ciphertext
// whose slot i holds the quantity of Items[i].
type Batch struct {
	// ID akun yang sudah aktif.
	UserID string `json:"user_id" example:"alice"`
	// Item ke-i mengisi slot ke-i; 1 sampai jumlah slot item.
	Items []BillLine `json:"items"`
	// Satu ciphertext: slot ke-i berisi jumlah untuk items[i], slot sisa nol.
	Quantities []byte `json:"quantities" swaggertype:"string" format:"base64" example:"AXsiUGxhaW50ZXh0..."`
}

// BatchResult carries one ciphertext whose slot i is the bill of item i, for
// i below Count. The remaining slots decrypt to about zero.
type BatchResult struct {
	// ID akun.
	UserID string `json:"user_id" example:"alice"`
	// Jumlah item; slot 0 sampai count-1 pada totals berisi tagihan.
	Count int `json:"count" example:"2"`
	// Satu ciphertext: slot ke-i berisi tagihan items[i].
	Totals []byte `json:"totals" swaggertype:"string" format:"base64" example:"AXsiUGxhaW50ZXh0..."`
}
