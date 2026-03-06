// Package config loads and validates application configuration from environment
// variables. It collects ALL validation failures before returning so developers
// can fix every misconfiguration in a single pass instead of whack-a-mole.
package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"strconv"

	"github.com/joho/godotenv"
)

// Environment names. Also used as enum validation targets.
const (
	EnvDevelopment = "development"
	EnvStaging     = "staging"
	EnvProduction  = "production"
)

// Config holds all application configuration loaded from environment variables.
// See docs/04-plans/phase-1-foundation.md §Configuration Reference for the full
// variable table including required/optional rules per environment.
type Config struct {
	// Server
	Port            int    // PORT, default: 8080
	Environment     string // ENVIRONMENT, default: "development"
	LogLevel        string // LOG_LEVEL, default: "info"
	ShutdownTimeout int    // SHUTDOWN_TIMEOUT (seconds), default: 30
	FrontendURL     string // FRONTEND_URL, required (CORS origin)

	// Database
	DatabaseURL string // DATABASE_URL, required

	// Cache
	RedisURL string // REDIS_URL, required

	// Storage (Cloudflare R2) — optional in development, required in staging/production
	R2Endpoint  string // R2_ENDPOINT
	R2AccessKey string // R2_ACCESS_KEY
	R2SecretKey string // R2_SECRET_KEY
	R2Bucket    string // R2_BUCKET, default: "apply-files"

	// Auth — JWTSecret must equal the frontend's NEXTAUTH_SECRET (same signing key)
	JWTSecret   string // JWT_SECRET, required
	NextAuthURL string // NEXTAUTH_URL, required (JWT issuer validation)

	// AI Providers — optional in Phase 1, required from Phase 3
	AnthropicAPIKey string // ANTHROPIC_API_KEY
	OpenAIAPIKey    string // OPENAI_API_KEY

	// Email — optional in Phase 1, required from Phase 2
	ResendAPIKey string // RESEND_API_KEY

	// Encryption — optional in Phase 1, required once email PII storage lands
	EmailEncryptionKey string // EMAIL_ENCRYPTION_KEY
}

// IsProduction reports whether the environment is production.
func (c Config) IsProduction() bool { return c.Environment == EnvProduction }

// IsDevelopment reports whether the environment is development.
func (c Config) IsDevelopment() bool { return c.Environment == EnvDevelopment }

// Load reads configuration from environment variables and validates all rules.
// It returns a joined error listing every failure — callers see all problems
// at once, not just the first.
//
// A .env file (if present) is loaded before reading. godotenv.Load does NOT
// override already-set variables, so real environment always wins — safe to
// call in production where no .env file should exist anyway.
func Load() (Config, error) {
	_ = godotenv.Load()

	lo := newLoader()

	var cfg Config

	// Server
	cfg.Port = lo.intInRange("PORT", 8080, 1, 65535)
	cfg.Environment = lo.oneOf("ENVIRONMENT", EnvDevelopment, []string{EnvDevelopment, EnvStaging, EnvProduction})
	cfg.LogLevel = lo.oneOf("LOG_LEVEL", "info", []string{"debug", "info", "warn", "error"})
	cfg.ShutdownTimeout = lo.intInRange("SHUTDOWN_TIMEOUT", 30, 1, 600)
	cfg.FrontendURL = lo.required("FRONTEND_URL")

	// Database & cache
	cfg.DatabaseURL = lo.required("DATABASE_URL")
	cfg.RedisURL = lo.required("REDIS_URL")

	// Storage — conditionally required based on environment
	requireR2 := cfg.Environment == EnvStaging || cfg.Environment == EnvProduction
	cfg.R2Endpoint = lo.requiredIf("R2_ENDPOINT", requireR2, "required in "+cfg.Environment)
	cfg.R2AccessKey = lo.requiredIf("R2_ACCESS_KEY", requireR2, "required in "+cfg.Environment)
	cfg.R2SecretKey = lo.requiredIf("R2_SECRET_KEY", requireR2, "required in "+cfg.Environment)
	cfg.R2Bucket = lo.withDefault("R2_BUCKET", "apply-files")

	// Auth
	cfg.JWTSecret = lo.required("JWT_SECRET")
	cfg.NextAuthURL = lo.required("NEXTAUTH_URL")

	// Phase-gated optionals (no validation yet)
	cfg.AnthropicAPIKey = os.Getenv("ANTHROPIC_API_KEY")
	cfg.OpenAIAPIKey = os.Getenv("OPENAI_API_KEY")
	cfg.ResendAPIKey = os.Getenv("RESEND_API_KEY")
	cfg.EmailEncryptionKey = os.Getenv("EMAIL_ENCRYPTION_KEY")

	return cfg, lo.err()
}

// MustLoad calls Load and terminates the process with a detailed per-variable
// error report if validation fails. Intended for use in main() where a bad
// config means the server cannot start.
func MustLoad() Config {
	cfg, err := Load()
	if err != nil {
		slog.Error("configuration validation failed")
		// errors.Join produces newline-separated messages; print each on its own line
		for _, line := range splitJoinedErrors(err) {
			slog.Error("  " + line)
		}
		os.Exit(1)
	}
	return cfg
}

// loader accumulates validation errors across many reads so Load can report
// every problem in a single pass. Each read method records a failure and
// returns a zero/default value so loading continues.
type loader struct {
	errs []error
}

func newLoader() *loader { return &loader{} }

func (lo *loader) fail(format string, args ...any) {
	lo.errs = append(lo.errs, fmt.Errorf(format, args...))
}

func (lo *loader) err() error {
	if len(lo.errs) == 0 {
		return nil
	}
	return errors.Join(lo.errs...)
}

func (lo *loader) required(envKey string) string {
	v := os.Getenv(envKey)
	if v == "" {
		lo.fail("%s is required", envKey)
	}
	return v
}

func (lo *loader) requiredIf(envKey string, condition bool, reason string) string {
	v := os.Getenv(envKey)
	if condition && v == "" {
		lo.fail("%s is %s", envKey, reason)
	}
	return v
}

func (lo *loader) withDefault(envKey, fallback string) string {
	if v := os.Getenv(envKey); v != "" {
		return v
	}
	return fallback
}

func (lo *loader) oneOf(envKey, fallback string, allowed []string) string {
	v := os.Getenv(envKey)
	if v == "" {
		return fallback
	}
	if slices.Contains(allowed, v) {
		return v
	}
	lo.fail("%s must be one of %v, got %q", envKey, allowed, v)
	return fallback
}

func (lo *loader) intInRange(envKey string, fallback, minVal, maxVal int) int {
	raw := os.Getenv(envKey)
	if raw == "" {
		return fallback
	}
	n, parseErr := strconv.Atoi(raw)
	if parseErr != nil {
		lo.fail("%s must be an integer, got %q", envKey, raw)
		return fallback
	}
	if n < minVal || n > maxVal {
		lo.fail("%s must be in range %d-%d, got %d", envKey, minVal, maxVal, n)
		return fallback
	}
	return n
}

// splitJoinedErrors unwraps an errors.Join result into individual messages.
// Falls back to the single error string if unwrapping isn't supported.
func splitJoinedErrors(err error) []string {
	type multiUnwrap interface{ Unwrap() []error }
	if u, ok := err.(multiUnwrap); ok {
		wrapped := u.Unwrap()
		out := make([]string, len(wrapped))
		for i, e := range wrapped {
			out[i] = e.Error()
		}
		return out
	}
	return []string{err.Error()}
}
