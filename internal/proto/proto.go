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
	UserID         string `json:"user_id" example:"alice"`
	Params         []byte `json:"params" swaggertype:"string" format:"base64" example:"eyJMb2dOIjox..."`
	PublicKey      []byte `json:"public_key" swaggertype:"string" format:"base64" example:"AgAAAAAAAAA..."`
	RelinKey       []byte `json:"relin_key" swaggertype:"string" format:"base64" example:"AAAAAAAAAAA..."`
	InitialBalance []byte `json:"initial_balance" swaggertype:"string" format:"base64" example:"AXsiUGxhaW50ZXh0..."`
}

// Balance is an account and its encrypted balance.
type Balance struct {
	UserID  string `json:"user_id" example:"alice"`
	Balance []byte `json:"balance" swaggertype:"string" format:"base64" example:"AXsiUGxhaW50ZXh0..."`
}

// Topup asks to add an encrypted amount to the balance.
type Topup struct {
	UserID string `json:"user_id" example:"alice"`
	Amount []byte `json:"amount" swaggertype:"string" format:"base64" example:"AXsiUGxhaW50ZXh0..."`
}

// Transact asks to buy a product.
type Transact struct {
	UserID     string `json:"user_id" example:"alice"`
	ProductID  int    `json:"product_id" example:"1"`
	DiscountID int    `json:"discount_id" example:"3"`
	Quantity   []byte `json:"quantity" swaggertype:"string" format:"base64" example:"AXsiUGxhaW50ZXh0..."`
	// Metadata encrypts the vector [product ID, quantity, discount ID].
	Metadata []byte `json:"metadata" swaggertype:"string" format:"base64" example:"AXsiUGxhaW50ZXh0..."`
}

// TransactResult is the outcome of a purchase.
type TransactResult struct {
	TransactionID string `json:"transaction_id" example:"trx-0001"`
	Total         []byte `json:"total" swaggertype:"string" format:"base64" example:"AXsiUGxhaW50ZXh0..."`
	Balance       []byte `json:"balance" swaggertype:"string" format:"base64" example:"AXsiUGxhaW50ZXh0..."`
}

// Transaction is one history record.
type Transaction struct {
	TransactionID string `json:"transaction_id" example:"trx-0001"`
	ProductID     int    `json:"product_id" example:"1"`
	DiscountID    int    `json:"discount_id" example:"3"`
	Quantity      []byte `json:"quantity" swaggertype:"string" format:"base64" example:"AXsiUGxhaW50ZXh0..."`
	Metadata      []byte `json:"metadata,omitempty" swaggertype:"string" format:"base64" example:"AXsiUGxhaW50ZXh0..."`
	Total         []byte `json:"total" swaggertype:"string" format:"base64" example:"AXsiUGxhaW50ZXh0..."`
}

// Problem is the body of every failed request.
type Problem struct {
	Message string `json:"message" example:"akun bob belum diaktifkan"`
}

// BillLine is one item of a batch: which catalog product and discount fill the
// slot with the same index.
type BillLine struct {
	ProductID  int `json:"product_id" example:"1"`
	DiscountID int `json:"discount_id" example:"3"`
}

// Batch asks for several bills at once. Quantities is a single ciphertext
// whose slot i holds the quantity of Items[i].
type Batch struct {
	UserID     string     `json:"user_id" example:"alice"`
	Items      []BillLine `json:"items"`
	Quantities []byte     `json:"quantities" swaggertype:"string" format:"base64" example:"AXsiUGxhaW50ZXh0..."`
}

// BatchResult carries one ciphertext whose slot i is the bill of item i, for
// i below Count. The remaining slots decrypt to about zero.
type BatchResult struct {
	UserID string `json:"user_id" example:"alice"`
	Count  int    `json:"count" example:"2"`
	Totals []byte `json:"totals" swaggertype:"string" format:"base64" example:"AXsiUGxhaW50ZXh0..."`
}
