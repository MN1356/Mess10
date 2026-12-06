package main

import (
	"context"
	"errors"
	"flag"
	"net/http"
	"os"
	"os/signal"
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
		Handler:           api.NewHandler(mgr),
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
