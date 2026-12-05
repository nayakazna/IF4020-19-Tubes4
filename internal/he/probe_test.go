package he

import (
	"math"
	"testing"
)

// U07: a chain of multiplications works while levels remain, then the library
// refuses to rescale and the value is lost.
func TestDepthChainRunsOutOfLevels(t *testing.T) {
	for _, profile := range profiles {
		t.Run(profile, func(t *testing.T) {
			k := testKeys(t, profile)
			steps, err := DepthChain(k, 1000, 1.5, 10)
			if err != nil {
				t.Fatal(err)
			}
			top := k.Params.MaxLevel()
			if len(steps) != top+1 {
				t.Fatalf("%d langkah, want %d", len(steps), top+1)
			}
			for i, s := range steps {
				t.Logf("%+v", s)
				if i < top {
					if s.Failure != "" || s.Level != top-i-1 || math.Abs(s.Got-s.Want) > tolerance {
						t.Errorf("langkah %d seharusnya berhasil: %+v", i+1, s)
					}
				} else if s.Failure == "" || math.Abs(s.Got-s.Want) <= tolerance {
					t.Errorf("langkah %d seharusnya gagal: %+v", i+1, s)
				}
			}
		})
	}
}

// U09: relinearizing with another pair's key raises no error but gives a
// wrong bill.
func TestWrongRelinKeyGivesWrongBill(t *testing.T) {
	for _, profile := range profiles {
		t.Run(profile, func(t *testing.T) {
			k := testKeys(t, profile)
			other := Generate(k.Params)
			total, err := Bill(k.Params, k.Public, other.Relin, fresh(t, k, 2), []float64{12500}, []float64{0.9}, []float64{500})
			if err != nil {
				t.Logf("pustaka menolak: %v", err)
				return
			}
			got := open(t, k, total, 1)[0]
			t.Logf("dekripsi %.6g, acuan 22000", got)
			if math.Abs(got-22000) <= 1 {
				t.Error("tagihan tetap benar dengan kunci evaluasi pasangan lain")
			}
		})
	}
}
