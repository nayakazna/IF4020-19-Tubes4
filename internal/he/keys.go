package he

import (
	"encoding"
	"errors"
	"fmt"

	"github.com/tuneinsight/lattigo/v6/core/rlwe"
	"github.com/tuneinsight/lattigo/v6/ring/ringqp"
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
func ParsePublicKey(params ckks.Parameters, raw []byte) (pk *rlwe.PublicKey, err error) {
	bad := errors.New("kunci publik tidak valid")
	pk = new(rlwe.PublicKey)
	if unmarshal(pk, raw) != nil || !fits(params, pk.Value) {
		return nil, bad
	}
	return pk, nil
}

// ParseRelinKey is ParsePublicKey for the relinearization key.
func ParseRelinKey(params ckks.Parameters, raw []byte) (*rlwe.RelinearizationKey, error) {
	bad := errors.New("kunci evaluasi tidak valid")
	rlk := new(rlwe.RelinearizationKey)
	if unmarshal(rlk, raw) != nil || rlk.BaseTwoDecomposition != 0 {
		return nil, bad
	}
	if len(rlk.Value) != params.BaseRNSDecompositionVectorSize(params.MaxLevelQ(), params.MaxLevelP()) {
		return nil, bad
	}
	for _, row := range rlk.Value {
		if len(row) != 1 || !fits(params, row[0]) {
			return nil, bad
		}
	}
	return rlk, nil
}

// unmarshal loads untrusted bytes. Lattigo panics on some malformed input
// instead of returning an error, so the panic is turned into one here.
func unmarshal(v encoding.BinaryUnmarshaler, raw []byte) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("data biner rusak: %v", r)
		}
	}()
	return v.UnmarshalBinary(raw)
}

// fits reports whether v is a pair of polynomials over the full Q and P chains.
func fits(params ckks.Parameters, v []ringqp.Poly) bool {
	if len(v) != 2 {
		return false
	}
	for _, p := range v {
		if len(p.Q.Coeffs) != params.QCount() || len(p.P.Coeffs) != params.PCount() {
			return false
		}
		for _, rows := range [][][]uint64{p.Q.Coeffs, p.P.Coeffs} {
			for _, row := range rows {
				if len(row) != params.N() {
					return false
				}
			}
		}
	}
	return true
}
