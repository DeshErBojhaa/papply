// Package main is the entry point for the Apply backend server.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/DeshErBojhaa/apply/backend/internal/config"
	"github.com/DeshErBojhaa/apply/backend/internal/crypto"
	"github.com/DeshErBojhaa/apply/backend/internal/email"
	"github.com/DeshErBojhaa/apply/backend/internal/handler"
	"github.com/DeshErBojhaa/apply/backend/internal/server"
	"github.com/DeshErBojhaa/apply/backend/internal/service"
	"github.com/DeshErBojhaa/apply/backend/internal/storage"
	"github.com/DeshErBojhaa/apply/backend/internal/store/postgres"
	redisstore "github.com/DeshErBojhaa/apply/backend/internal/store/redis"
)

func main() {
	if err := run(); err != nil {
		slog.Error("fatal", "error", err)
		os.Exit(1)
	}
}

func run() error {
	migrateOnly := flag.Bool("migrate-only", false, "run migrations then exit")
	migrateDown := flag.Bool("migrate-down", false, "rollback migrations then exit")
	flag.Parse()

	cfg := config.MustLoad()
	setupLogger(cfg.LogLevel)

	// Postgres
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	pgPool, err := postgres.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("connect to postgres: %w", err)
	}
	defer pgPool.Close()

	// Migrations
	if *migrateOnly {
		if err := postgres.RunMigrations(cfg.DatabaseURL); err != nil {
			return fmt.Errorf("migration: %w", err)
		}
		slog.Info("migrations complete")
		return nil
	}
	if *migrateDown {
		if err := postgres.RollbackMigrations(cfg.DatabaseURL); err != nil {
			return fmt.Errorf("rollback: %w", err)
		}
		slog.Info("rollback complete")
		return nil
	}

	if err := postgres.RunMigrations(cfg.DatabaseURL); err != nil {
		return fmt.Errorf("migration: %w", err)
	}

	// Redis
	redisClient, err := redisstore.NewClient(cfg.RedisURL)
	if err != nil {
		return fmt.Errorf("connect to redis: %w", err)
	}

	// R2 Storage (no-op in development if not configured)
	_ = storage.NewR2Client(cfg.R2Endpoint, cfg.R2AccessKey, cfg.R2SecretKey, cfg.R2Bucket)

	// Email encryption
	encryptor, err := crypto.NewEmailEncryptor(cfg.EmailEncryptionKey)
	if err != nil {
		return fmt.Errorf("init email encryptor: %w", err)
	}

	// Stores
	userStore := postgres.NewUserStore(pgPool)
	tokenStore := postgres.NewTokenStore(pgPool)
	oauthStore := postgres.NewOAuthStore(pgPool)
	auditStore := postgres.NewAuditStore(pgPool)

	// Services
	userService := service.NewUserService(userStore, encryptor)
	emailSender := email.NewSender(cfg.ResendAPIKey, "Apply <noreply@apply.app>")

	// Handlers
	userHandler := handler.NewUserHandler(userService, auditStore)
	authHandler := handler.NewAuthHandler(handler.AuthHandlerConfig{
		TokenStore:         tokenStore,
		OAuthStore:         oauthStore,
		AuditStore:         auditStore,
		UserService:        userService,
		EmailSender:        emailSender,
		JWTSecret:          cfg.JWTSecret,
		FrontendURL:        cfg.FrontendURL,
		BackendURL:         backendURL(cfg),
		SecureCookie:       !cfg.IsDevelopment(),
		RedisClient:        redisClient,
		GoogleClientID:     cfg.GoogleClientID,
		GoogleClientSecret: cfg.GoogleClientSecret,
		GithubClientID:     cfg.GithubClientID,
		GithubClientSecret: cfg.GithubClientSecret,
	})

	// Server
	srv := server.New(cfg, pgPool, redisClient, userService, userHandler, authHandler)
	srv.ListenAndServe()
	return nil
}

// backendURL derives the backend's own base URL from config.
// In development this is http://localhost:<port>.
func backendURL(cfg *config.Config) string {
	if cfg.IsDevelopment() {
		return fmt.Sprintf("http://localhost:%d", cfg.Port)
	}
	// In production, FRONTEND_URL domain is used with API subdomain convention.
	// Override by setting BACKEND_URL env var if needed (not in Config yet).
	return fmt.Sprintf("http://localhost:%d", cfg.Port)
}

func setupLogger(level string) {
	var logLevel slog.Level
	switch level {
	case "debug":
		logLevel = slog.LevelDebug
	case "warn":
		logLevel = slog.LevelWarn
	case "error":
		logLevel = slog.LevelError
	default:
		logLevel = slog.LevelInfo
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: logLevel}))
	slog.SetDefault(logger)
}
