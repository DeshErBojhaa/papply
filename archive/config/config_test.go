package config

import "testing"

func TestLoadDefaults(t *testing.T) {
	t.Setenv("ENV", "")
	t.Setenv("DATABASE_URL", "")
	t.Setenv("REDIS_URL", "")
	t.Setenv("OBJECT_STORE_BUCKET", "")
	t.Setenv("REMOTEOK_ENABLED", "")
	t.Setenv("GREENHOUSE_BOARDS", "")
	t.Setenv("LEVER_SITES", "")
	t.Setenv("ASHBY_BOARDS", "")
	t.Setenv("LINKEDIN_PARTNER_KEY", "")
	t.Setenv("INDEED_PARTNER_KEY", "")
	t.Setenv("APPROVED_JOB_SOURCES", "")
	t.Setenv("SOURCE_USER_AGENT", "")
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
	if len(cfg.GreenhouseBoards) != 0 || len(cfg.LeverSites) != 0 || len(cfg.AshbyJobBoards) != 0 {
		t.Fatalf("expected empty source config, got %+v", cfg)
	}
	if cfg.LinkedInPartnerKey != "" || cfg.IndeedPartnerKey != "" {
		t.Fatalf("expected empty partner keys, got %+v", cfg)
	}
	if len(cfg.ApprovedJobSources) == 0 {
		t.Fatalf("expected default approved sources, got %+v", cfg)
	}
	if cfg.SourceUserAgent != defaultSourceUserAgent {
		t.Fatalf("expected default source user agent %q, got %q", defaultSourceUserAgent, cfg.SourceUserAgent)
	}
}

func TestLoadFromEnv(t *testing.T) {
	t.Setenv("ENV", "prod")
	t.Setenv("DATABASE_URL", "postgres://db")
	t.Setenv("REDIS_URL", "redis://cache")
	t.Setenv("OBJECT_STORE_BUCKET", "bucket")
	t.Setenv("REMOTEOK_ENABLED", "false")
	t.Setenv("GREENHOUSE_BOARDS", "acme, beta,acme")
	t.Setenv("LEVER_SITES", "acme-lever")
	t.Setenv("ASHBY_BOARDS", "acme-ashby")
	t.Setenv("LINKEDIN_PARTNER_KEY", "linkedin-key")
	t.Setenv("INDEED_PARTNER_KEY", "indeed-key")
	t.Setenv("APPROVED_JOB_SOURCES", "remoteok,greenhouse")
	t.Setenv("SOURCE_USER_AGENT", "worker-test")

	cfg := Load()
	if cfg.Env != "prod" {
		t.Fatalf("expected prod env, got %q", cfg.Env)
	}
	if cfg.DatabaseURL != "postgres://db" {
		t.Fatalf("unexpected database url: %q", cfg.DatabaseURL)
	}
	if cfg.RedisURL != "redis://cache" {
		t.Fatalf("unexpected redis url: %q", cfg.RedisURL)
	}
	if cfg.ObjectStoreBucket != "bucket" {
		t.Fatalf("unexpected object store bucket: %q", cfg.ObjectStoreBucket)
	}
	if cfg.RemoteOKEnabled {
		t.Fatal("expected RemoteOKEnabled false")
	}
	if len(cfg.GreenhouseBoards) != 2 {
		t.Fatalf("unexpected greenhouse boards: %v", cfg.GreenhouseBoards)
	}
	if len(cfg.LeverSites) != 1 || cfg.LeverSites[0] != "acme-lever" {
		t.Fatalf("unexpected lever sites: %v", cfg.LeverSites)
	}
	if len(cfg.AshbyJobBoards) != 1 || cfg.AshbyJobBoards[0] != "acme-ashby" {
		t.Fatalf("unexpected ashby boards: %v", cfg.AshbyJobBoards)
	}
	if cfg.LinkedInPartnerKey != "linkedin-key" {
		t.Fatalf("unexpected linkedin key: %q", cfg.LinkedInPartnerKey)
	}
	if cfg.IndeedPartnerKey != "indeed-key" {
		t.Fatalf("unexpected indeed key: %q", cfg.IndeedPartnerKey)
	}
	if len(cfg.ApprovedJobSources) != 2 || cfg.ApprovedJobSources[0] != "remoteok" || cfg.ApprovedJobSources[1] != "greenhouse" {
		t.Fatalf("unexpected approved sources: %v", cfg.ApprovedJobSources)
	}
	if cfg.SourceUserAgent != "worker-test" {
		t.Fatalf("unexpected source user agent: %q", cfg.SourceUserAgent)
	}
}

func TestLoadInvalidRemoteOKEnabledUsesDefault(t *testing.T) {
	t.Setenv("REMOTEOK_ENABLED", "not-a-bool")
	cfg := Load()
	if !cfg.RemoteOKEnabled {
		t.Fatal("expected RemoteOKEnabled to fall back to true")
	}
}
