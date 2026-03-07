// Package main is the entry point for the Apply backend server.
package main

import (
	"context"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
)

func main() {
	migrateOnly := flag.Bool("migrate-only", false, "run migrations then exit")
	migrateDown := flag.Bool("migrate-down", false, "rollback migrations then exit")
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	// TODO(1C): cfg := config.MustLoad()
	// TODO(1D): pgPool := postgres.NewPool(ctx, cfg.DatabaseURL)
	// TODO(1D): redisClient := redisstore.NewClient(cfg.RedisURL)
	// TODO(1D): postgres.RunMigrations(cfg.DatabaseURL)

	if *migrateOnly {
		slog.Info("migrate-only: no migrations configured yet")
		return
	}
	if *migrateDown {
		slog.Info("migrate-down: no migrations configured yet")
		return
	}

	r := chi.NewRouter()

	// TODO(1E): register middleware stack
	// TODO(1E): register health check routes

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"version":"0.1.0"}`))
	})

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           r,
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		slog.Info("server starting", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("shutting down server")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("server shutdown failed", "error", err)
	}
	slog.Info("server stopped")
}
