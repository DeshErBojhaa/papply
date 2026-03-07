// Package server assembles the HTTP server with middleware and routes.
package server

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	goredis "github.com/redis/go-redis/v9"

	"github.com/DeshErBojhaa/apply/backend/internal/config"
	"github.com/DeshErBojhaa/apply/backend/internal/handler"
	"github.com/DeshErBojhaa/apply/backend/internal/middleware"
)

// Server holds the HTTP server and its dependencies.
type Server struct {
	httpServer   *http.Server
	pgPool       *pgxpool.Pool
	redisClient  *goredis.Client
	shutdownFlag *atomic.Bool
	cfg          *config.Config
}

// New creates a configured Server with middleware and routes.
func New(cfg *config.Config, pgPool *pgxpool.Pool, redisClient *goredis.Client) *Server {
	shutdownFlag := &atomic.Bool{}

	r := chi.NewRouter()

	// Middleware stack (order matters per architecture spec)
	r.Use(middleware.Recovery)
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Timeout(time.Duration(cfg.ShutdownTimeout) * time.Second))
	r.Use(middleware.BodyLimit(1 << 20)) // 1MB
	r.Use(middleware.SecHeaders)
	r.Use(middleware.CORS(cfg.FrontendURL))

	// Health check routes
	health := handler.NewHealthHandler(pgPool, redisClient, shutdownFlag)
	r.Get("/healthz", health.Healthz)
	r.Get("/readyz", health.Readyz)

	return &Server{
		httpServer: &http.Server{
			Addr:              fmt.Sprintf(":%d", cfg.Port),
			Handler:           r,
			ReadHeaderTimeout: 10 * time.Second,
		},
		pgPool:       pgPool,
		redisClient:  redisClient,
		shutdownFlag: shutdownFlag,
		cfg:          cfg,
	}
}

// ListenAndServe starts the HTTP server and blocks until a shutdown signal is received.
func (s *Server) ListenAndServe() {
	go func() {
		slog.Info("server starting", "addr", s.httpServer.Addr)
		if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server failed", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	s.shutdown()
}

// Router returns the underlying HTTP handler (useful for testing).
func (s *Server) Router() http.Handler {
	return s.httpServer.Handler
}

func (s *Server) shutdown() {
	slog.Info("shutdown initiated")

	// Phase 1: readyz returns 503
	s.shutdownFlag.Store(true)

	// Phase 2-3: drain HTTP connections
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(s.cfg.ShutdownTimeout)*time.Second)
	defer cancel()
	if err := s.httpServer.Shutdown(ctx); err != nil {
		slog.Error("http shutdown error", "error", err)
	}

	// Phase 7: close Redis
	closeCtx, closeCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer closeCancel()
	_ = closeCtx
	if s.redisClient != nil {
		if err := s.redisClient.Close(); err != nil {
			slog.Error("redis close error", "error", err)
		}
	}

	// Phase 8: close Postgres
	if s.pgPool != nil {
		s.pgPool.Close()
	}

	slog.Info("shutdown complete")
}
