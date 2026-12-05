package he

import (
	"errors"
	"sync"

	"github.com/tuneinsight/lattigo/v6/core/rlwe"
	"github.com/tuneinsight/lattigo/v6/schemes/ckks"
)

// The bill is t = p × q × (1 − d) − k with two ciphertext × ciphertext
// multiplications. With L the top level and q_i the i-th prime of the chain:
//
//	q          level L    scale Δ     encrypted by the client
//	Enc(p)     level L    scale q_L
//	q ⊗ p      level L−1  scale Δ     relinearized, rescaled by q_L
//	Enc(1−d)   level L−1  scale q_L−1
//	  ⊗ (1−d)  level L−2  scale Δ     relinearized, rescaled by q_L−1
//	Enc(k)     level L−2  scale Δ     subtracted
//
// Encrypting each factor at the scale of the prime that the following rescale
// divides by brings the scale back to exactly Δ, so bills, balances and fresh
// amounts can be added after lowering levels, without ever adjusting a scale.

// Operands are the catalog values of a bill, encrypted under the buyer's
// public key. Slot i belongs to the i-th line of the bill.
type Operands struct {
	Price *rlwe.Ciphertext
	Keep  *rlwe.Ciphertext // 1 − d
	Cut   *rlwe.Ciphertext // k
}

// EncryptOperands encrypts unit prices, kept shares (1 − d) and fixed cuts,
// one slot per line. Slots past the given values hold zero.
func EncryptOperands(params ckks.Parameters, pk *rlwe.PublicKey, prices, keeps, cuts []float64) (*Operands, error) {
	if len(prices) == 0 || len(prices) != len(keeps) || len(prices) != len(cuts) || len(prices) > params.MaxSlots() {
		return nil, errors.New("jumlah baris tagihan tidak sesuai kapasitas slot")
	}
	top := params.MaxLevel()
	primeScale := func(level int) rlwe.Scale { return rlwe.NewScale(params.Q()[level]) }

	// The three encryptions are independent, so each runs on its own
	// goroutine. encryptAt builds a private encoder and encryptor: Lattigo's
	// are not safe to share.
	var ops Operands
	jobs := []struct {
		out    **rlwe.Ciphertext
		values []float64
		level  int
		scale  rlwe.Scale
	}{
		{&ops.Price, prices, top, primeScale(top)},
		{&ops.Keep, keeps, top - 1, primeScale(top - 1)},
		{&ops.Cut, cuts, top - BillDepth, params.DefaultScale()},
	}
	errs := make([]error, len(jobs))
	var wg sync.WaitGroup
	for i, j := range jobs {
		wg.Go(func() {
			*j.out, errs[i] = encryptAt(params, pk, j.values, j.level, j.scale)
		})
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	return &ops, nil
}

// Evaluate computes quantity ⊗ price ⊗ keep ⊖ cut slot by slot. quantity must
// be a fresh ciphertext. A relinearization key from another key pair is not
// detected: the result then decrypts to garbage.
func Evaluate(params ckks.Parameters, rlk *rlwe.RelinearizationKey, quantity *rlwe.Ciphertext, ops *Operands) (*rlwe.Ciphertext, error) {
	eval := ckks.NewEvaluator(params, rlwe.NewMemEvaluationKeySet(rlk))
	total := quantity
	for _, factor := range []*rlwe.Ciphertext{ops.Price, ops.Keep} {
		product, err := eval.MulRelinNew(total, factor)
		if err != nil {
			return nil, err
		}
		if err := eval.Rescale(product, product); err != nil {
			return nil, err
		}
		total = product
	}
	return Sub(params, total, ops.Cut)
}

// Bill encrypts the catalog values and evaluates the bill on quantity.
func Bill(params ckks.Parameters, pk *rlwe.PublicKey, rlk *rlwe.RelinearizationKey, quantity *rlwe.Ciphertext, prices, keeps, cuts []float64) (*rlwe.Ciphertext, error) {
	ops, err := EncryptOperands(params, pk, prices, keeps, cuts)
	if err != nil {
		return nil, err
	}
	return Evaluate(params, rlk, quantity, ops)
}

// Add returns a ⊕ b at the lower of the two levels.
func Add(params ckks.Parameters, a, b *rlwe.Ciphertext) (*rlwe.Ciphertext, error) {
	eval := ckks.NewEvaluator(params, nil)
	a, b, err := align(eval, a, b)
	if err != nil {
		return nil, err
	}
	return eval.AddNew(a, b)
}

// Sub returns a ⊖ b at the lower of the two levels.
func Sub(params ckks.Parameters, a, b *rlwe.Ciphertext) (*rlwe.Ciphertext, error) {
	eval := ckks.NewEvaluator(params, nil)
	a, b, err := align(eval, a, b)
	if err != nil {
		return nil, err
	}
	return eval.SubNew(a, b)
}

// align drops the higher operand to the other's level (modulus switching
// without rescaling, so the scale is untouched). Scales must already match.
func align(eval *ckks.Evaluator, a, b *rlwe.Ciphertext) (*rlwe.Ciphertext, *rlwe.Ciphertext, error) {
	if a.Scale.Cmp(b.Scale) != 0 {
		return nil, nil, errors.New("skala kedua ciphertext berbeda")
	}
	if d := a.Level() - b.Level(); d > 0 {
		a = eval.DropLevelNew(a, d)
	} else if d < 0 {
		b = eval.DropLevelNew(b, -d)
	}
	return a, b, nil
}

func encryptAt(params ckks.Parameters, pk *rlwe.PublicKey, values []float64, level int, scale rlwe.Scale) (*rlwe.Ciphertext, error) {
	pt := ckks.NewPlaintext(params, level)
	pt.Scale = scale
	if err := ckks.NewEncoder(params).Encode(values, pt); err != nil {
		return nil, err
	}
	return rlwe.NewEncryptor(params, pk).EncryptNew(pt)
}
