package he

import (
	"math"
	"testing"

	"github.com/tuneinsight/lattigo/v6/core/rlwe"
)

// tolerance is the largest absolute error accepted, in rupiah.
const tolerance = 0.01

var profiles = []string{"kecil", "besar"}

func testKeys(t testing.TB, profile string) *Keys {
	t.Helper()
	params, err := LoadProfile("../../configs/profiles.json", profile)
	if err != nil {
		t.Fatal(err)
	}
	if err := CheckParams(params); err != nil {
		t.Fatal(err)
	}
	return Generate(params)
}

func fresh(t testing.TB, k *Keys, values ...float64) *rlwe.Ciphertext {
	t.Helper()
	raw, err := k.EncryptVector(values)
	if err != nil {
		t.Fatal(err)
	}
	ct, err := ParseCiphertext(k.Params, raw)
	if err != nil {
		t.Fatal(err)
	}
	return ct
}

// stored sends ct through its binary form the way the server keeps balances.
func stored(t testing.TB, k *Keys, ct *rlwe.Ciphertext) *rlwe.Ciphertext {
	t.Helper()
	raw, err := ct.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	out, err := ParseBalance(k.Params, raw)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func open(t testing.TB, k *Keys, ct *rlwe.Ciphertext, n int) []float64 {
	t.Helper()
	raw, err := ct.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	values, err := k.DecryptVector(raw, n)
	if err != nil {
		t.Fatal(err)
	}
	return values
}

func near(t testing.TB, what string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > tolerance {
		t.Errorf("%s = %.8f, want %v", what, got, want)
	}
}

func bill(t testing.TB, k *Keys, quantity *rlwe.Ciphertext, price, keep, cut float64) *rlwe.Ciphertext {
	t.Helper()
	total, err := Bill(k.Params, k.Public, k.Relin, quantity, []float64{price}, []float64{keep}, []float64{cut})
	if err != nil {
		t.Fatal(err)
	}
	return total
}

// Spec example: p = 12500, q = 2, d = 0.1, k = 500 gives t = 22000.
func TestBillMatchesSpecExample(t *testing.T) {
	for _, profile := range profiles {
		t.Run(profile, func(t *testing.T) {
			k := testKeys(t, profile)
			total := bill(t, k, fresh(t, k, 2), 12500, 0.9, 500)

			if want := k.Params.MaxLevel() - BillDepth; total.Level() != want {
				t.Errorf("level tagihan %d, want %d", total.Level(), want)
			}
			if total.Scale.Cmp(k.Params.DefaultScale()) != 0 {
				t.Errorf("skala tagihan 2^%v, want skala bawaan", total.Scale.Log2())
			}
			balance, err := Sub(k.Params, fresh(t, k, 100000), total)
			if err != nil {
				t.Fatal(err)
			}
			near(t, "tagihan", open(t, k, stored(t, k, total), 1)[0], 22000)
			near(t, "saldo", open(t, k, stored(t, k, balance), 1)[0], 78000)
		})
	}
}

// CKKS error grows with the amount: measured at about 2e-9 of the bill on
// profile kecil and 3e-10 on besar. Bills of a few million rupiah stay within
// tolerance; at 13 million, kecil is off by up to 0.03.
func TestBillDiscountsAndLargeAmounts(t *testing.T) {
	for _, profile := range profiles {
		t.Run(profile, func(t *testing.T) {
			k := testKeys(t, profile)
			for _, c := range []struct{ price, q, keep, cut float64 }{
				{8000, 1, 1, 0},
				{15000, 3, 0.9, 0},
				{12500, 1, 1, 500},
				{15000, 100, 0.875, 500},
			} {
				total := bill(t, k, fresh(t, k, c.q), c.price, c.keep, c.cut)
				near(t, "tagihan", open(t, k, total, 1)[0], c.price*c.q*c.keep-c.cut)
			}
		})
	}
}

// A balance must survive any number of purchases and top-ups, across restarts.
func TestBalanceSurvivesManyOperations(t *testing.T) {
	for _, profile := range profiles {
		t.Run(profile, func(t *testing.T) {
			k := testKeys(t, profile)
			balance := fresh(t, k, 1000000)
			want := 1000000.0
			for range 30 {
				var err error
				if balance, err = Sub(k.Params, balance, bill(t, k, fresh(t, k, 2), 12500, 0.9, 500)); err != nil {
					t.Fatal(err)
				}
				if balance, err = Add(k.Params, stored(t, k, balance), fresh(t, k, 1234.5)); err != nil {
					t.Fatal(err)
				}
				want += 1234.5 - 22000
				near(t, "saldo", open(t, k, balance, 1)[0], want)
			}
		})
	}
}

func TestParseRejectsUnexpectedLevels(t *testing.T) {
	k := testKeys(t, "kecil")
	total := bill(t, k, fresh(t, k, 1), 8000, 1, 0)
	raw, err := total.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParseCiphertext(k.Params, raw); err == nil {
		t.Error("tagihan diterima sebagai masukan segar")
	}
	total.Resize(total.Degree(), 0)
	if raw, err = total.MarshalBinary(); err != nil {
		t.Fatal(err)
	}
	if _, err := ParseBalance(k.Params, raw); err == nil {
		t.Error("saldo di level 0 diterima")
	}
}

func TestMetadataVectorRoundTrip(t *testing.T) {
	k := testKeys(t, "kecil")
	got := open(t, k, fresh(t, k, 3, 2, 1), 3)
	for i, want := range []float64{3, 2, 1} {
		if math.Abs(got[i]-want) > 1e-4 {
			t.Errorf("slot %d = %v, want %v", i, got[i], want)
		}
	}
}
