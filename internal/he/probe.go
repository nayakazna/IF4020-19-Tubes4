package he

import (
	"github.com/tuneinsight/lattigo/v6/core/rlwe"
	"github.com/tuneinsight/lattigo/v6/schemes/ckks"
)

// DepthStep is the state after one multiplication of DepthChain.
type DepthStep struct {
	Multiplication int     `json:"multiplication"`
	Level          int     `json:"level"`
	Log2Scale      float64 `json:"log2_scale"`
	Want           float64 `json:"want"`
	Got            float64 `json:"got"`
	// Failure is the library's refusal, empty while the chain still works.
	Failure string `json:"failure,omitempty"`
}

// DepthChain is the test probe for the depth limit: it multiplies Enc(start)
// by Enc(factor) up to steps times, each followed by relinearization and
// rescaling, without bootstrapping. It stops at the first step the library
// refuses and records what that ciphertext decrypts to. It needs the secret
// key, so it is for the client side and tests only.
func DepthChain(k *Keys, start, factor float64, steps int) ([]DepthStep, error) {
	if k.Secret == nil {
		return nil, ErrNoSecret
	}
	params := k.Params
	eval := ckks.NewEvaluator(params, rlwe.NewMemEvaluationKeySet(k.Relin))
	decryptor := rlwe.NewDecryptor(params, k.Secret)
	encoder := ckks.NewEncoder(params)

	ct, err := encryptAt(params, k.Public, []float64{start}, params.MaxLevel(), params.DefaultScale())
	if err != nil {
		return nil, err
	}
	var out []DepthStep
	want := start
	for i := 1; i <= steps; i++ {
		level := ct.Level()
		// At the scale of the prime about to be divided out, the product
		// returns to the default scale. At level 0 there is no such step left.
		scale := params.DefaultScale()
		if level > 0 {
			scale = rlwe.NewScale(params.Q()[level])
		}
		operand, err := encryptAt(params, k.Public, []float64{factor}, level, scale)
		if err != nil {
			return nil, err
		}
		product, err := eval.MulRelinNew(ct, operand)
		if err != nil {
			return nil, err
		}
		want *= factor
		step := DepthStep{Multiplication: i, Want: want}
		rescaled := product.CopyNew()
		switch err := eval.Rescale(product, rescaled); {
		case err == nil:
			product = rescaled
		case level == 0:
			step.Failure = err.Error() // the expected refusal
		default:
			return nil, err
		}
		values := make([]float64, params.MaxSlots())
		if err := encoder.Decode(decryptor.DecryptNew(product), values); err != nil {
			return nil, err
		}
		step.Level, step.Log2Scale, step.Got = product.Level(), product.Scale.Log2(), values[0]
		out = append(out, step)
		if step.Failure != "" {
			break
		}
		ct = product
	}
	return out, nil
}
