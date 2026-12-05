// Command bench measures both CKKS profiles for the report: key generation,
// client cryptography, server evaluation, end-to-end latency, artifact sizes,
// and the numeric error of five transaction sequences.
//
// Run it from the repository root:
//
//	go run ./tests/bench                 # both profiles, results in bench-results/
//	go run ./tests/bench -profile kecil  # one profile
//
// It builds and starts its own server on a free port with a throwaway data
// directory. Timings read a monotonic clock: QueryPerformanceCounter on
// Windows, where Go's own clock ticks only every millisecond or so, and
// time.Now/time.Since elsewhere. Each metric runs 5 warm-up rounds, then 30
// measured rounds.
package main

import (
	"bytes"
	"encoding/base64"
	"encoding/csv"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"math"
	"math/big"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/tuneinsight/lattigo/v6/core/rlwe"
	"github.com/tuneinsight/lattigo/v6/schemes/ckks"

	"nkashop/internal/catalog"
	"nkashop/internal/he"
	"nkashop/internal/proto"
)

var (
	profilesPath = flag.String("profiles", "configs/profiles.json", "berkas profil CKKS")
	catalogPath  = flag.String("catalog", "data/catalog.json", "berkas katalog")
	outDir       = flag.String("out", "bench-results", "direktori keluaran CSV")
	only         = flag.String("profile", "kecil,besar", "profil yang diukur, dipisah koma")
	warmup       = flag.Int("warmup", 5, "putaran pemanasan per metrik")
	runs         = flag.Int("runs", 30, "putaran yang diukur per metrik")
)

func main() {
	flag.Parse()
	log.SetFlags(0)
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cat, err := catalog.Load(*catalogPath)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		return err
	}
	srv, err := startServer()
	if err != nil {
		return err
	}
	defer srv.stop()

	var timings, sizes, sequences, simdRows [][]string
	var summaries []summary
	for _, name := range strings.Split(*only, ",") {
		name = strings.TrimSpace(name)
		literal, params, err := loadProfile(name)
		if err != nil {
			return err
		}
		log.Printf("== profil %s: LogN %d, %d slot, level maksimum %d", name, params.LogN(), params.MaxSlots(), params.MaxLevel())
		b := &bench{profile: name, literal: literal, params: params, cat: cat, api: srv.url}

		if err := b.measureAll(); err != nil {
			return fmt.Errorf("profil %s: %w", name, err)
		}
		for _, m := range b.metrics {
			for i, d := range m.samples {
				timings = append(timings, []string{name, m.name, strconv.Itoa(i + 1), strconv.FormatInt(d.Nanoseconds(), 10)})
			}
			summaries = append(summaries, summarize(name, m))
		}

		rows, err := b.sizes()
		if err != nil {
			return fmt.Errorf("profil %s: ukuran: %w", name, err)
		}
		sizes = append(sizes, rows...)

		rows, err = b.sequences()
		if err != nil {
			return fmt.Errorf("profil %s: rangkaian: %w", name, err)
		}
		sequences = append(sequences, rows...)
		simdRows = append(simdRows, b.simdRows...)
	}

	summaryRows := make([][]string, len(summaries))
	for i, s := range summaries {
		summaryRows[i] = s.row()
	}
	files := []struct {
		name   string
		header []string
		rows   [][]string
	}{
		{"timings.csv", []string{"profile", "metric", "run", "ns"}, timings},
		{"summary.csv", []string{"profile", "metric", "covers", "n", "median_ms", "p95_ms", "min_ms", "max_ms"}, summaryRows},
		{"sizes.csv", []string{"profile", "artifact", "binary_bytes", "base64_bytes", "binary_kib", "base64_kib"}, sizes},
		{"simd.csv", []string{"profile", "bills", "mode", "server_median_ms", "e2e_median_ms", "ciphertext_kib", "max_abs_error"}, simdRows},
		{"sequences.csv", []string{"profile", "sequence", "step", "operation", "value", "decrypted", "reference", "abs_error", "rel_error"}, sequences},
	}
	for _, f := range files {
		if err := writeCSV(filepath.Join(*outDir, f.name), f.header, f.rows); err != nil {
			return err
		}
	}
	if err := os.WriteFile(filepath.Join(*outDir, "environment.txt"), []byte(environment()), 0o644); err != nil {
		return err
	}

	printSummary(summaries, sizes, sequences)
	log.Printf("hasil di %s", *outDir)
	return nil
}

func loadProfile(name string) (ckks.ParametersLiteral, ckks.Parameters, error) {
	raw, err := os.ReadFile(*profilesPath)
	if err != nil {
		return ckks.ParametersLiteral{}, ckks.Parameters{}, err
	}
	var all map[string]ckks.ParametersLiteral
	if err := json.Unmarshal(raw, &all); err != nil {
		return ckks.ParametersLiteral{}, ckks.Parameters{}, err
	}
	literal, ok := all[name]
	if !ok {
		return ckks.ParametersLiteral{}, ckks.Parameters{}, fmt.Errorf("profil %q tidak ada di %s", name, *profilesPath)
	}
	params, err := ckks.NewParametersFromLiteral(literal)
	return literal, params, err
}

// ---------------------------------------------------------------------------
// Timing

type metric struct {
	name    string
	covers  string
	samples []time.Duration
}

type bench struct {
	profile  string
	literal  ckks.ParametersLiteral
	params   ckks.Parameters
	cat      *catalog.Catalog
	api      string
	keys     *he.Keys
	metrics  []metric
	users    int
	simdRows [][]string
}

// measure times op after prepare, which builds fresh inputs outside the
// timed region. The first *warmup rounds are discarded.
func (b *bench) measure(name, covers string, prepare func() (func() error, error)) error {
	samples := make([]time.Duration, 0, *runs)
	for i := range *warmup + *runs {
		op, err := prepare()
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		runtime.GC()
		start := now()
		err = op()
		elapsed := since(start)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		if i >= *warmup {
			samples = append(samples, elapsed)
		}
	}
	b.metrics = append(b.metrics, metric{name, covers, samples})
	log.Printf("   %-32s median %s", name, median(samples))
	return nil
}

func same(op func() error) func() (func() error, error) {
	return func() (func() error, error) { return op, nil }
}

func (b *bench) measureAll() error {
	params := b.params

	// Key generation, on the client.
	if err := b.measure("keygen_params", "ckks.NewParametersFromLiteral", same(func() error {
		_, err := ckks.NewParametersFromLiteral(b.literal)
		return err
	})); err != nil {
		return err
	}
	if err := b.measure("keygen_sk_pk", "kunci rahasia dan kunci publik", same(func() error {
		rlwe.NewKeyGenerator(params).GenKeyPairNew()
		return nil
	})); err != nil {
		return err
	}
	sk := rlwe.NewKeyGenerator(params).GenSecretKeyNew()
	if err := b.measure("keygen_rlk", "relinearization key dari kunci rahasia", same(func() error {
		rlwe.NewKeyGenerator(params).GenRelinearizationKeyNew(sk)
		return nil
	})); err != nil {
		return err
	}
	if err := b.measure("keygen_total", "parameter, sk, pk, rlk (he.Generate)", same(func() error {
		p, err := ckks.NewParametersFromLiteral(b.literal)
		if err != nil {
			return err
		}
		he.Generate(p)
		return nil
	})); err != nil {
		return err
	}
	b.keys = he.Generate(params)
	k := b.keys

	// Client cryptography, no network.
	if err := b.measure("client_encrypt_amount", "encode, enkripsi, serialisasi satu nilai uang atau kuantitas", same(func() error {
		_, err := k.Encrypt(12345.67)
		return err
	})); err != nil {
		return err
	}
	if err := b.measure("client_encrypt_metadata", "encode, enkripsi, serialisasi vektor [produk, kuantitas, diskon]", same(func() error {
		_, err := k.EncryptVector([]float64{1, 2, 3})
		return err
	})); err != nil {
		return err
	}
	balance, bill, err := b.transactedBalance()
	if err != nil {
		return err
	}
	balanceRaw, _ := balance.MarshalBinary()
	if err := b.measure("client_decrypt_amount", "deserialisasi, dekripsi, decode saldo level L-2", same(func() error {
		_, err := k.Decrypt(balanceRaw)
		return err
	})); err != nil {
		return err
	}
	metaRaw, _ := k.EncryptVector([]float64{1, 2, 3})
	if err := b.measure("client_decrypt_metadata", "deserialisasi, dekripsi, decode vektor metadata", same(func() error {
		_, err := k.DecryptVector(metaRaw, 3)
		return err
	})); err != nil {
		return err
	}

	// Server evaluation, in process: no HTTP, no file access.
	if err := b.serverMetrics(balance, bill); err != nil {
		return err
	}

	// End to end through HTTP and the server's storage.
	if err := b.endToEnd(); err != nil {
		return err
	}
	return b.simd()
}

// transactedBalance returns a balance after one purchase (level L-2), the
// state most balances are in, and that purchase's bill.
func (b *bench) transactedBalance() (balance, bill *rlwe.Ciphertext, err error) {
	params, k := b.params, b.keys
	start, err := encryptCt(k, 1_000_000)
	if err != nil {
		return nil, nil, err
	}
	q, err := encryptCt(k, 2)
	if err != nil {
		return nil, nil, err
	}
	bill, err = he.Bill(params, k.Public, k.Relin, q, []float64{12500}, []float64{0.9}, []float64{500})
	if err != nil {
		return nil, nil, err
	}
	balance, err = he.Sub(params, start, bill)
	return balance, bill, err
}

func encryptCt(k *he.Keys, v float64) (*rlwe.Ciphertext, error) {
	raw, err := k.Encrypt(v)
	if err != nil {
		return nil, err
	}
	return he.ParseCiphertext(k.Params, raw)
}

func (b *bench) serverMetrics(balance, bill *rlwe.Ciphertext) error {
	params, k := b.params, b.keys
	eval := ckks.NewEvaluator(params, rlwe.NewMemEvaluationKeySet(k.Relin))
	price, keep, cut := []float64{12500}, []float64{0.9}, []float64{500}

	amountRaw, err := k.Encrypt(50000)
	if err != nil {
		return err
	}
	amount, err := he.ParseCiphertext(params, amountRaw)
	if err != nil {
		return err
	}
	quantity, err := encryptCt(k, 2)
	if err != nil {
		return err
	}
	ops, err := he.EncryptOperands(params, k.Public, price, keep, cut)
	if err != nil {
		return err
	}

	steps := []struct {
		name, covers string
		prepare      func() (func() error, error)
	}{
		{"server_parse_ciphertext", "validasi dan deserialisasi ciphertext kiriman klien", same(func() error {
			_, err := he.ParseCiphertext(params, amountRaw)
			return err
		})},
		{"server_topup_add", "Topup: Add saldo L-2 dengan nominal segar (termasuk modulus switching)", same(func() error {
			_, err := he.Add(params, balance, amount)
			return err
		})},
		{"server_encrypt_operands", "Transact: enkripsi harga, 1-d, k dengan pk pengguna", same(func() error {
			_, err := he.EncryptOperands(params, k.Public, price, keep, cut)
			return err
		})},
		{"server_mul", "Transact: Mult ciphertext x ciphertext (q x harga), tanpa relinearization", same(func() error {
			_, err := eval.MulNew(quantity, ops.Price)
			return err
		})},
		{"server_relinearize", "Transact: relinearization hasil Mult derajat 2", func() (func() error, error) {
			product, err := eval.MulNew(quantity, ops.Price)
			if err != nil {
				return nil, err
			}
			return func() error { _, err := eval.RelinearizeNew(product); return err }, nil
		}},
		{"server_rescale", "Transact: rescaling satu level", func() (func() error, error) {
			product, err := eval.MulRelinNew(quantity, ops.Price)
			if err != nil {
				return nil, err
			}
			out := product.CopyNew()
			return func() error { return eval.Rescale(product, out) }, nil
		}},
		{"server_transact_sub", "Transact: Sub saldo dengan tagihan", same(func() error {
			_, err := he.Sub(params, balance, bill)
			return err
		})},
		{"server_bill_evaluate", "Transact: 2x (Mult, relinearization, rescaling) lalu Sub k, operan sudah terenkripsi", same(func() error {
			_, err := he.Evaluate(params, k.Relin, quantity, ops)
			return err
		})},
		{"server_transact_total", "Transact lengkap: enkripsi operan, tagihan, Sub saldo, serialisasi", same(func() error {
			total, err := he.Bill(params, k.Public, k.Relin, quantity, price, keep, cut)
			if err != nil {
				return err
			}
			rest, err := he.Sub(params, balance, total)
			if err != nil {
				return err
			}
			if _, err := total.MarshalBinary(); err != nil {
				return err
			}
			_, err = rest.MarshalBinary()
			return err
		})},
	}
	for _, s := range steps {
		if err := b.measure(s.name, s.covers, s.prepare); err != nil {
			return err
		}
	}

	// SIMD: one ciphertext holds a bill per slot.
	n := params.MaxSlots()
	prices, keeps, cuts, qs := b.batchLines(n)
	quantities, err := k.EncryptVector(qs)
	if err != nil {
		return err
	}
	qct, err := he.ParseCiphertext(params, quantities)
	if err != nil {
		return err
	}
	return b.measure("server_batch_full", fmt.Sprintf("SIMD: %d tagihan dalam satu ciphertext (he.Bill)", n), same(func() error {
		_, err := he.Bill(params, k.Public, k.Relin, qct, prices, keeps, cuts)
		return err
	}))
}

// batchLines cycles through every product and discount.
func (b *bench) batchLines(n int) (prices, keeps, cuts, quantities []float64) {
	for i := range n {
		p := b.cat.Products[i%len(b.cat.Products)]
		d := b.cat.Discounts[i%len(b.cat.Discounts)]
		prices = append(prices, float64(p.Price))
		keeps = append(keeps, d.Keep())
		cuts = append(cuts, float64(d.FixedCut))
		quantities = append(quantities, float64(i%5+1))
	}
	return
}

func (b *bench) endToEnd() error {
	k := b.keys
	topupUser, err := b.activate()
	if err != nil {
		return err
	}
	if err := b.measure("e2e_topup", "enkripsi, POST /topup, penyimpanan, dekripsi saldo", same(func() error {
		amount, err := k.Encrypt(10000)
		if err != nil {
			return err
		}
		var out proto.Balance
		if err := b.post("/topup", proto.Topup{UserID: topupUser, Amount: amount}, &out); err != nil {
			return err
		}
		_, err = k.Decrypt(out.Balance)
		return err
	})); err != nil {
		return err
	}

	// A fresh account per round keeps the stored history, and so the file the
	// server rewrites, the same size in every round.
	if err := b.measure("e2e_transact", "enkripsi kuantitas dan metadata, POST /transact, penyimpanan, dekripsi tagihan dan saldo", func() (func() error, error) {
		user, err := b.activate()
		if err != nil {
			return nil, err
		}
		return func() error {
			q, err := k.Encrypt(2)
			if err != nil {
				return err
			}
			meta, err := k.EncryptVector([]float64{1, 2, 3})
			if err != nil {
				return err
			}
			var out proto.TransactResult
			if err := b.post("/transact", proto.Transact{UserID: user, ProductID: 1, DiscountID: 3, Quantity: q, Metadata: meta}, &out); err != nil {
				return err
			}
			if _, err := k.Decrypt(out.Total); err != nil {
				return err
			}
			_, err = k.Decrypt(out.Balance)
			return err
		}, nil
	}); err != nil {
		return err
	}

	n := b.params.MaxSlots()
	_, _, _, qs := b.batchLines(n)
	items := make([]proto.BillLine, n)
	for i := range items {
		items[i] = proto.BillLine{
			ProductID:  b.cat.Products[i%len(b.cat.Products)].ID,
			DiscountID: b.cat.Discounts[i%len(b.cat.Discounts)].ID,
		}
	}
	return b.measure("e2e_batch_full", fmt.Sprintf("SIMD: enkripsi %d kuantitas, POST /transact/batch, dekripsi semua tagihan", n), same(func() error {
		quantities, err := k.EncryptVector(qs)
		if err != nil {
			return err
		}
		var out proto.BatchResult
		if err := b.post("/transact/batch", proto.Batch{UserID: topupUser, Items: items, Quantities: quantities}, &out); err != nil {
			return err
		}
		_, err = k.DecryptVector(out.Totals, out.Count)
		return err
	}))
}

// ---------------------------------------------------------------------------
// HTTP

func (b *bench) activate() (string, error) {
	b.users++
	id := fmt.Sprintf("bench-%s-%d-%d", b.profile, time.Now().UnixMilli()%1e7, b.users)
	f, err := b.keys.File(id)
	if err != nil {
		return "", err
	}
	zero, err := b.keys.Encrypt(0)
	if err != nil {
		return "", err
	}
	req := proto.Activate{UserID: id, Params: f.Params, PublicKey: f.Public, RelinKey: f.Relin, InitialBalance: zero}
	return id, b.post("/activate", req, &proto.Balance{})
}

func (b *bench) post(path string, body, out any) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	resp, err := http.Post(b.api+path, "application/json", bytes.NewReader(raw))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	reply, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s: status %d: %s", path, resp.StatusCode, reply)
	}
	return json.Unmarshal(reply, out)
}

type server struct {
	url string
	cmd *exec.Cmd
	dir string
}

func startServer() (*server, error) {
	dir, err := os.MkdirTemp("", "nkashop-bench-")
	if err != nil {
		return nil, err
	}
	bin := filepath.Join(dir, "server")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	if out, err := exec.Command("go", "build", "-o", bin, "./cmd/server").CombinedOutput(); err != nil {
		os.RemoveAll(dir)
		return nil, fmt.Errorf("build server: %v\n%s", err, out)
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		os.RemoveAll(dir)
		return nil, err
	}
	addr := l.Addr().String()
	l.Close()

	s := &server{url: "http://" + addr, dir: dir}
	s.cmd = exec.Command(bin, "-addr", addr, "-data", filepath.Join(dir, "data"), "-catalog", *catalogPath)
	logFile, err := os.Create(filepath.Join(dir, "server.log"))
	if err != nil {
		os.RemoveAll(dir)
		return nil, err
	}
	s.cmd.Stdout, s.cmd.Stderr = logFile, logFile
	if err := s.cmd.Start(); err != nil {
		os.RemoveAll(dir)
		return nil, err
	}
	for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); time.Sleep(100 * time.Millisecond) {
		if resp, err := http.Get(s.url + "/catalog"); err == nil {
			resp.Body.Close()
			return s, nil
		}
	}
	s.stop()
	return nil, errors.New("server tidak menjawab dalam 15 detik")
}

func (s *server) stop() {
	s.cmd.Process.Kill()
	s.cmd.Wait()
	os.RemoveAll(s.dir)
}

// ---------------------------------------------------------------------------
// Statistics

type summary struct {
	profile, name, covers string
	n                     int
	median, p95, min, max time.Duration
}

func summarize(profile string, m metric) summary {
	sorted := slices.Clone(m.samples)
	slices.Sort(sorted)
	return summary{
		profile: profile, name: m.name, covers: m.covers, n: len(sorted),
		median: median(sorted), p95: nearestRank(sorted, 0.95),
		min: sorted[0], max: sorted[len(sorted)-1],
	}
}

// median of an even count is the mean of the two middle values.
func median(samples []time.Duration) time.Duration {
	s := slices.Clone(samples)
	slices.Sort(s)
	n := len(s)
	if n%2 == 1 {
		return s[n/2]
	}
	return (s[n/2-1] + s[n/2]) / 2
}

// nearestRank takes the value at position ⌈p·n⌉, counting from 1, of the
// sorted samples. For n = 30 and p = 0.95 that is the 29th value.
func nearestRank(sorted []time.Duration, p float64) time.Duration {
	rank := int(math.Ceil(p * float64(len(sorted))))
	return sorted[max(rank, 1)-1]
}

func ms(d time.Duration) string {
	return strconv.FormatFloat(float64(d.Nanoseconds())/1e6, 'f', 3, 64)
}

func (s summary) row() []string {
	return []string{s.profile, s.name, s.covers, strconv.Itoa(s.n), ms(s.median), ms(s.p95), ms(s.min), ms(s.max)}
}

// ---------------------------------------------------------------------------
// Artifact sizes

func (b *bench) sizes() ([][]string, error) {
	k := b.keys
	f, err := k.File("ukuran")
	if err != nil {
		return nil, err
	}
	keyFile, err := json.Marshal(f)
	if err != nil {
		return nil, err
	}
	fresh, err := k.Encrypt(12345.67)
	if err != nil {
		return nil, err
	}
	meta, err := k.EncryptVector([]float64{1, 2, 3})
	if err != nil {
		return nil, err
	}
	balance, bill, err := b.transactedBalance()
	if err != nil {
		return nil, err
	}
	balanceRaw, err := balance.MarshalBinary()
	if err != nil {
		return nil, err
	}
	billRaw, err := bill.MarshalBinary()
	if err != nil {
		return nil, err
	}

	artifacts := []struct {
		name string
		raw  []byte
	}{
		{"parameter", f.Params},
		{"secret_key", f.Secret},
		{"public_key", f.Public},
		{"relin_key", f.Relin},
		{"ciphertext_saldo_awal (level L)", fresh},
		{"ciphertext_nominal_topup (level L)", fresh},
		{"ciphertext_kuantitas (level L)", fresh},
		{"ciphertext_metadata (level L)", meta},
		{fmt.Sprintf("ciphertext_tagihan (level %d)", bill.Level()), billRaw},
		{fmt.Sprintf("ciphertext_saldo_setelah_transaksi (level %d)", balance.Level()), balanceRaw},
	}
	rows := make([][]string, 0, len(artifacts)+1)
	for _, a := range artifacts {
		rows = append(rows, sizeRow(b.profile, a.name, len(a.raw), base64.StdEncoding.EncodedLen(len(a.raw))))
	}
	// The export file is JSON, so its fields are already Base64.
	rows = append(rows, sizeRow(b.profile, "berkas_ekspor_kunci (JSON)", len(keyFile), len(keyFile)))
	return rows, nil
}

func sizeRow(profile, name string, binary, b64 int) []string {
	kib := func(n int) string { return strconv.FormatFloat(float64(n)/1024, 'f', 2, 64) }
	return []string{profile, name, strconv.Itoa(binary), strconv.Itoa(b64), kib(binary), kib(b64)}
}

// ---------------------------------------------------------------------------
// Transaction sequences

type step struct {
	topup             string // decimal rupiah; empty for a purchase
	product, discount int
	quantity          int
}

func topup(amount string) step { return step{topup: amount} }
func buy(product, discount, quantity int) step {
	return step{product: product, discount: discount, quantity: quantity}
}

// The same five sequences run on both profiles. Each mixes top-ups,
// purchases without a discount, and purchases with each discount kind.
var sequenceSet = []struct {
	name  string
	steps []step
}{
	{"R1 dasar", []step{
		topup("100000"), buy(1, 0, 2), buy(2, 1, 3), topup("50000.50"), buy(3, 2, 1),
	}},
	{"R2 nominal desimal", []step{
		topup("0.01"), topup("12345.67"), buy(1, 3, 1), topup("999.99"), buy(2, 0, 5), buy(3, 1, 2),
	}},
	{"R3 panjang", longSequence()},
	{"R4 saldo negatif", []step{
		topup("5000"), buy(3, 0, 3), topup("40000.25"), buy(1, 3, 2),
	}},
	{"R5 kuantitas besar", []step{
		topup("1000000"), buy(1, 1, 50), buy(2, 2, 100), buy(3, 3, 25), topup("0.5"),
	}},
}

// longSequence alternates ten top-ups and ten purchases over every product
// and discount.
func longSequence() []step {
	var s []step
	for i := range 10 {
		s = append(s, topup("25000"), buy(i%3+1, i%4, i%5+1))
	}
	return s
}

func (b *bench) sequences() ([][]string, error) {
	k := b.keys
	var rows [][]string
	for _, seq := range sequenceSet {
		user, err := b.activate()
		if err != nil {
			return nil, err
		}
		want := new(big.Rat)
		zero, err := b.balance(user)
		if err != nil {
			return nil, err
		}
		rows = append(rows, errorRow(b.profile, seq.name, 0, "Activate (saldo nol)", "saldo", zero, want))

		for i, s := range seq.steps {
			n := i + 1
			if s.topup != "" {
				amount, ok := new(big.Rat).SetString(s.topup)
				if !ok {
					return nil, fmt.Errorf("nominal %q", s.topup)
				}
				v, _ := strconv.ParseFloat(s.topup, 64)
				ct, err := k.Encrypt(v)
				if err != nil {
					return nil, err
				}
				var out proto.Balance
				if err := b.post("/topup", proto.Topup{UserID: user, Amount: ct}, &out); err != nil {
					return nil, err
				}
				want.Add(want, amount)
				got, err := k.Decrypt(out.Balance)
				if err != nil {
					return nil, err
				}
				rows = append(rows, errorRow(b.profile, seq.name, n, "Topup "+s.topup, "saldo", got, want))
				continue
			}

			bill, err := b.referenceBill(s)
			if err != nil {
				return nil, err
			}
			q, err := k.Encrypt(float64(s.quantity))
			if err != nil {
				return nil, err
			}
			meta, err := k.EncryptVector([]float64{float64(s.product), float64(s.quantity), float64(s.discount)})
			if err != nil {
				return nil, err
			}
			var out proto.TransactResult
			req := proto.Transact{UserID: user, ProductID: s.product, DiscountID: s.discount, Quantity: q, Metadata: meta}
			if err := b.post("/transact", req, &out); err != nil {
				return nil, err
			}
			want.Sub(want, bill)
			op := fmt.Sprintf("Transact produk %d x%d diskon %d", s.product, s.quantity, s.discount)
			gotBill, err := k.Decrypt(out.Total)
			if err != nil {
				return nil, err
			}
			gotBalance, err := k.Decrypt(out.Balance)
			if err != nil {
				return nil, err
			}
			rows = append(rows,
				errorRow(b.profile, seq.name, n, op, "tagihan", gotBill, bill),
				errorRow(b.profile, seq.name, n, op, "saldo", gotBalance, want))
		}
	}
	return rows, nil
}

func (b *bench) balance(user string) (float64, error) {
	resp, err := http.Get(b.api + "/balance/" + user)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	var out proto.Balance
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return 0, err
	}
	return b.keys.Decrypt(out.Balance)
}

// referenceBill is p × q × (1 − d) − k in exact rationals. The catalog's
// rate is read through its shortest decimal form, so 0.1 is exactly 1/10.
func (b *bench) referenceBill(s step) (*big.Rat, error) {
	p, ok := b.cat.Product(s.product)
	if !ok {
		return nil, fmt.Errorf("produk %d tidak ada", s.product)
	}
	d, ok := b.cat.Discount(s.discount)
	if !ok {
		return nil, fmt.Errorf("diskon %d tidak ada", s.discount)
	}
	rate, ok := new(big.Rat).SetString(strconv.FormatFloat(d.Rate, 'f', -1, 64))
	if !ok {
		return nil, fmt.Errorf("diskon %d: rate %v", d.ID, d.Rate)
	}
	keep := new(big.Rat).Sub(big.NewRat(1, 1), rate)
	bill := new(big.Rat).Mul(big.NewRat(p.Price*int64(s.quantity), 1), keep)
	return bill.Sub(bill, big.NewRat(d.FixedCut, 1)), nil
}

// errorRow keeps the decrypted value unrounded. The error is computed in
// exact rationals from that float64; a zero reference has no relative error.
func errorRow(profile, seq string, n int, op, value string, got float64, want *big.Rat) []string {
	diff := new(big.Rat).Sub(new(big.Rat).SetFloat64(got), want)
	diff.Abs(diff)
	abs, _ := diff.Float64()
	rel := "tidak terdefinisi"
	if want.Sign() != 0 {
		r, _ := new(big.Rat).Quo(diff, new(big.Rat).Abs(want)).Float64()
		rel = strconv.FormatFloat(r, 'e', 3, 64)
	}
	return []string{
		profile, seq, strconv.Itoa(n), op, value,
		strconv.FormatFloat(got, 'f', -1, 64),
		want.FloatString(2),
		strconv.FormatFloat(abs, 'e', 3, 64),
		rel,
	}
}

// ---------------------------------------------------------------------------
// Output

func writeCSV(path string, header []string, rows [][]string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	w := csv.NewWriter(f)
	w.Write(header)
	w.WriteAll(rows)
	if err := w.Error(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func environment() string {
	var b strings.Builder
	fmt.Fprintf(&b, "waktu: %s\n", time.Now().Format(time.RFC3339))
	fmt.Fprintf(&b, "os/arch: %s/%s\n", runtime.GOOS, runtime.GOARCH)
	fmt.Fprintf(&b, "cpu: %s\n", cpuModel())
	fmt.Fprintf(&b, "logical cpus: %d (GOMAXPROCS %d)\n", runtime.NumCPU(), runtime.GOMAXPROCS(0))
	fmt.Fprintf(&b, "go: %s\n", runtime.Version())
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, dep := range info.Deps {
			if strings.Contains(dep.Path, "lattigo") {
				fmt.Fprintf(&b, "lattigo: %s %s\n", dep.Path, dep.Version)
			}
		}
	}
	fmt.Fprintf(&b, "pemanasan: %d, diukur: %d\n", *warmup, *runs)
	fmt.Fprintf(&b, "jam: %s, resolusi %s\n", clockName, clockResolution())
	fmt.Fprintf(&b, "P95: nearest-rank, posisi ceil(0.95 n) dari data terurut mulai 1\n")
	return b.String()
}

// cpuModel is best effort; the report can fill it in by hand.
func cpuModel() string {
	var out []byte
	switch runtime.GOOS {
	case "windows":
		out, _ = exec.Command("powershell", "-NoProfile", "-Command", "(Get-CimInstance Win32_Processor).Name").Output()
	case "darwin":
		out, _ = exec.Command("sysctl", "-n", "machdep.cpu.brand_string").Output()
	case "linux":
		raw, _ := os.ReadFile("/proc/cpuinfo")
		for _, line := range strings.Split(string(raw), "\n") {
			if name, ok := strings.CutPrefix(line, "model name"); ok {
				out = []byte(strings.TrimLeft(name, "\t :"))
				break
			}
		}
	}
	if s := strings.TrimSpace(string(out)); s != "" {
		return s
	}
	return "tidak diketahui"
}

func printSummary(summaries []summary, sizes, sequences [][]string) {
	fmt.Println("\n| Profil | Metrik | Median (ms) | P95 (ms) |")
	fmt.Println("|---|---|---:|---:|")
	for _, s := range summaries {
		fmt.Printf("| %s | %s | %s | %s |\n", s.profile, s.name, ms(s.median), ms(s.p95))
	}

	fmt.Println("\n| Profil | Artefak | Biner (KiB) | Base64 (KiB) |")
	fmt.Println("|---|---|---:|---:|")
	for _, r := range sizes {
		fmt.Printf("| %s | %s | %s | %s |\n", r[0], r[1], r[4], r[5])
	}

	type key struct{ profile, seq string }
	worst := map[key]float64{}
	ops := map[key]int{}
	var order []key
	for _, r := range sequences {
		k := key{r[0], r[1]}
		if _, seen := ops[k]; !seen {
			order = append(order, k)
		}
		if r[2] != "0" && r[4] == "saldo" {
			ops[k]++
		} else if _, seen := ops[k]; !seen {
			ops[k] = 0
		}
		abs, _ := strconv.ParseFloat(r[7], 64)
		worst[k] = max(worst[k], abs)
	}
	fmt.Println("\n| Profil | Rangkaian | Operasi | Galat absolut terbesar |")
	fmt.Println("|---|---|---:|---:|")
	for _, k := range order {
		fmt.Printf("| %s | %s | %d | %.3e |\n", k.profile, k.seq, ops[k], worst[k])
	}
}
