// Package he wraps the Lattigo CKKS calls the shop needs: key generation,
// encryption, validation of untrusted keys and ciphertexts, and the encrypted
// bill. Money is encrypted in rupiah.
package he

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"

	"github.com/tuneinsight/lattigo/v6/core/rlwe"
	"github.com/tuneinsight/lattigo/v6/schemes/ckks"
)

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

// ParseCiphertext decodes a ciphertext sent by a client and rejects any that
// is not a fresh encryption: wrong ring, degree, level or scale.
func ParseCiphertext(params ckks.Parameters, raw []byte) (*rlwe.Ciphertext, error) {
	return parse(params, raw, params.MaxLevel())
}

// ParseBalance decodes a balance or bill the server stored: either still
// fresh, or at the level a bill ends on.
func ParseBalance(params ckks.Parameters, raw []byte) (*rlwe.Ciphertext, error) {
	return parse(params, raw, params.MaxLevel(), params.MaxLevel()-BillDepth)
}

func parse(params ckks.Parameters, raw []byte, levels ...int) (*rlwe.Ciphertext, error) {
	ct := new(rlwe.Ciphertext)
	if unmarshal(ct, raw) != nil || ct.MetaData == nil || len(ct.Value) == 0 {
		return nil, errors.New("ciphertext tidak valid")
	}
	switch {
	case ct.LogN() != params.LogN():
		return nil, errors.New("ciphertext memakai ring yang berbeda")
	case ct.Degree() != 1:
		return nil, errors.New("ciphertext harus berderajat 1")
	case !slices.Contains(levels, ct.Level()):
		return nil, errors.New("level ciphertext tidak sesuai parameter")
	case ct.Scale.Cmp(params.DefaultScale()) != 0:
		return nil, errors.New("skala ciphertext tidak sesuai parameter")
	}
	return ct, nil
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
	ct, err := encryptAt(k.Params, k.Public, values, k.Params.MaxLevel(), k.Params.DefaultScale())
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
