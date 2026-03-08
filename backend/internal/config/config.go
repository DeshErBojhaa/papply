// Package config loads and validates application configuration from environment variables.
package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Config holds all application configuration loaded from environment variables.
type Config struct {
	// Server
	Port            int
	Environment     string
	LogLevel        string
	ShutdownTimeout int
	FrontendURL     string
	BackendURL      string // Optional: override auto-derived backend URL (required in staging/production)

	// Database
	DatabaseURL string

	// Cache
	RedisURL string

	// Storage (Cloudflare R2)
	R2Endpoint  string
	R2AccessKey string
	R2SecretKey string
	R2Bucket    string

	// Auth
	JWTSecret          string
	ResendAPIKey       string
	EmailEncryptionKey string
	DevEmailOverride   string // Dev only: redirect all emails to this address

	// OAuth (optional — magic link works without these)
	GoogleClientID     string
	GoogleClientSecret string
	GithubClientID     string
	GithubClientSecret string

	// AI Providers (Phase 3+)
	AnthropicAPIKey string
	OpenAIAPIKey    string
}

// Load reads configuration from environment variables and validates it.
// In development, it loads .env files first.
func Load() (*Config, error) {
	// Load .env file if present (non-fatal if missing)
	_ = godotenv.Load()

	cfg := &Config{
		Port:               getEnvInt("PORT", 8080),
		Environment:        getEnvStr("ENVIRONMENT", "development"),
		LogLevel:           getEnvStr("LOG_LEVEL", "info"),
		ShutdownTimeout:    getEnvInt("SHUTDOWN_TIMEOUT", 30),
		FrontendURL:        os.Getenv("FRONTEND_URL"),
		BackendURL:         os.Getenv("BACKEND_URL"),
		DatabaseURL:        os.Getenv("DATABASE_URL"),
		RedisURL:           os.Getenv("REDIS_URL"),
		R2Endpoint:         os.Getenv("R2_ENDPOINT"),
		R2AccessKey:        os.Getenv("R2_ACCESS_KEY"),
		R2SecretKey:        os.Getenv("R2_SECRET_KEY"),
		R2Bucket:           getEnvStr("R2_BUCKET", "apply-files"),
		JWTSecret:          os.Getenv("JWT_SECRET"),
		ResendAPIKey:       os.Getenv("RESEND_API_KEY"),
		EmailEncryptionKey: os.Getenv("EMAIL_ENCRYPTION_KEY"),
		DevEmailOverride:   os.Getenv("DEV_EMAIL_OVERRIDE"),
		GoogleClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
		GithubClientID:     os.Getenv("GITHUB_CLIENT_ID"),
		GithubClientSecret: os.Getenv("GITHUB_CLIENT_SECRET"),
		AnthropicAPIKey:    os.Getenv("ANTHROPIC_API_KEY"),
		OpenAIAPIKey:       os.Getenv("OPENAI_API_KEY"),
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// MustLoad calls Load and exits on error, reporting ALL validation failures.
func MustLoad() *Config {
	cfg, err := Load()
	if err != nil {
		slog.Error("configuration error", "error", err)
		os.Exit(1)
	}
	return cfg
}

// IsDevelopment returns true if the environment is "development".
func (c *Config) IsDevelopment() bool {
	return c.Environment == "development"
}

// IsProduction returns true if the environment is "production".
func (c *Config) IsProduction() bool {
	return c.Environment == "production"
}

// GoogleOAuthConfigured returns true if Google OAuth credentials are set.
func (c *Config) GoogleOAuthConfigured() bool {
	return c.GoogleClientID != "" && c.GoogleClientSecret != ""
}

// GithubOAuthConfigured returns true if GitHub OAuth credentials are set.
func (c *Config) GithubOAuthConfigured() bool {
	return c.GithubClientID != "" && c.GithubClientSecret != ""
}

func (c *Config) validate() error {
	var errs []string

	// Always required
	if c.DatabaseURL == "" {
		errs = append(errs, "DATABASE_URL is required")
	}
	if c.RedisURL == "" {
		errs = append(errs, "REDIS_URL is required")
	}
	if c.FrontendURL == "" {
		errs = append(errs, "FRONTEND_URL is required")
	}
	if c.JWTSecret == "" {
		errs = append(errs, "JWT_SECRET is required")
	}
	if c.ResendAPIKey == "" {
		errs = append(errs, "RESEND_API_KEY is required")
	}
	if c.EmailEncryptionKey == "" {
		errs = append(errs, "EMAIL_ENCRYPTION_KEY is required")
	}

	// Port range
	if c.Port < 1 || c.Port > 65535 {
		errs = append(errs, fmt.Sprintf("PORT must be 1-65535, got %d", c.Port))
	}

	// Environment enum
	switch c.Environment {
	case "development", "staging", "production":
		// valid
	default:
		errs = append(errs, fmt.Sprintf("ENVIRONMENT must be development|staging|production, got %q", c.Environment))
	}

	// LogLevel enum
	switch c.LogLevel {
	case "debug", "info", "warn", "error":
		// valid
	default:
		errs = append(errs, fmt.Sprintf("LOG_LEVEL must be debug|info|warn|error, got %q", c.LogLevel))
	}

	// R2 required in staging/production
	if c.Environment == "staging" || c.Environment == "production" {
		if c.R2Endpoint == "" {
			errs = append(errs, "R2_ENDPOINT is required in "+c.Environment)
		}
		if c.R2AccessKey == "" {
			errs = append(errs, "R2_ACCESS_KEY is required in "+c.Environment)
		}
		if c.R2SecretKey == "" {
			errs = append(errs, "R2_SECRET_KEY is required in "+c.Environment)
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("config validation failed:\n  - %s", strings.Join(errs, "\n  - "))
	}

	return nil
}

func getEnvStr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	i, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return i
}
