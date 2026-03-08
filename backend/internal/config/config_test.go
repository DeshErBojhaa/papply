package config

import (
	"testing"
)

// requiredEnv sets the minimum required env vars for a valid config.
func requiredEnv(t *testing.T) {
	t.Helper()
	t.Setenv("DATABASE_URL", "postgres://apply:apply@localhost:5432/apply?sslmode=disable")
	t.Setenv("REDIS_URL", "redis://localhost:6379")
	t.Setenv("FRONTEND_URL", "http://localhost:3000")
	t.Setenv("JWT_SECRET", "test-secret")
	t.Setenv("RESEND_API_KEY", "re_test_xxxx")
	t.Setenv("EMAIL_ENCRYPTION_KEY", "0000000000000000000000000000000000000000000000000000000000000000")
}

func TestLoad_AllRequiredVarsPresent(t *testing.T) {
	requiredEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.DatabaseURL != "postgres://apply:apply@localhost:5432/apply?sslmode=disable" {
		t.Errorf("DatabaseURL = %q, want postgres URL", cfg.DatabaseURL)
	}
	if cfg.Port != 8080 {
		t.Errorf("Port = %d, want 8080", cfg.Port)
	}
	if cfg.Environment != "development" {
		t.Errorf("Environment = %q, want development", cfg.Environment)
	}
}

func TestLoad_MissingSingleRequiredVar(t *testing.T) {
	requiredEnv(t)
	t.Setenv("DATABASE_URL", "")

	_, err := Load()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if want := "DATABASE_URL is required"; !contains(err.Error(), want) {
		t.Errorf("error = %q, want to contain %q", err.Error(), want)
	}
}

func TestLoad_MissingMultipleRequiredVars(t *testing.T) {
	// Explicitly unset all required vars (CI may have them set)
	t.Setenv("DATABASE_URL", "")
	t.Setenv("REDIS_URL", "")
	t.Setenv("FRONTEND_URL", "")
	t.Setenv("JWT_SECRET", "")
	t.Setenv("RESEND_API_KEY", "")
	t.Setenv("EMAIL_ENCRYPTION_KEY", "")
	_, err := Load()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	msg := err.Error()
	for _, want := range []string{
		"DATABASE_URL is required",
		"REDIS_URL is required",
		"FRONTEND_URL is required",
		"JWT_SECRET is required",
		"RESEND_API_KEY is required",
		"EMAIL_ENCRYPTION_KEY is required",
	} {
		if !contains(msg, want) {
			t.Errorf("error missing %q, got: %s", want, msg)
		}
	}
}

func TestLoad_DefaultsApplied(t *testing.T) {
	requiredEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Port != 8080 {
		t.Errorf("Port = %d, want default 8080", cfg.Port)
	}
	if cfg.Environment != "development" {
		t.Errorf("Environment = %q, want default development", cfg.Environment)
	}
	if cfg.LogLevel != "info" {
		t.Errorf("LogLevel = %q, want default info", cfg.LogLevel)
	}
	if cfg.ShutdownTimeout != 30 {
		t.Errorf("ShutdownTimeout = %d, want default 30", cfg.ShutdownTimeout)
	}
	if cfg.R2Bucket != "apply-files" {
		t.Errorf("R2Bucket = %q, want default apply-files", cfg.R2Bucket)
	}
}

func TestLoad_InvalidPort(t *testing.T) {
	requiredEnv(t)
	t.Setenv("PORT", "99999")

	_, err := Load()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if want := "PORT must be 1-65535"; !contains(err.Error(), want) {
		t.Errorf("error = %q, want to contain %q", err.Error(), want)
	}
}

func TestLoad_InvalidEnvironment(t *testing.T) {
	requiredEnv(t)
	t.Setenv("ENVIRONMENT", "banana")

	_, err := Load()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if want := "ENVIRONMENT must be development|staging|production"; !contains(err.Error(), want) {
		t.Errorf("error = %q, want to contain %q", err.Error(), want)
	}
}

func TestLoad_InvalidLogLevel(t *testing.T) {
	requiredEnv(t)
	t.Setenv("LOG_LEVEL", "verbose")

	_, err := Load()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if want := "LOG_LEVEL must be debug|info|warn|error"; !contains(err.Error(), want) {
		t.Errorf("error = %q, want to contain %q", err.Error(), want)
	}
}

func TestLoad_R2RequiredInProduction(t *testing.T) {
	requiredEnv(t)
	t.Setenv("ENVIRONMENT", "production")

	_, err := Load()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	msg := err.Error()
	for _, want := range []string{
		"R2_ENDPOINT is required in production",
		"R2_ACCESS_KEY is required in production",
		"R2_SECRET_KEY is required in production",
	} {
		if !contains(msg, want) {
			t.Errorf("error missing %q, got: %s", want, msg)
		}
	}
}

func TestLoad_R2OptionalInDevelopment(t *testing.T) {
	requiredEnv(t)
	// R2 vars not set, environment is development (default)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.R2Endpoint != "" {
		t.Errorf("R2Endpoint = %q, want empty", cfg.R2Endpoint)
	}
}

func TestLoad_CustomPortOverride(t *testing.T) {
	requiredEnv(t)
	t.Setenv("PORT", "9090")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Port != 9090 {
		t.Errorf("Port = %d, want 9090", cfg.Port)
	}
}

func TestIsDevelopment(t *testing.T) {
	cfg := &Config{Environment: "development"}
	if !cfg.IsDevelopment() {
		t.Error("IsDevelopment() = false, want true")
	}
	cfg.Environment = "production"
	if cfg.IsDevelopment() {
		t.Error("IsDevelopment() = true, want false")
	}
}

func TestIsProduction(t *testing.T) {
	cfg := &Config{Environment: "production"}
	if !cfg.IsProduction() {
		t.Error("IsProduction() = false, want true")
	}
	cfg.Environment = "development"
	if cfg.IsProduction() {
		t.Error("IsProduction() = true, want false")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && containsStr(s, substr)
}

func containsStr(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
