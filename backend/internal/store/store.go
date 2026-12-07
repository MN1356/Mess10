package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// State holds the persisted session cookies, E2EE history device, and basic account metadata.
type State struct {
	Cookies       map[string]string `json:"cookies"`
	Platform      string            `json:"platform,omitempty"`
	NativeSession json.RawMessage   `json:"native_session,omitempty"`
	LoginDevice   json.RawMessage   `json:"login_device,omitempty"`
	UserID        int64             `json:"user_id"`
	UserName      string            `json:"user_name"`
	UserEmail     string            `json:"user_email,omitempty"`
	HistoryDevice json.RawMessage   `json:"history_device,omitempty"`
}

// Store persists State and message cache atomically inside a directory.
type Store struct {
	dir       string
	path      string
	cachePath string
}

// New creates a Store rooted at dataDir.
func New(dataDir string) *Store {
	return &Store{
		dir:       dataDir,
		path:      filepath.Join(dataDir, "state.json"),
		cachePath: filepath.Join(dataDir, "cache.json"),
	}
}

// Dir returns the root directory of the store.
func (s *Store) Dir() string {
	return s.dir
}

// Load reads State from disk. Returns nil, nil if no state exists yet.
func (s *Store) Load() (*State, error) {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read state: %w", err)
	}
	var st State
	if err := json.Unmarshal(data, &st); err != nil {
		return nil, fmt.Errorf("decode state: %w", err)
	}
	return &st, nil
}

// Save writes State atomically with 0600 permissions.
func (s *Store) Save(st *State) error {
	if st == nil {
		return errors.New("nil state")
	}
	return writeAtomicJSON(s.path, st, true)
}

// LoadCache decodes cached threads/messages into dst. Returns false, nil if no cache exists.
func (s *Store) LoadCache(dst any) (bool, error) {
	data, err := os.ReadFile(s.cachePath)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("read cache: %w", err)
	}
	if err := json.Unmarshal(data, dst); err != nil {
		return false, fmt.Errorf("decode cache: %w", err)
	}
	return true, nil
}

// SaveCache writes cached threads/messages atomically with 0600 permissions.
func (s *Store) SaveCache(v any) error {
	return writeAtomicJSON(s.cachePath, v, false)
}

// Clear deletes persisted state and cache files if present.
func (s *Store) Clear() error {
	for _, p := range []string{s.path, s.cachePath} {
		if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

func writeAtomicJSON(path string, v any, indent bool) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("mkdir data dir: %w", err)
	}
	var (
		data []byte
		err  error
	)
	if indent {
		data, err = json.MarshalIndent(v, "", "  ")
	} else {
		data, err = json.Marshal(v)
	}
	if err != nil {
		return fmt.Errorf("encode json: %w", err)
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return fmt.Errorf("write temp file: %w", err)
	}
	if err := os.Chmod(tmp, 0o600); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("chmod temp file: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("rename file: %w", err)
	}
	return nil
}
