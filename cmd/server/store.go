package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"

	"github.com/tuneinsight/lattigo/v6/core/rlwe"
	"github.com/tuneinsight/lattigo/v6/schemes/ckks"

	"nkashop/internal/he"
	"nkashop/internal/proto"
)

var (
	errExists   = errors.New("account exists")
	errNotFound = errors.New("account not found")
)

type account struct {
	UserID       string              `json:"user_id"`
	Params       []byte              `json:"params"`
	Balance      []byte              `json:"balance"`
	Transactions []proto.Transaction `json:"transactions"`

	params ckks.Parameters
}

// store keeps one JSON file per account, plus its public key in a .pk file
// and its relinearization key in a .rlk file. A single lock serializes all writes; every write goes
// to a temporary file first and is renamed into place, so a crash never
// leaves a half-written account.
type store struct {
	dir string
	mu  sync.Mutex
}

func openStore(dir string) (*store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	return &store{dir: dir}, nil
}

func (s *store) path(id, ext string) string {
	return filepath.Join(s.dir, id+ext)
}

// create writes the keys first and the account file last, so an account
// exists only once both its keys are on disk.
func (s *store) create(a *account, publicKey, relinKey []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := os.Stat(s.path(a.UserID, ".json")); err == nil {
		return errExists
	}
	if err := writeAtomic(s.path(a.UserID, ".pk"), publicKey); err != nil {
		return err
	}
	if err := writeAtomic(s.path(a.UserID, ".rlk"), relinKey); err != nil {
		return err
	}
	return s.save(a)
}

// keys loads the public and relinearization keys of an account. They never
// change after create.
func (s *store) keys(a *account) (*rlwe.PublicKey, *rlwe.RelinearizationKey, error) {
	raw, err := os.ReadFile(s.path(a.UserID, ".pk"))
	if err != nil {
		return nil, nil, err
	}
	pk, err := he.ParsePublicKey(a.params, raw)
	if err != nil {
		return nil, nil, err
	}
	if raw, err = os.ReadFile(s.path(a.UserID, ".rlk")); err != nil {
		return nil, nil, err
	}
	rlk, err := he.ParseRelinKey(a.params, raw)
	if err != nil {
		return nil, nil, err
	}
	return pk, rlk, nil
}

func (s *store) view(id string, fn func(*account) any) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, err := s.load(id)
	if err != nil {
		return nil, err
	}
	return fn(a), nil
}

// update runs fn on the account and saves it only if fn succeeds. The reply
// fn builds is returned after the save, so a client never hears of a change
// that did not reach disk.
func (s *store) update(id string, fn func(*account) (any, error)) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	a, err := s.load(id)
	if err != nil {
		return nil, err
	}
	out, err := fn(a)
	if err != nil {
		return nil, err
	}
	return out, s.save(a)
}

func (s *store) load(id string) (*account, error) {
	if !proto.ValidUserID(id) {
		return nil, errNotFound
	}
	raw, err := os.ReadFile(s.path(id, ".json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil, errNotFound
	}
	if err != nil {
		return nil, err
	}
	a := new(account)
	if err := json.Unmarshal(raw, a); err != nil {
		return nil, err
	}
	if a.params, err = he.ParseParams(a.Params); err != nil {
		return nil, err
	}
	return a, nil
}

func (s *store) save(a *account) error {
	raw, err := json.Marshal(a)
	if err != nil {
		return err
	}
	return writeAtomic(s.path(a.UserID, ".json"), raw)
}

func writeAtomic(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
