package main

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestLoadOrCreateAPITokenConcurrent(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "messenger-data")
	const workers = 16
	tokens := make([]string, workers)
	errs := make([]error, workers)

	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-start
			tokens[idx], errs[idx] = loadOrCreateAPIToken(dir)
		}(i)
	}
	close(start)
	wg.Wait()

	for i := 0; i < workers; i++ {
		if errs[i] != nil {
			t.Fatalf("worker %d failed: %v", i, errs[i])
		}
		if len(tokens[i]) != 64 {
			t.Fatalf("worker %d got unexpected token length %d", i, len(tokens[i]))
		}
		if tokens[i] != tokens[0] {
			t.Fatalf("worker %d got mismatched token %q != %q", i, tokens[i], tokens[0])
		}
	}

	info, err := os.Stat(filepath.Join(dir, "api.token"))
	if err != nil {
		t.Fatalf("stat api.token: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("api.token mode = %o, want 0600", perm)
	}
}
