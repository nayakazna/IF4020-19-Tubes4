package he

import (
	"encoding"
	"fmt"

	"github.com/tuneinsight/lattigo/v6/core/rlwe"
	"github.com/tuneinsight/lattigo/v6/ring"
	"github.com/tuneinsight/lattigo/v6/ring/ringqp"
	"github.com/tuneinsight/lattigo/v6/schemes/ckks"
)

// Lattigo's binary readers trust their input: a truncated object makes them
// recurse until the stack overflows, and a forged length makes them allocate
// it. Both kill the process and cannot be recovered. So untrusted bytes are
// only handed to Lattigo once every byte outside the coefficients (lengths,
// counts and metadata) equals that of an empty object of the expected shape.

type binaryObject interface {
	encoding.BinaryMarshaler
	encoding.BinaryUnmarshaler
}

// shape is the layout of one kind of binary object: its size, and which bytes
// are fixed. template is overwritten.
type shape struct {
	zero, ones []byte
}

func shapeOf(template binaryObject, polys []ring.Poly) (shape, error) {
	zero, err := template.MarshalBinary()
	if err != nil {
		return shape{}, err
	}
	for _, p := range polys {
		for _, row := range p.Coeffs {
			for i := range row {
				row[i] = ^uint64(0)
			}
		}
	}
	ones, err := template.MarshalBinary()
	if err != nil {
		return shape{}, err
	}
	return shape{zero, ones}, nil
}

func (s shape) matches(raw []byte) bool {
	if len(raw) != len(s.zero) {
		return false
	}
	for i, b := range raw {
		if s.zero[i] == s.ones[i] && b != s.zero[i] {
			return false
		}
	}
	return true
}

// load fills v from raw if raw has the shape of template.
func load(v binaryObject, raw []byte, template binaryObject, polys []ring.Poly) (err error) {
	s, err := shapeOf(template, polys)
	if err != nil {
		return err
	}
	if !s.matches(raw) {
		return fmt.Errorf("bentuk data biner tidak sesuai parameter")
	}
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("data biner rusak: %v", r)
		}
	}()
	return v.UnmarshalBinary(raw)
}

func loadCiphertext(params ckks.Parameters, raw []byte, level int) (*rlwe.Ciphertext, error) {
	template := rlwe.NewCiphertext(params, 1, level)
	*template.MetaData = *ckks.NewPlaintext(params, level).MetaData
	ct := new(rlwe.Ciphertext)
	return ct, load(ct, raw, template, template.Value)
}

func qp(polys ...ringqp.Poly) []ring.Poly {
	var out []ring.Poly
	for _, p := range polys {
		out = append(out, p.Q, p.P)
	}
	return out
}
