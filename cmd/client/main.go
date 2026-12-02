// Command client is the local service the GUI talks to. It holds each
// account's secret key, encrypts inputs, forwards ciphertexts to the server
// and decrypts what comes back. The API is described in docs/kontrak-gui.md.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/tuneinsight/lattigo/v6/schemes/ckks"

	"nkashop/internal/he"
	"nkashop/internal/proto"
)

type client struct {
	server  string
	keysDir string
	params  ckks.Parameters
	http    *http.Client
}

// Sealed is a decrypted value next to the ciphertext it came from.
type Sealed struct {
	Value      any    `json:"value"`
	Ciphertext []byte `json:"ciphertext"`
	Bytes      int    `json:"bytes"`
}

// Wire is the exchange with the server exactly as sent, for the Bukti view.
type Wire struct {
	Method   string          `json:"method"`
	Path     string          `json:"path"`
	Request  json.RawMessage `json:"request"`
	Response json.RawMessage `json:"response"`
}

type Account struct {
	UserID       string `json:"user_id"`
	HasSecretKey bool   `json:"has_secret_key"`
}

type Metadata struct {
	ProductID  int     `json:"product_id"`
	Quantity   float64 `json:"quantity"`
	DiscountID int     `json:"discount_id"`
}

func main() {
	addr := flag.String("addr", "localhost:8081", "alamat layanan lokal")
	serverURL := flag.String("server", "http://localhost:8080", "alamat server toko")
	keysDir := flag.String("keys", "var/client", "direktori kunci di perangkat ini")
	profiles := flag.String("profiles", "configs/profiles.json", "berkas profil parameter")
	profile := flag.String("profile", "kecil", "profil parameter untuk akun baru")
	webDir := flag.String("web", "web/dist", "hasil build GUI")
	flag.Parse()

	params, err := he.LoadProfile(*profiles, *profile)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.MkdirAll(*keysDir, 0o700); err != nil {
		log.Fatal(err)
	}
	c := &client{server: strings.TrimRight(*serverURL, "/"), keysDir: *keysDir, params: params, http: &http.Client{}}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/catalog", c.catalog)
	mux.HandleFunc("GET /api/accounts", c.accounts)
	mux.HandleFunc("POST /api/accounts", c.activate)
	mux.HandleFunc("GET /api/accounts/{id}/balance", c.balance)
	mux.HandleFunc("POST /api/accounts/{id}/topup", c.topup)
	mux.HandleFunc("POST /api/accounts/{id}/transact", c.transact)
	mux.HandleFunc("GET /api/accounts/{id}/transactions", c.transactions)
	mux.HandleFunc("GET /api/accounts/{id}/keys", c.exportKeys)
	mux.HandleFunc("POST /api/accounts/{id}/keys", c.importKeys)
	mux.Handle("/", http.FileServer(http.Dir(*webDir)))

	log.Printf("layanan lokal di http://%s (profil %s, server %s)", *addr, *profile, c.server)
	log.Fatal(http.ListenAndServe(*addr, mux))
}

func (c *client) catalog(w http.ResponseWriter, r *http.Request) {
	var out json.RawMessage
	wire, err := c.call("GET", "/catalog", nil, &out)
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, out, wire)
}

func (c *client) accounts(w http.ResponseWriter, r *http.Request) {
	entries, err := os.ReadDir(c.keysDir)
	if err != nil {
		fail(w, err)
		return
	}
	list := []Account{}
	for _, e := range entries {
		id, ok := strings.CutSuffix(e.Name(), ".json")
		if !ok || !proto.ValidUserID(id) {
			continue
		}
		f, err := c.keyFile(id)
		if err != nil {
			fail(w, err)
			return
		}
		list = append(list, Account{UserID: id, HasSecretKey: len(f.Secret) > 0})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].UserID < list[j].UserID })
	reply(w, list, nil)
}

func (c *client) activate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UserID string `json:"user_id"`
	}
	if !decode(w, r, &req) {
		return
	}
	if !proto.ValidUserID(req.UserID) {
		fail(w, problem(http.StatusBadRequest, "ID pengguna hanya boleh huruf kecil, angka, - dan _, paling banyak 32 karakter"))
		return
	}
	if _, err := os.Stat(c.keyPath(req.UserID)); err == nil {
		fail(w, problem(http.StatusConflict, fmt.Sprintf("akun %s sudah ada di perangkat ini", req.UserID)))
		return
	}

	keys := he.Generate(c.params)
	file, err := keys.File(req.UserID)
	if err != nil {
		fail(w, err)
		return
	}
	zero, err := keys.Encrypt(0)
	if err != nil {
		fail(w, err)
		return
	}
	body := proto.Activate{UserID: req.UserID, Params: file.Params, PublicKey: file.Public, RelinKey: file.Relin, InitialBalance: zero}
	var out proto.Balance
	wire, err := c.call("POST", "/activate", body, &out)
	if err != nil {
		fail(w, err)
		return
	}
	// Keys are saved only once the server accepted the account, so a failed
	// activation leaves nothing behind on either side.
	if err := c.saveKeyFile(file); err != nil {
		fail(w, err)
		return
	}
	reply(w, Account{UserID: req.UserID, HasSecretKey: true}, wire)
}

func (c *client) balance(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	keys, err := c.keys(id)
	if err != nil {
		fail(w, err)
		return
	}
	var out proto.Balance
	wire, err := c.call("GET", "/balance/"+id, nil, &out)
	if err != nil {
		fail(w, err)
		return
	}
	balance, err := money(keys, out.Balance)
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, balance, wire)
}

func (c *client) topup(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req struct {
		Amount float64 `json:"amount"`
	}
	if !decode(w, r, &req) {
		return
	}
	if req.Amount <= 0 || math.IsInf(req.Amount, 0) {
		fail(w, problem(http.StatusBadRequest, "nominal isi saldo harus lebih dari nol"))
		return
	}
	keys, err := c.keys(id)
	if err != nil {
		fail(w, err)
		return
	}
	amount, err := keys.Encrypt(req.Amount * he.SenPerRupiah)
	if err != nil {
		fail(w, err)
		return
	}
	var out proto.Balance
	wire, err := c.call("POST", "/topup", proto.Topup{UserID: id, Amount: amount}, &out)
	if err != nil {
		fail(w, err)
		return
	}
	balance, err := money(keys, out.Balance)
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, balance, wire)
}

func (c *client) transact(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req struct {
		ProductID  int     `json:"product_id"`
		DiscountID int     `json:"discount_id"`
		Quantity   float64 `json:"quantity"`
	}
	if !decode(w, r, &req) {
		return
	}
	if req.Quantity < 1 || req.Quantity != math.Trunc(req.Quantity) {
		fail(w, problem(http.StatusBadRequest, "jumlah harus bilangan bulat minimal 1"))
		return
	}
	keys, err := c.keys(id)
	if err != nil {
		fail(w, err)
		return
	}
	quantity, err := keys.Encrypt(req.Quantity)
	if err != nil {
		fail(w, err)
		return
	}
	metadata, err := keys.EncryptVector([]float64{float64(req.ProductID), req.Quantity, float64(req.DiscountID)})
	if err != nil {
		fail(w, err)
		return
	}
	body := proto.Transact{
		UserID:     id,
		ProductID:  req.ProductID,
		DiscountID: req.DiscountID,
		Quantity:   quantity,
		Metadata:   metadata,
	}
	var out proto.TransactResult
	wire, err := c.call("POST", "/transact", body, &out)
	if err != nil {
		fail(w, err)
		return
	}
	total, err := money(keys, out.Total)
	if err != nil {
		fail(w, err)
		return
	}
	balance, err := money(keys, out.Balance)
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, map[string]any{"transaction_id": out.TransactionID, "total": total, "balance": balance}, wire)
}

func (c *client) transactions(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	keys, err := c.keys(id)
	if err != nil {
		fail(w, err)
		return
	}
	var out []proto.Transaction
	wire, err := c.call("GET", "/transactions/"+id, nil, &out)
	if err != nil {
		fail(w, err)
		return
	}
	type row struct {
		TransactionID string  `json:"transaction_id"`
		Metadata      *Sealed `json:"metadata"`
		Total         *Sealed `json:"total"`
	}
	rows := []row{}
	for _, t := range out {
		metadata, err := decryptMetadata(keys, t)
		if err != nil {
			fail(w, err)
			return
		}
		total, err := money(keys, t.Total)
		if err != nil {
			fail(w, err)
			return
		}
		rows = append(rows, row{TransactionID: t.TransactionID, Metadata: metadata, Total: total})
	}
	reply(w, rows, wire)
}

func (c *client) exportKeys(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	raw, err := os.ReadFile(c.keyPath(id))
	if err != nil || !proto.ValidUserID(id) {
		fail(w, problem(http.StatusNotFound, fmt.Sprintf("akun %s tidak ada di perangkat ini", id)))
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", id+"-kunci.json"))
	w.Write(raw)
}

func (c *client) importKeys(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var file he.KeyFile
	if !decode(w, r, &file) {
		return
	}
	if file.UserID != id {
		fail(w, problem(http.StatusBadRequest, fmt.Sprintf("berkas ini berisi kunci akun %s, bukan %s", file.UserID, id)))
		return
	}
	if !proto.ValidUserID(id) {
		fail(w, problem(http.StatusBadRequest, "ID pengguna di berkas kunci tidak valid"))
		return
	}
	if _, err := file.Keys(); err != nil {
		fail(w, problem(http.StatusBadRequest, err.Error()))
		return
	}
	if err := c.saveKeyFile(&file); err != nil {
		fail(w, err)
		return
	}
	reply(w, Account{UserID: id, HasSecretKey: len(file.Secret) > 0}, nil)
}

// idTolerance is how far a decrypted ID or quantity may sit from a whole
// number. CKKS error here is around 1e-6, so anything past 0.01 means the
// ciphertext was not produced by this key or was altered.
const idTolerance = 0.01

// decryptMetadata recovers [product ID, quantity, discount ID]. IDs and the
// quantity were encrypted as whole numbers, so they are rounded back.
// Records the server stored before it kept metadata fall back to the
// quantity ciphertext and the plaintext IDs.
func decryptMetadata(keys *he.Keys, t proto.Transaction) (*Sealed, error) {
	if len(t.Metadata) == 0 {
		quantity, err := keys.Decrypt(t.Quantity)
		if err != nil {
			return nil, err
		}
		value := Metadata{ProductID: t.ProductID, Quantity: math.Round(quantity), DiscountID: t.DiscountID}
		return &Sealed{Value: value, Ciphertext: t.Quantity, Bytes: len(t.Quantity)}, nil
	}
	slots, err := keys.DecryptVector(t.Metadata, 3)
	if err != nil {
		return nil, err
	}
	for _, v := range slots {
		if math.Abs(v-math.Round(v)) > idTolerance {
			return nil, fmt.Errorf("metadata %s tidak bisa dipulihkan: %v bukan bilangan bulat", t.TransactionID, v)
		}
	}
	value := Metadata{ProductID: int(math.Round(slots[0])), Quantity: math.Round(slots[1]), DiscountID: int(math.Round(slots[2]))}
	return &Sealed{Value: value, Ciphertext: t.Metadata, Bytes: len(t.Metadata)}, nil
}

// money decrypts a ciphertext in sen and returns it in rupiah.
func money(keys *he.Keys, raw []byte) (*Sealed, error) {
	sen, err := keys.Decrypt(raw)
	if errors.Is(err, he.ErrNoSecret) {
		return nil, problem(http.StatusConflict, err.Error())
	}
	if err != nil {
		return nil, err
	}
	return &Sealed{Value: sen / he.SenPerRupiah, Ciphertext: raw, Bytes: len(raw)}, nil
}

func (c *client) keyPath(id string) string {
	return filepath.Join(c.keysDir, id+".json")
}

func (c *client) keyFile(id string) (*he.KeyFile, error) {
	if !proto.ValidUserID(id) {
		return nil, problem(http.StatusNotFound, "akun tidak dikenal")
	}
	raw, err := os.ReadFile(c.keyPath(id))
	if errors.Is(err, os.ErrNotExist) {
		return nil, problem(http.StatusNotFound, fmt.Sprintf("akun %s tidak ada di perangkat ini", id))
	}
	if err != nil {
		return nil, err
	}
	f := new(he.KeyFile)
	if err := json.Unmarshal(raw, f); err != nil {
		return nil, fmt.Errorf("%s: %w", c.keyPath(id), err)
	}
	return f, nil
}

func (c *client) keys(id string) (*he.Keys, error) {
	f, err := c.keyFile(id)
	if err != nil {
		return nil, err
	}
	return f.Keys()
}

func (c *client) saveKeyFile(f *he.KeyFile) error {
	raw, err := json.Marshal(f)
	if err != nil {
		return err
	}
	tmp := c.keyPath(f.UserID) + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, c.keyPath(f.UserID))
}

// call sends one request to the server and decodes the reply into out. The
// returned Wire holds both bodies verbatim.
func (c *client) call(method, path string, body, out any) (*Wire, error) {
	var request json.RawMessage
	if body != nil {
		var err error
		if request, err = json.Marshal(body); err != nil {
			return nil, err
		}
	}
	req, err := http.NewRequest(method, c.server+path, bytes.NewReader(request))
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, problem(http.StatusBadGateway, "server toko tidak bisa dihubungi di "+c.server)
	}
	defer resp.Body.Close()
	response, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		var p proto.Problem
		if json.Unmarshal(response, &p) != nil || p.Message == "" {
			p.Message = resp.Status
		}
		return nil, problem(resp.StatusCode, "server: "+p.Message)
	}
	if err := json.Unmarshal(response, out); err != nil {
		return nil, fmt.Errorf("balasan server %s %s: %w", method, path, err)
	}
	return &Wire{Method: method, Path: path, Request: request, Response: response}, nil
}

type statusError struct {
	status  int
	message string
}

func (e *statusError) Error() string { return e.message }

func problem(status int, message string) error {
	return &statusError{status, message}
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<20)).Decode(v); err != nil {
		fail(w, problem(http.StatusBadRequest, "isi permintaan bukan JSON yang valid"))
		return false
	}
	return true
}

func reply(w http.ResponseWriter, data any, wire *Wire) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]any{"data": data, "wire": wire}); err != nil {
		log.Print(err)
	}
}

func fail(w http.ResponseWriter, err error) {
	var se *statusError
	if !errors.As(err, &se) {
		log.Print(err)
		se = &statusError{http.StatusInternalServerError, "galat layanan lokal: " + err.Error()}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(se.status)
	json.NewEncoder(w).Encode(proto.Problem{Message: se.message})
}
