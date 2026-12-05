package he

import "testing"

func BenchmarkEncryptOperands(b *testing.B) {
	for _, profile := range profiles {
		b.Run(profile, func(b *testing.B) {
			k := testKeys(b, profile)
			prices, keeps, cuts := []float64{12500}, []float64{0.9}, []float64{500}
			for b.Loop() {
				if _, err := EncryptOperands(k.Params, k.Public, prices, keeps, cuts); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
