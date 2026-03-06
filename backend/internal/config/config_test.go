package config

import (
	"strings"
	"testing"
)

// allConfigEnvKeys lists every environment variable Load() reads.
// Tests clear all of these first so ambient dev environment can't leak in.
var allConfigEnvKeys = []string{
	"PORT", "ENVIRONMENT", "LOG_LEVEL", "SHUTDOWN_TIMEOUT", "FRONTEND_URL",
	"DATABASE_URL", "REDIS_URL",
	"R2_ENDPOINT", "R2_ACCESS_KEY", "R2_SECRET_KEY", "R2_BUCKET",
	"JWT_SECRET", "NEXTAUTH_URL",
	"ANTHROPIC_API_KEY", "OPENAI_API_KEY", "RESEND_API_KEY", "EMAIL_ENCRYPTION_KEY",
}

// isolateEnv clears every config var and changes to an empty temp dir so
// godotenv.Load() finds no .env file. Returns a setter for convenience.
func isolateEnv(t *testing.T) func(key, val string) {
	t.Helper()
	t.Chdir(t.TempDir())
	for _, k := range allConfigEnvKeys {
		t.Setenv(k, "")
	}
	return func(key, val string) { t.Setenv(key, val) }
}

// setMinimalRequired sets the minimum vars for a successful development-mode Load.
func setMinimalRequired(set func(string, string)) {
	set("FRONTEND_URL", "http://localhost:3000")
	set("DATABASE_URL", "postgres://apply:apply@localhost:5432/apply?sslmode=disable")
	set("REDIS_URL", "redis://localhost:6379")
	set("JWT_SECRET", "test-secret")
	set("NEXTAUTH_URL", "http://localhost:3000")
}

func TestLoadAllRequiredPresent(t *testing.T) {
	set := isolateEnv(t)
	setMinimalRequired(set)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}

	if cfg.FrontendURL != "http://localhost:3000" {
		t.Errorf("FrontendURL = %q", cfg.FrontendURL)
	}
	if cfg.DatabaseURL == "" || cfg.RedisURL == "" || cfg.JWTSecret == "" || cfg.NextAuthURL == "" {
		t.Error("required fields not populated")
	}
}

func TestLoadDefaultsApplied(t *testing.T) {
	set := isolateEnv(t)
	setMinimalRequired(set)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}

	tests := []struct {
		name string
		got  any
		want any
	}{
		{"Port", cfg.Port, 8080},
		{"Environment", cfg.Environment, EnvDevelopment},
		{"LogLevel", cfg.LogLevel, "info"},
		{"ShutdownTimeout", cfg.ShutdownTimeout, 30},
		{"R2Bucket", cfg.R2Bucket, "apply-files"},
	}
	for _, tt := range tests {
		if tt.got != tt.want {
			t.Errorf("%s default = %v, want %v", tt.name, tt.got, tt.want)
		}
	}
}

func TestLoadMissingSingleRequired(t *testing.T) {
	set := isolateEnv(t)
	setMinimalRequired(set)
	set("DATABASE_URL", "") // unset just this one

	_, err := Load()
	if err == nil {
		t.Fatal("Load() expected error, got nil")
	}
	if !strings.Contains(err.Error(), "DATABASE_URL") {
		t.Errorf("error should mention DATABASE_URL, got: %v", err)
	}
	// Should not mention vars that ARE set
	if strings.Contains(err.Error(), "REDIS_URL") {
		t.Errorf("error wrongly mentions REDIS_URL which is set: %v", err)
	}
}

func TestLoadMissingMultipleReportsAll(t *testing.T) {
	// Only set two of five required — expect the other three all listed.
	set := isolateEnv(t)
	set("FRONTEND_URL", "http://localhost:3000")
	set("JWT_SECRET", "test-secret")

	_, err := Load()
	if err == nil {
		t.Fatal("Load() expected error, got nil")
	}

	missing := []string{"DATABASE_URL", "REDIS_URL", "NEXTAUTH_URL"}
	for _, name := range missing {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("error should mention %s, got: %v", name, err)
		}
	}

	// Verify splitJoinedErrors produces one line per failure for MustLoad formatting
	lines := splitJoinedErrors(err)
	if len(lines) != len(missing) {
		t.Errorf("expected %d error lines, got %d: %v", len(missing), len(lines), lines)
	}
}

func TestLoadInvalidPort(t *testing.T) {
	tests := []struct {
		name  string
		value string
	}{
		{"non-numeric", "abc"},
		{"zero", "0"},
		{"negative", "-1"},
		{"above 65535", "70000"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := isolateEnv(t)
			setMinimalRequired(set)
			set("PORT", tt.value)

			_, err := Load()
			if err == nil {
				t.Fatalf("Load() with PORT=%q expected error, got nil", tt.value)
			}
			if !strings.Contains(err.Error(), "PORT") {
				t.Errorf("error should mention PORT, got: %v", err)
			}
		})
	}
}

func TestLoadValidPortBoundaries(t *testing.T) {
	for _, port := range []string{"1", "65535", "8080"} {
		t.Run(port, func(t *testing.T) {
			set := isolateEnv(t)
			setMinimalRequired(set)
			set("PORT", port)

			if _, err := Load(); err != nil {
				t.Errorf("Load() with PORT=%s should succeed, got: %v", port, err)
			}
		})
	}
}

func TestLoadInvalidEnvironment(t *testing.T) {
	set := isolateEnv(t)
	setMinimalRequired(set)
	set("ENVIRONMENT", "prod") // common typo — must be "production"

	_, err := Load()
	if err == nil {
		t.Fatal("Load() expected error for invalid ENVIRONMENT")
	}
	if !strings.Contains(err.Error(), "ENVIRONMENT") {
		t.Errorf("error should mention ENVIRONMENT, got: %v", err)
	}
	if !strings.Contains(err.Error(), "production") {
		t.Errorf("error should list allowed values, got: %v", err)
	}
}

func TestLoadInvalidLogLevel(t *testing.T) {
	set := isolateEnv(t)
	setMinimalRequired(set)
	set("LOG_LEVEL", "trace") // not in allowed set

	_, err := Load()
	if err == nil {
		t.Fatal("Load() expected error for invalid LOG_LEVEL")
	}
	if !strings.Contains(err.Error(), "LOG_LEVEL") {
		t.Errorf("error should mention LOG_LEVEL, got: %v", err)
	}
}

func TestLoadR2RequiredInProduction(t *testing.T) {
	set := isolateEnv(t)
	setMinimalRequired(set)
	set("ENVIRONMENT", EnvProduction)
	// R2 vars deliberately not set

	_, err := Load()
	if err == nil {
		t.Fatal("Load() expected error — R2 vars required in production")
	}
	for _, name := range []string{"R2_ENDPOINT", "R2_ACCESS_KEY", "R2_SECRET_KEY"} {
		if !strings.Contains(err.Error(), name) {
			t.Errorf("error should mention %s, got: %v", name, err)
		}
	}
}

func TestLoadR2RequiredInStaging(t *testing.T) {
	set := isolateEnv(t)
	setMinimalRequired(set)
	set("ENVIRONMENT", EnvStaging)

	_, err := Load()
	if err == nil {
		t.Fatal("Load() expected error — R2 vars required in staging")
	}
	if !strings.Contains(err.Error(), "R2_ENDPOINT") {
		t.Errorf("error should mention R2_ENDPOINT, got: %v", err)
	}
}

func TestLoadR2OptionalInDevelopment(t *testing.T) {
	set := isolateEnv(t)
	setMinimalRequired(set)
	// ENVIRONMENT defaults to development, R2 vars unset

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() in development without R2 should succeed, got: %v", err)
	}
	if cfg.R2Endpoint != "" {
		t.Errorf("R2Endpoint should be empty, got %q", cfg.R2Endpoint)
	}
}

func TestLoadR2PresentInProduction(t *testing.T) {
	set := isolateEnv(t)
	setMinimalRequired(set)
	set("ENVIRONMENT", EnvProduction)
	set("R2_ENDPOINT", "https://account.r2.cloudflarestorage.com")
	set("R2_ACCESS_KEY", "key")
	set("R2_SECRET_KEY", "secret")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() with all R2 vars in production should succeed, got: %v", err)
	}
	if !cfg.IsProduction() {
		t.Error("IsProduction() should be true")
	}
	if cfg.IsDevelopment() {
		t.Error("IsDevelopment() should be false")
	}
}

func TestLoadOptionalsPopulated(t *testing.T) {
	set := isolateEnv(t)
	setMinimalRequired(set)
	set("ANTHROPIC_API_KEY", "ant-key")
	set("OPENAI_API_KEY", "oai-key")
	set("RESEND_API_KEY", "resend-key")
	set("EMAIL_ENCRYPTION_KEY", "enc-key")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}
	if cfg.AnthropicAPIKey != "ant-key" || cfg.OpenAIAPIKey != "oai-key" ||
		cfg.ResendAPIKey != "resend-key" || cfg.EmailEncryptionKey != "enc-key" {
		t.Error("optional vars not populated when set")
	}
}

func TestLoadExplicitOverridesDefaults(t *testing.T) {
	set := isolateEnv(t)
	setMinimalRequired(set)
	set("PORT", "9090")
	set("LOG_LEVEL", "debug")
	set("SHUTDOWN_TIMEOUT", "60")
	set("R2_BUCKET", "custom-bucket")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}
	if cfg.Port != 9090 {
		t.Errorf("Port = %d, want 9090", cfg.Port)
	}
	if cfg.LogLevel != "debug" {
		t.Errorf("LogLevel = %q, want debug", cfg.LogLevel)
	}
	if cfg.ShutdownTimeout != 60 {
		t.Errorf("ShutdownTimeout = %d, want 60", cfg.ShutdownTimeout)
	}
	if cfg.R2Bucket != "custom-bucket" {
		t.Errorf("R2Bucket = %q, want custom-bucket", cfg.R2Bucket)
	}
}

func TestSplitJoinedErrorsSingle(t *testing.T) {
	// Non-joined error should still produce a single-element slice.
	set := isolateEnv(t)
	setMinimalRequired(set)
	set("PORT", "notanumber")

	_, err := Load()
	lines := splitJoinedErrors(err)
	if len(lines) != 1 {
		t.Errorf("expected 1 line for single error, got %d: %v", len(lines), lines)
	}
}
