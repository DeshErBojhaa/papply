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
	"github.com/DeshErBojhaa/apply/backend/internal/service"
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
func New(
	cfg *config.Config,
	pgPool *pgxpool.Pool,
	redisClient *goredis.Client,
	userService *service.UserService,
	userHandler *handler.UserHandler,
	authHandler *handler.AuthHandler,
) *Server {
	shutdownFlag := &atomic.Bool{}

	r := chi.NewRouter()

	// Global middleware (all requests)
	r.Use(middleware.Recovery)
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Timeout(time.Duration(cfg.ShutdownTimeout) * time.Second))
	r.Use(middleware.BodyLimit(1 << 20)) // 1MB
	r.Use(middleware.SecHeaders)
	r.Use(middleware.CORS(cfg.FrontendURL))

	// Health checks (public)
	health := handler.NewHealthHandler(pgPool, redisClient, shutdownFlag)
	r.Get("/healthz", health.Healthz)
	r.Get("/readyz", health.Readyz)

	// Auth routes (public — no JWT required)
	r.Post("/v1/auth/magic-link", authHandler.SendMagicLink)
	r.Get("/v1/auth/callback/magic-link", authHandler.VerifyMagicLink)
	r.Get("/v1/auth/google", authHandler.GoogleRedirect)
	r.Get("/v1/auth/callback/google", authHandler.GoogleCallback)
	r.Get("/v1/auth/github", authHandler.GithubRedirect)
	r.Get("/v1/auth/callback/github", authHandler.GithubCallback)
	r.Get("/v1/auth/session", authHandler.GetSession)
	r.Post("/v1/auth/signout", authHandler.SignOut)

	// Authenticated routes
	r.Group(func(r chi.Router) {
		r.Use(middleware.AuthMiddleware(cfg.JWTSecret))
		r.Use(middleware.OnboardingGate(userService))

		r.Get("/v1/users/me", userHandler.GetProfile)
		r.Put("/v1/users/me", userHandler.UpdateProfile)
		r.Post("/v1/users/me/onboarding", userHandler.CompleteOnboarding)
	})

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

	s.shutdownFlag.Store(true)

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(s.cfg.ShutdownTimeout)*time.Second)
	defer cancel()
	if err := s.httpServer.Shutdown(ctx); err != nil {
		slog.Error("http shutdown error", "error", err)
	}

	if s.redisClient != nil {
		if err := s.redisClient.Close(); err != nil {
			slog.Error("redis close error", "error", err)
		}
	}

	if s.pgPool != nil {
		s.pgPool.Close()
	}

	slog.Info("shutdown complete")
}
