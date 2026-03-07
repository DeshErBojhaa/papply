package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/tamjid/apply/internal/config"
	"github.com/tamjid/apply/internal/db"
	"github.com/tamjid/apply/internal/httpapi"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx); err != nil {
		log.Printf("api: %v", err)
	}
}

func run(ctx context.Context) error {
	cfg := config.Load()
	if cfg.DatabaseURL == "" {
		log.Println("api: database disabled (DATABASE_URL not set)")
		return nil
	}

	conn, err := db.Open(ctx, cfg)
	if err != nil {
		return fmt.Errorf("database connection failed: %w", err)
	}
	defer func() {
		if err := conn.Close(); err != nil {
			log.Printf("api: database close failed: %v", err)
		}
	}()

	if err := conn.Migrate(ctx); err != nil {
		return fmt.Errorf("database migration failed: %w", err)
	}

	srv := httpapi.New(httpapi.WithStore(conn.Store()))
	server := &http.Server{
		Addr:              ":" + apiPort(),
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		errCh <- server.ListenAndServe()
	}()

	log.Printf("api: listening on %s", server.Addr)

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("server shutdown failed: %w", err)
		}
		err := <-errCh
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("server failed: %w", err)
		}
		return nil
	case err := <-errCh:
		if err == nil || errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("server failed: %w", err)
	}
}

func apiPort() string {
	port := os.Getenv("PORT")
	if port == "" {
		return "8080"
	}
	return port
}
