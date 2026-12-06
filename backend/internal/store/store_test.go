package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestStoreSaveLoadClear(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested")
	s := New(dir)

	st, err := s.Load()
	if err != nil || st != nil {
		t.Fatalf("expected nil state on fresh dir, got st=%v err=%v", st, err)
	}

	in := &State{
		Cookies: map[string]string{
			"xs":     "secret-xs",
			"c_user": "100001",
			"datr":   "secret-datr",
		},
		UserID:        100001,
		UserName:      "Test User",
		HistoryDevice: []byte(`{"id":"dev1"}`),
	}
	if err := s.Save(in); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	info, err := os.Stat(filepath.Join(dir, "state.json"))
	if err != nil {
		t.Fatalf("Stat failed: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("expected 0600 permissions, got %o", perm)
	}

	got, err := s.Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	var devMap map[string]string
	if err := json.Unmarshal(got.HistoryDevice, &devMap); err != nil || devMap["id"] != "dev1" {
		t.Fatalf("HistoryDevice mismatch: raw=%q err=%v", string(got.HistoryDevice), err)
	}
	if got.UserID != in.UserID || got.UserName != in.UserName || got.Cookies["xs"] != "secret-xs" {
		t.Fatalf("loaded mismatch: %+v", got)
	}

	cacheIn := map[string]string{"hello": "world"}
	if err := s.SaveCache(cacheIn); err != nil {
		t.Fatalf("SaveCache failed: %v", err)
	}
	var cacheOut map[string]string
	ok, err := s.LoadCache(&cacheOut)
	if err != nil || !ok || cacheOut["hello"] != "world" {
		t.Fatalf("LoadCache mismatch: ok=%v out=%v err=%v", ok, cacheOut, err)
	}

	if err := s.Clear(); err != nil {
		t.Fatalf("Clear failed: %v", err)
	}
	ok, err = s.LoadCache(&cacheOut)
	if err != nil || ok {
		t.Fatalf("expected no cache after Clear, got ok=%v err=%v", ok, err)
	}
	got, err = s.Load()
	if err != nil || got != nil {
		t.Fatalf("expected nil after Clear, got st=%v err=%v", got, err)
	}
}
