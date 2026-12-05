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

type Activate struct {
	UserID         string `json:"user_id"`
	Params         []byte `json:"params"`
	PublicKey      []byte `json:"public_key"`
	RelinKey       []byte `json:"relin_key"`
	InitialBalance []byte `json:"initial_balance"`
}

type Balance struct {
	UserID  string `json:"user_id"`
	Balance []byte `json:"balance"`
}

type Topup struct {
	UserID string `json:"user_id"`
	Amount []byte `json:"amount"`
}

type Transact struct {
	UserID     string `json:"user_id"`
	ProductID  int    `json:"product_id"`
	DiscountID int    `json:"discount_id"`
	Quantity   []byte `json:"quantity"`
	// Metadata encrypts the vector [product ID, quantity, discount ID].
	Metadata []byte `json:"metadata"`
}

type TransactResult struct {
	TransactionID string `json:"transaction_id"`
	Total         []byte `json:"total"`
	Balance       []byte `json:"balance"`
}

type Transaction struct {
	TransactionID string `json:"transaction_id"`
	ProductID     int    `json:"product_id"`
	DiscountID    int    `json:"discount_id"`
	Quantity      []byte `json:"quantity"`
	Metadata      []byte `json:"metadata,omitempty"`
	Total         []byte `json:"total"`
}

type Problem struct {
	Message string `json:"message"`
}

// BillLine is one item of a batch: which catalog product and discount fill the
// slot with the same index.
type BillLine struct {
	ProductID  int `json:"product_id"`
	DiscountID int `json:"discount_id"`
}

// Batch asks for several bills at once. Quantities is a single ciphertext
// whose slot i holds the quantity of Items[i].
type Batch struct {
	UserID     string     `json:"user_id"`
	Items      []BillLine `json:"items"`
	Quantities []byte     `json:"quantities"`
}

// BatchResult carries one ciphertext whose slot i is the bill of item i, for
// i below Count. The remaining slots decrypt to about zero.
type BatchResult struct {
	UserID string `json:"user_id"`
	Count  int    `json:"count"`
	Totals []byte `json:"totals"`
}
