// Package he wraps the Lattigo CKKS calls the shop needs: key generation,
// encryption, validation of untrusted keys and ciphertexts, and the encrypted
// bill. Money is encrypted in rupiah.
package he

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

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

// Limits on parameters from the network: building the rings of a huge set
// would exhaust memory.
const (
	maxParamsBytes = 4096
	maxLogN        = 15
	maxPrimes      = 24
)

func ParseParams(raw []byte) (params ckks.Parameters, err error) {
	bad := errors.New("parameter CKKS tidak valid")
	var size struct {
		LogN       int
		Q, P       []uint64
		LogQ, LogP []int
	}
	if len(raw) > maxParamsBytes || json.Unmarshal(raw, &size) != nil || size.LogN > maxLogN ||
		len(size.Q)+len(size.P)+len(size.LogQ)+len(size.LogP) > maxPrimes {
		return ckks.Parameters{}, bad
	}
	defer func() {
		if recover() != nil {
			params, err = ckks.Parameters{}, bad
		}
	}()
	if params.UnmarshalBinary(raw) != nil {
		return ckks.Parameters{}, bad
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
	for _, level := range levels {
		ct, err := loadCiphertext(params, raw, level)
		if err != nil {
			continue
		}
		if ct.Scale.Cmp(params.DefaultScale()) != 0 {
			break
		}
		return ct, nil
	}
	return nil, errors.New("ciphertext tidak valid atau tidak sesuai parameter")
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
	levels := make([]int, k.Params.MaxLevel()+1)
	for i := range levels {
		levels[i] = i
	}
	ct, err := parse(k.Params, raw, levels...)
	if err != nil {
		return nil, err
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
	k := &Keys{Params: params}
	if k.Public, err = ParsePublicKey(params, f.Public); err != nil {
		return nil, err
	}
	if k.Relin, err = ParseRelinKey(params, f.Relin); err != nil {
		return nil, err
	}
	if len(f.Secret) > 0 {
		if k.Secret, err = parseSecretKey(params, f.Secret); err != nil {
			return nil, err
		}
	}
	return k, nil
}
