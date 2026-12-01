// Package he wraps the Lattigo CKKS calls the shop needs: key generation,
// single-value encryption, ciphertext checks and the encrypted bill.
//
// Money is encrypted in sen (1/100 rupiah). The bill then only multiplies by
// integers, which in Lattigo costs no level and leaves the scale unchanged, so
// a balance can absorb any number of purchases without rescaling.
package he

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/tuneinsight/lattigo/v6/core/rlwe"
	"github.com/tuneinsight/lattigo/v6/schemes/ckks"
)

const SenPerRupiah = 100

// LoadProfile reads one named parameter set from configs/profiles.json.
func LoadProfile(path, name string) (ckks.Parameters, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return ckks.Parameters{}, err
	}
	var profiles map[string]ckks.ParametersLiteral
	if err := json.Unmarshal(raw, &profiles); err != nil {
		return ckks.Parameters{}, fmt.Errorf("%s: %w", path, err)
	}
	literal, ok := profiles[name]
	if !ok {
		return ckks.Parameters{}, fmt.Errorf("%s: profil %q tidak ada", path, name)
	}
	return ckks.NewParametersFromLiteral(literal)
}

func ParseParams(raw []byte) (ckks.Parameters, error) {
	var params ckks.Parameters
	if err := params.UnmarshalBinary(raw); err != nil {
		return ckks.Parameters{}, errors.New("parameter CKKS tidak valid")
	}
	return params, nil
}

// ParseCiphertext decodes a ciphertext and rejects any that the shop did not
// produce: wrong ring, wrong degree, or a level or scale other than the
// fresh-encryption ones every stored value keeps.
func ParseCiphertext(params ckks.Parameters, raw []byte) (*rlwe.Ciphertext, error) {
	ct := new(rlwe.Ciphertext)
	if err := ct.UnmarshalBinary(raw); err != nil {
		return nil, errors.New("ciphertext tidak valid")
	}
	switch {
	case ct.LogN() != params.LogN():
		return nil, errors.New("ciphertext memakai ring yang berbeda")
	case ct.Degree() != 1:
		return nil, errors.New("ciphertext harus berderajat 1")
	case ct.Level() != params.MaxLevel():
		return nil, errors.New("level ciphertext tidak sesuai parameter")
	case ct.Scale.Cmp(params.DefaultScale()) != 0:
		return nil, errors.New("skala ciphertext tidak sesuai parameter")
	}
	return ct, nil
}

// Bill returns quantity × price × keepPercent − cut × 100, which is the
// spec's t = p × q × (1 − d) − k in sen.
func Bill(params ckks.Parameters, quantity *rlwe.Ciphertext, price, keepPercent, cut int64) (*rlwe.Ciphertext, error) {
	// No relinearization key: every operation here has a plaintext integer
	// operand, never a second ciphertext.
	eval := ckks.NewEvaluator(params, nil)
	total, err := eval.MulNew(quantity, price)
	if err != nil {
		return nil, err
	}
	if err := eval.Mul(total, keepPercent, total); err != nil {
		return nil, err
	}
	if err := eval.Sub(total, cut*SenPerRupiah, total); err != nil {
		return nil, err
	}
	return total, nil
}

func Add(params ckks.Parameters, a, b *rlwe.Ciphertext) (*rlwe.Ciphertext, error) {
	return ckks.NewEvaluator(params, nil).AddNew(a, b)
}

func Sub(params ckks.Parameters, a, b *rlwe.Ciphertext) (*rlwe.Ciphertext, error) {
	return ckks.NewEvaluator(params, nil).SubNew(a, b)
}

// Keys is one account's key material. Secret is nil when the device holds
// only the public part.
type Keys struct {
	Params ckks.Parameters
	Secret *rlwe.SecretKey
	Public *rlwe.PublicKey
	Relin  *rlwe.RelinearizationKey
}

func Generate(params ckks.Parameters) *Keys {
	kgen := rlwe.NewKeyGenerator(params)
	sk, pk := kgen.GenKeyPairNew()
	return &Keys{Params: params, Secret: sk, Public: pk, Relin: kgen.GenRelinearizationKeyNew(sk)}
}

// Encrypt encodes v in the first slot and encrypts it with the public key.
func (k *Keys) Encrypt(v float64) ([]byte, error) {
	return k.EncryptVector([]float64{v})
}

// EncryptVector encodes values into the first slots, in order.
func (k *Keys) EncryptVector(values []float64) ([]byte, error) {
	pt := ckks.NewPlaintext(k.Params, k.Params.MaxLevel())
	if err := ckks.NewEncoder(k.Params).Encode(values, pt); err != nil {
		return nil, err
	}
	ct, err := rlwe.NewEncryptor(k.Params, k.Public).EncryptNew(pt)
	if err != nil {
		return nil, err
	}
	return ct.MarshalBinary()
}

var ErrNoSecret = errors.New("kunci rahasia akun ini tidak ada di perangkat")

// Decrypt returns the first slot, unrounded.
func (k *Keys) Decrypt(raw []byte) (float64, error) {
	values, err := k.DecryptVector(raw, 1)
	if err != nil {
		return 0, err
	}
	return values[0], nil
}

// DecryptVector returns the first n slots, unrounded.
func (k *Keys) DecryptVector(raw []byte, n int) ([]float64, error) {
	if k.Secret == nil {
		return nil, ErrNoSecret
	}
	ct := new(rlwe.Ciphertext)
	if err := ct.UnmarshalBinary(raw); err != nil {
		return nil, errors.New("ciphertext tidak valid")
	}
	values := make([]float64, k.Params.MaxSlots())
	pt := rlwe.NewDecryptor(k.Params, k.Secret).DecryptNew(ct)
	if err := ckks.NewEncoder(k.Params).Decode(pt, values); err != nil {
		return nil, err
	}
	return values[:n], nil
}

// KeyFile is the export format, also used to keep keys on the device.
type KeyFile struct {
	UserID string `json:"user_id"`
	Params []byte `json:"params"`
	Secret []byte `json:"secret_key,omitempty"`
	Public []byte `json:"public_key"`
	Relin  []byte `json:"relin_key"`
}

func (k *Keys) File(userID string) (*KeyFile, error) {
	f := &KeyFile{UserID: userID}
	var err error
	if f.Params, err = k.Params.MarshalBinary(); err != nil {
		return nil, err
	}
	if k.Secret != nil {
		if f.Secret, err = k.Secret.MarshalBinary(); err != nil {
			return nil, err
		}
	}
	if f.Public, err = k.Public.MarshalBinary(); err != nil {
		return nil, err
	}
	if f.Relin, err = k.Relin.MarshalBinary(); err != nil {
		return nil, err
	}
	return f, nil
}

func (f *KeyFile) Keys() (*Keys, error) {
	params, err := ParseParams(f.Params)
	if err != nil {
		return nil, err
	}
	k := &Keys{Params: params, Public: new(rlwe.PublicKey), Relin: new(rlwe.RelinearizationKey)}
	if err := k.Public.UnmarshalBinary(f.Public); err != nil {
		return nil, errors.New("kunci publik tidak valid")
	}
	if err := k.Relin.UnmarshalBinary(f.Relin); err != nil {
		return nil, errors.New("kunci evaluasi tidak valid")
	}
	if len(f.Secret) > 0 {
		k.Secret = new(rlwe.SecretKey)
		if err := k.Secret.UnmarshalBinary(f.Secret); err != nil {
			return nil, errors.New("kunci rahasia tidak valid")
		}
	}
	return k, nil
}
