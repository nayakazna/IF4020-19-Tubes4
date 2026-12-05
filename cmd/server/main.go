// Command server is the shop server. It stores balances and transactions as
// CKKS ciphertexts and computes bills on them without any secret key.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"

	"nkashop/internal/catalog"
	"nkashop/internal/he"
	"nkashop/internal/proto"
)

// Activate carries a relinearization key of a few MB at LogN 14.
const maxBody = 32 << 20

type server struct {
	catalog *catalog.Catalog
	store   *store
}

func main() {
	addr := flag.String("addr", "localhost:8080", "alamat server")
	dataDir := flag.String("data", "var/server", "direktori data server")
	catalogPath := flag.String("catalog", "data/catalog.json", "berkas katalog")
	flag.Parse()

	c, err := catalog.Load(*catalogPath)
	if err != nil {
		log.Fatal(err)
	}
	st, err := openStore(*dataDir)
	if err != nil {
		log.Fatal(err)
	}
	s := &server{catalog: c, store: st}

	log.Printf("server di http://%s, data di %s", *addr, *dataDir)
	log.Fatal(http.ListenAndServe(*addr, s.routes()))
}

func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /catalog", s.getCatalog)
	mux.HandleFunc("POST /activate", s.activate)
	mux.HandleFunc("GET /balance/{id}", s.balance)
	mux.HandleFunc("POST /topup", s.topup)
	mux.HandleFunc("POST /transact", s.transact)
	mux.HandleFunc("GET /transactions/{id}", s.transactions)
	mux.HandleFunc("POST /transact/batch", s.batch)
	return mux
}

func (s *server) getCatalog(w http.ResponseWriter, r *http.Request) {
	reply(w, s.catalog)
}

func (s *server) activate(w http.ResponseWriter, r *http.Request) {
	var req proto.Activate
	if !decode(w, r, &req) {
		return
	}
	if !proto.ValidUserID(req.UserID) {
		fail(w, http.StatusBadRequest, "ID pengguna hanya boleh huruf kecil, angka, - dan _, paling banyak 32 karakter")
		return
	}
	params, err := he.ParseParams(req.Params)
	if err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := he.CheckParams(params); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	if _, err := he.ParsePublicKey(params, req.PublicKey); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	if _, err := he.ParseRelinKey(params, req.RelinKey); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	if _, err := he.ParseCiphertext(params, req.InitialBalance); err != nil {
		fail(w, http.StatusBadRequest, "saldo awal: "+err.Error())
		return
	}
	err = s.store.create(&account{UserID: req.UserID, Params: req.Params, Balance: req.InitialBalance}, req.PublicKey, req.RelinKey)
	if errors.Is(err, errExists) {
		fail(w, http.StatusConflict, fmt.Sprintf("akun %s sudah aktif", req.UserID))
		return
	}
	if err != nil {
		internal(w, err)
		return
	}
	reply(w, proto.Balance{UserID: req.UserID, Balance: req.InitialBalance})
}

func (s *server) balance(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	out, err := s.store.view(id, func(a *account) any {
		return proto.Balance{UserID: id, Balance: a.Balance}
	})
	s.respond(w, id, out, err)
}

func (s *server) topup(w http.ResponseWriter, r *http.Request) {
	var req proto.Topup
	if !decode(w, r, &req) {
		return
	}
	out, err := s.store.update(req.UserID, func(a *account) (any, error) {
		amount, err := he.ParseCiphertext(a.params, req.Amount)
		if err != nil {
			return nil, badRequest("nominal: " + err.Error())
		}
		balance, err := he.ParseBalance(a.params, a.Balance)
		if err != nil {
			return nil, err
		}
		sum, err := he.Add(a.params, balance, amount)
		if err != nil {
			return nil, err
		}
		if a.Balance, err = sum.MarshalBinary(); err != nil {
			return nil, err
		}
		return proto.Balance{UserID: req.UserID, Balance: a.Balance}, nil
	})
	s.respond(w, req.UserID, out, err)
}

func (s *server) transact(w http.ResponseWriter, r *http.Request) {
	var req proto.Transact
	if !decode(w, r, &req) {
		return
	}
	product, discount, err := s.lookup(req.ProductID, req.DiscountID)
	if err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	out, err := s.store.update(req.UserID, func(a *account) (any, error) {
		quantity, err := he.ParseCiphertext(a.params, req.Quantity)
		if err != nil {
			return nil, badRequest("kuantitas: " + err.Error())
		}
		// The metadata is only stored; checking it here keeps a broken
		// record out of the history.
		if _, err := he.ParseCiphertext(a.params, req.Metadata); err != nil {
			return nil, badRequest("metadata: " + err.Error())
		}
		balance, err := he.ParseBalance(a.params, a.Balance)
		if err != nil {
			return nil, err
		}
		pk, rlk, err := s.store.keys(a)
		if err != nil {
			return nil, err
		}
		// The server cannot compare encrypted numbers, so it never checks
		// whether the balance covers the bill. The client warns after decrypting.
		total, err := he.Bill(a.params, pk, rlk, quantity,
			[]float64{float64(product.Price)}, []float64{discount.Keep()}, []float64{float64(discount.FixedCut)})
		if err != nil {
			return nil, err
		}
		rest, err := he.Sub(a.params, balance, total)
		if err != nil {
			return nil, err
		}
		totalRaw, err := total.MarshalBinary()
		if err != nil {
			return nil, err
		}
		if a.Balance, err = rest.MarshalBinary(); err != nil {
			return nil, err
		}
		id := fmt.Sprintf("trx-%04d", len(a.Transactions)+1)
		a.Transactions = append(a.Transactions, proto.Transaction{
			TransactionID: id,
			ProductID:     product.ID,
			DiscountID:    discount.ID,
			Quantity:      req.Quantity,
			Metadata:      req.Metadata,
			Total:         totalRaw,
		})
		return proto.TransactResult{TransactionID: id, Total: totalRaw, Balance: a.Balance}, nil
	})
	s.respond(w, req.UserID, out, err)
}

// lookup finds the catalog entries a purchase names.
func (s *server) lookup(productID, discountID int) (catalog.Product, catalog.Discount, error) {
	product, ok := s.catalog.Product(productID)
	if !ok {
		return product, catalog.Discount{}, fmt.Errorf("produk %d tidak ada di katalog", productID)
	}
	discount, ok := s.catalog.Discount(discountID)
	if !ok {
		return product, discount, fmt.Errorf("diskon %d tidak ada di katalog", discountID)
	}
	return product, discount, nil
}

func (s *server) transactions(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	out, err := s.store.view(id, func(a *account) any {
		newest := make([]proto.Transaction, len(a.Transactions))
		for i, t := range a.Transactions {
			newest[len(a.Transactions)-1-i] = t
		}
		return newest
	})
	s.respond(w, id, out, err)
}

type badRequest string

func (b badRequest) Error() string { return string(b) }

func (s *server) respond(w http.ResponseWriter, id string, out any, err error) {
	var bad badRequest
	switch {
	case err == nil:
		reply(w, out)
	case errors.Is(err, errNotFound):
		fail(w, http.StatusNotFound, fmt.Sprintf("akun %s belum diaktifkan", id))
	case errors.As(err, &bad):
		fail(w, http.StatusBadRequest, bad.Error())
	default:
		internal(w, err)
	}
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(v); err != nil {
		fail(w, http.StatusBadRequest, "isi permintaan bukan JSON yang valid")
		return false
	}
	return true
}

func reply(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Print(err)
	}
}

func fail(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(proto.Problem{Message: message})
}

func internal(w http.ResponseWriter, err error) {
	log.Print(err)
	fail(w, http.StatusInternalServerError, "galat server")
}
