package he

import (
	"math"
	"testing"
)

func TestBillMatchesSpecExample(t *testing.T) {
	for _, profile := range []string{"kecil", "besar"} {
		t.Run(profile, func(t *testing.T) {
			params, err := LoadProfile("../../configs/profiles.json", profile)
			if err != nil {
				t.Fatal(err)
			}
			keys := Generate(params)

			balanceRaw, _ := keys.Encrypt(100000 * SenPerRupiah)
			quantityRaw, _ := keys.Encrypt(2)
			balance, err := ParseCiphertext(params, balanceRaw)
			if err != nil {
				t.Fatal(err)
			}
			quantity, err := ParseCiphertext(params, quantityRaw)
			if err != nil {
				t.Fatal(err)
			}

			// Spec example: p = 12500, q = 2, d = 0.1, k = 500 gives t = 22000.
			total, err := Bill(params, quantity, 12500, 90, 500)
			if err != nil {
				t.Fatal(err)
			}
			// Fifty purchases must not exhaust the modulus chain.
			for range 50 {
				if balance, err = Sub(params, balance, total); err != nil {
					t.Fatal(err)
				}
			}
			if balance.Level() != params.MaxLevel() {
				t.Fatalf("balance dropped to level %d", balance.Level())
			}

			totalRaw, _ := total.MarshalBinary()
			balanceRaw, _ = balance.MarshalBinary()
			gotTotal, _ := keys.Decrypt(totalRaw)
			gotBalance, _ := keys.Decrypt(balanceRaw)
			if math.Abs(gotTotal/SenPerRupiah-22000) > 1e-3 {
				t.Errorf("total = %v, want 22000", gotTotal/SenPerRupiah)
			}
			if math.Abs(gotBalance/SenPerRupiah-(100000-50*22000)) > 1e-2 {
				t.Errorf("balance = %v, want %v", gotBalance/SenPerRupiah, 100000-50*22000)
			}
		})
	}
}

func TestMetadataVectorRoundTrip(t *testing.T) {
	params, err := LoadProfile("../../configs/profiles.json", "kecil")
	if err != nil {
		t.Fatal(err)
	}
	keys := Generate(params)
	raw, err := keys.EncryptVector([]float64{3, 2, 1})
	if err != nil {
		t.Fatal(err)
	}
	got, err := keys.DecryptVector(raw, 3)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []float64{3, 2, 1} {
		if math.Abs(got[i]-want) > 1e-4 {
			t.Errorf("slot %d = %v, want %v", i, got[i], want)
		}
	}
}
