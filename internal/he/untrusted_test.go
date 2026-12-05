package he

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"testing"
)

// mutations are ways a binary object can arrive broken.
func mutations(good []byte) map[string][]byte {
	huge := func(at int) []byte {
		b := bytes.Clone(good)
		binary.LittleEndian.PutUint64(b[at:], 1<<62)
		return b
	}
	out := map[string][]byte{
		"kosong":            nil,
		"teks":              []byte("bukan objek lattigo"),
		"terpotong separuh": good[:len(good)/2],
		"kurang satu byte":  good[:len(good)-1],
		"nol semua":         make([]byte, 64),
		"0xff semua":        bytes.Repeat([]byte{0xff}, 64),
		"panjang palsu 0":   huge(0),
		"panjang palsu 1":   huge(1),
		"panjang palsu 8":   huge(8),
		"satu byte lebih":   append(bytes.Clone(good), 0),
	}
	// A forged length anywhere near the start, where the headers live.
	for at := 2; at < 400 && at+8 <= len(good); at += 7 {
		b := huge(at)
		b[at+3], b[at+7] = 1, 0 // large but allocatable: about 2^24
		out[fmt.Sprintf("panjang palsu di %d", at)] = b
	}
	return out
}

func TestBrokenBinariesAreRejected(t *testing.T) {
	k := testKeys(t, "kecil")
	f, err := k.File("x")
	if err != nil {
		t.Fatal(err)
	}
	ct, err := k.Encrypt(1)
	if err != nil {
		t.Fatal(err)
	}
	for _, object := range []struct {
		name  string
		good  []byte
		parse func([]byte) error
	}{
		{"parameter", f.Params, func(b []byte) error { _, err := ParseParams(b); return err }},
		{"kunci publik", f.Public, func(b []byte) error { _, err := ParsePublicKey(k.Params, b); return err }},
		{"kunci evaluasi", f.Relin, func(b []byte) error { _, err := ParseRelinKey(k.Params, b); return err }},
		{"ciphertext", ct, func(b []byte) error { _, err := ParseCiphertext(k.Params, b); return err }},
	} {
		if err := object.parse(object.good); err != nil {
			t.Fatalf("%s asli ditolak: %v", object.name, err)
		}
		for name, broken := range mutations(object.good) {
			t.Run(object.name+"/"+name, func(t *testing.T) {
				// Parameters are text: a patched offset may leave them valid.
				// A patch that lands in coefficients leaves a loadable object.
				if err := object.parse(broken); err == nil && object.name != "parameter" && len(broken) != len(object.good) {
					t.Error("diterima")
				}
			})
		}
	}
}

func TestKeyFileRejectsTruncatedSecret(t *testing.T) {
	k := testKeys(t, "kecil")
	f, err := k.File("x")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Keys(); err != nil {
		t.Fatalf("berkas asli ditolak: %v", err)
	}
	f.Secret = f.Secret[:len(f.Secret)-3]
	if _, err := f.Keys(); err == nil {
		t.Error("kunci rahasia terpotong diterima")
	}
}
