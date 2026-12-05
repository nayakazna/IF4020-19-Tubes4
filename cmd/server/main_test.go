package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"nkashop/internal/catalog"
	"nkashop/internal/he"
	"nkashop/internal/proto"
)

type shop struct {
	t    *testing.T
	h    http.Handler
	dir  string
	keys *he.Keys
}

func newShop(t *testing.T) *shop {
	t.Helper()
	c, err := catalog.Load("../../data/catalog.json")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	st, err := openStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	return &shop{t: t, h: (&server{catalog: c, store: st}).routes(), dir: dir, keys: newKeys(t, "kecil")}
}

func newKeys(t *testing.T, profile string) *he.Keys {
	t.Helper()
	params, err := he.LoadProfile("../../configs/profiles.json", profile)
	if err != nil {
		t.Fatal(err)
	}
	return he.Generate(params)
}

func (s *shop) encrypt(values ...float64) []byte {
	s.t.Helper()
	raw, err := s.keys.EncryptVector(values)
	if err != nil {
		s.t.Fatal(err)
	}
	return raw
}

func (s *shop) activation(id string) proto.Activate {
	s.t.Helper()
	f, err := s.keys.File(id)
	if err != nil {
		s.t.Fatal(err)
	}
	return proto.Activate{UserID: id, Params: f.Params, PublicKey: f.Public, RelinKey: f.Relin, InitialBalance: s.encrypt(0)}
}

// call sends one request and, on the wanted status, decodes a 200 body into out.
func (s *shop) call(method, path string, body any, want int, out any) {
	s.t.Helper()
	var raw []byte
	if b, ok := body.([]byte); ok {
		raw = b
	} else if body != nil {
		var err error
		if raw, err = json.Marshal(body); err != nil {
			s.t.Fatal(err)
		}
	}
	w := httptest.NewRecorder()
	s.h.ServeHTTP(w, httptest.NewRequest(method, path, bytes.NewReader(raw)))
	if w.Code != want {
		s.t.Fatalf("%s %s: status %d, want %d: %.200s", method, path, w.Code, want, w.Body)
	}
	if out != nil {
		if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
			s.t.Fatal(err)
		}
	}
}

func TestActivateKeepsPublicKeys(t *testing.T) {
	s := newShop(t)
	req := s.activation("alice")
	s.call("POST", "/activate", req, http.StatusOK, nil)

	for ext, want := range map[string][]byte{".pk": req.PublicKey, ".rlk": req.RelinKey} {
		got, err := os.ReadFile(filepath.Join(s.dir, "alice"+ext))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%s yang disimpan berbeda dari yang dikirim", ext)
		}
	}
}

func TestActivateRejectsBadKeys(t *testing.T) {
	s := newShop(t)
	other, err := newKeys(t, "besar").File("x")
	if err != nil {
		t.Fatal(err)
	}
	cases := map[string]func(*proto.Activate){
		"public key kosong":      func(r *proto.Activate) { r.PublicKey = nil },
		"public key sampah":      func(r *proto.Activate) { r.PublicKey = []byte("bukan kunci") },
		"public key profil lain": func(r *proto.Activate) { r.PublicKey = other.Public },
		"relin key kosong":       func(r *proto.Activate) { r.RelinKey = nil },
		"relin key sampah":       func(r *proto.Activate) { r.RelinKey = []byte("bukan kunci") },
		"relin key profil lain":  func(r *proto.Activate) { r.RelinKey = other.Relin },
		"relin key diisi publik": func(r *proto.Activate) { r.RelinKey = r.PublicKey },
	}
	for name, breakIt := range cases {
		t.Run(name, func(t *testing.T) {
			s.t = t
			req := s.activation("bob")
			breakIt(&req)
			s.call("POST", "/activate", req, http.StatusBadRequest, nil)
			s.call("GET", "/balance/bob", nil, http.StatusNotFound, nil)
		})
	}
}
