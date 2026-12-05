package he

import (
	"errors"

	"github.com/tuneinsight/lattigo/v6/core/rlwe"
	"github.com/tuneinsight/lattigo/v6/ring"
	"github.com/tuneinsight/lattigo/v6/schemes/ckks"
)

// BillDepth is the number of chained ciphertext multiplications in one bill.
const BillDepth = 2

// CheckParams rejects parameter sets that cannot run a bill: too short a
// modulus chain, no special modulus for relinearization, or a scale that
// spends more than one level per rescale.
func CheckParams(params ckks.Parameters) error {
	switch {
	case params.MaxLevel() < BillDepth:
		return errors.New("rantai modulus terlalu pendek untuk dua perkalian")
	case params.MaxLevelP() < 0:
		return errors.New("parameter tidak punya modulus khusus untuk relinearization")
	case params.LevelsConsumedPerRescaling() != 1:
		return errors.New("skala parameter tidak didukung")
	}
	return nil
}

// ParsePublicKey decodes a public key and checks that it has the shape of the
// parameters. A key of the right shape from another pair cannot be detected.
func ParsePublicKey(params ckks.Parameters, raw []byte) (*rlwe.PublicKey, error) {
	template := rlwe.NewPublicKey(params)
	pk := new(rlwe.PublicKey)
	if load(pk, raw, template, qp(template.Value...)) != nil {
		return nil, errors.New("kunci publik tidak valid")
	}
	return pk, nil
}

// ParseRelinKey is ParsePublicKey for the relinearization key.
func ParseRelinKey(params ckks.Parameters, raw []byte) (*rlwe.RelinearizationKey, error) {
	template := rlwe.NewRelinearizationKey(params)
	var polys []ring.Poly
	for _, row := range template.Value {
		for _, v := range row {
			polys = append(polys, qp(v...)...)
		}
	}
	rlk := new(rlwe.RelinearizationKey)
	if load(rlk, raw, template, polys) != nil {
		return nil, errors.New("kunci evaluasi tidak valid")
	}
	return rlk, nil
}

func parseSecretKey(params ckks.Parameters, raw []byte) (*rlwe.SecretKey, error) {
	template := rlwe.NewSecretKey(params)
	sk := new(rlwe.SecretKey)
	if load(sk, raw, template, qp(template.Value)) != nil {
		return nil, errors.New("kunci rahasia tidak valid")
	}
	return sk, nil
}
