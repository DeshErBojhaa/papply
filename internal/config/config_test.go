package config

import "testing"

func TestLoadDefaults(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	cfg := Load()
	if cfg == nil {
		t.Fatal("expected config")
	}
	if cfg.Env != "dev" {
		t.Fatalf("expected Env dev, got %q", cfg.Env)
	}
	if !cfg.RemoteOKEnabled {
		t.Fatal("expected RemoteOKEnabled true")
	}
	if cfg.DatabaseURL != "" || cfg.RedisURL != "" || cfg.ObjectStoreBucket != "" {
		t.Fatalf("expected empty service URLs, got %+v", cfg)
	}
}
