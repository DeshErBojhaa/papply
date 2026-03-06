// Package main is the single binary entry point for the Apply backend API server.
//
// Startup sequence (per docs/03-tech_design/backend/architecture.md §2):
//  1. Load config              — stubbed; full impl in 1C.1 (internal/config)
//  2. Open Postgres pool       — deferred to 1D.1 (internal/store/postgres)
//  3. Open Redis client        — deferred to 1D.5 (internal/store/redis)
//  4. Init external clients    — deferred to 1D.7 (internal/storage R2)
//  5. Construct domain services — Phase 2+
//  6. Configure chi router     — minimal here; full middleware stack in 1E.3–9
//  7. Register background workers — Phase 2+
//  8. Start server + graceful shutdown — done here
//
// Full wiring with config/postgres/redis lands in 1E.11 (internal/server).
package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
)

const (
	defaultPort            = "8080"
	defaultShutdownTimeout = 30 * time.Second
	readHeaderTimeout      = 5 * time.Second
	serverVersion          = "0.1.0"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))
	slog.SetDefault(logger)

	if err := run(); err != nil {
		slog.Error("server terminated", "error", err)
		os.Exit(1)
	}
}

func run() error {
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	router := chi.NewRouter()
	router.Get("/healthz", healthzHandler)

	httpServer := &http.Server{
		Addr:              ":" + port,
		Handler:           router,
		ReadHeaderTimeout: readHeaderTimeout,
	}

	serverErrors := make(chan error, 1)
	go func() {
		slog.Info("http server starting", "addr", httpServer.Addr, "version", serverVersion)
		serverErrors <- httpServer.ListenAndServe()
	}()

	shutdownSignal := make(chan os.Signal, 1)
	signal.Notify(shutdownSignal, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil

	case sig := <-shutdownSignal:
		slog.Info("shutdown signal received", "signal", sig.String())

		shutdownCtx, cancel := context.WithTimeout(context.Background(), defaultShutdownTimeout)
		defer cancel()

		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			_ = httpServer.Close()
			return err
		}
		slog.Info("http server stopped cleanly")
		return nil
	}
}

// healthzHandler is the liveness probe. Always returns 200 — the process is alive.
// Readiness probe (/readyz with infra checks) lands in 1E.1.
func healthzHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"ok":true,"version":"` + serverVersion + `"}`))
}
