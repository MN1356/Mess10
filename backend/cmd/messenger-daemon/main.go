package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/rs/zerolog"

	"messenger-bb10/backend/internal/api"
	"messenger-bb10/backend/internal/client"
	"messenger-bb10/backend/internal/logbuf"
	"messenger-bb10/backend/internal/store"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:18080", "loopback listen address")
	dataDir := flag.String("data", "./data", "directory for persisted session state")
	flag.Parse()

	logs := logbuf.New(120)
	mw := zerolog.MultiLevelWriter(os.Stderr, logs)
	logger := zerolog.New(mw).With().Timestamp().Logger().Level(zerolog.InfoLevel)
	apiToken, err := loadOrCreateAPIToken(*dataDir)
	if err != nil {
		logger.Fatal().Err(err).Msg("Failed to initialize local API auth token")
	}
	st := store.New(*dataDir)
	mgr := client.NewManager(st, logger, logs)

	savedState, err := mgr.LoadSavedSync()
	if err != nil {
		logger.Warn().Err(err).Msg("Failed to load saved session on startup")
	}
	if savedState != nil {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
			defer cancel()
			if err := mgr.ConnectSaved(ctx, savedState); err != nil {
				logger.Warn().Err(err).Msg("Failed to connect saved session on startup")
			}
		}()
	}

	srv := &http.Server{
		Addr:              *addr,
		Handler:           api.NewHandlerWithToken(mgr, apiToken),
		ReadHeaderTimeout: 10 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info().Str("addr", *addr).Msg("messenger-daemon listening")
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case <-sigCh:
		logger.Info().Msg("Shutting down")
	case err := <-errCh:
		if err != nil {
			logger.Fatal().Err(err).Msg("HTTP server failed")
		}
	}

	shutCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutCtx)
	mgr.Close()
}

func loadOrCreateAPIToken(dataDir string) (string, error) {
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return "", fmt.Errorf("mkdir data dir: %w", err)
	}
	tokenPath := filepath.Join(dataDir, "api.token")
	if raw, err := os.ReadFile(tokenPath); err == nil {
		tok := strings.TrimSpace(string(raw))
		if len(tok) >= 32 {
			_ = os.Chmod(tokenPath, 0o600)
			return tok, nil
		}
	}
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate api token: %w", err)
	}
	tok := hex.EncodeToString(buf)
	tmp := tokenPath + ".tmp"
	if err := os.WriteFile(tmp, []byte(tok+"\n"), 0o600); err != nil {
		return "", fmt.Errorf("write temp token: %w", err)
	}
	if err := os.Chmod(tmp, 0o600); err != nil {
		_ = os.Remove(tmp)
		return "", fmt.Errorf("chmod temp token: %w", err)
	}
	if err := os.Rename(tmp, tokenPath); err != nil {
		_ = os.Remove(tmp)
		return "", fmt.Errorf("rename token: %w", err)
	}
	return tok, nil
}
