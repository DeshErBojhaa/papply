package config

import (
	"os"
	"strconv"
	"strings"

	"github.com/tamjid/apply/internal/compliance"
)

const defaultSourceUserAgent = "apply-worker/1.0"

type Config struct {
	Env                string
	DatabaseURL        string
	RedisURL           string
	ObjectStoreBucket  string
	RemoteOKEnabled    bool
	GreenhouseBoards   []string
	LeverSites         []string
	AshbyJobBoards     []string
	LinkedInPartnerKey string
	IndeedPartnerKey   string
	ApprovedJobSources []string
	SourceUserAgent    string
}

func Load() *Config {
	return &Config{
		Env:                envOrDefault("ENV", "dev"),
		DatabaseURL:        strings.TrimSpace(os.Getenv("DATABASE_URL")),
		RedisURL:           strings.TrimSpace(os.Getenv("REDIS_URL")),
		ObjectStoreBucket:  strings.TrimSpace(os.Getenv("OBJECT_STORE_BUCKET")),
		RemoteOKEnabled:    envBool("REMOTEOK_ENABLED", true),
		GreenhouseBoards:   envList("GREENHOUSE_BOARDS"),
		LeverSites:         envList("LEVER_SITES"),
		AshbyJobBoards:     envList("ASHBY_BOARDS"),
		LinkedInPartnerKey: strings.TrimSpace(os.Getenv("LINKEDIN_PARTNER_KEY")),
		IndeedPartnerKey:   strings.TrimSpace(os.Getenv("INDEED_PARTNER_KEY")),
		ApprovedJobSources: envListOrDefault("APPROVED_JOB_SOURCES", compliance.DefaultApprovedSources()),
		SourceUserAgent:    envOrDefault("SOURCE_USER_AGENT", defaultSourceUserAgent),
	}
}

func envOrDefault(name, fallback string) string {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback
	}
	return value
}

func envBool(name string, fallback bool) bool {
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func envList(name string) []string {
	raw := strings.TrimSpace(os.Getenv(name))
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	seen := make(map[string]struct{}, len(parts))
	for _, part := range parts {
		item := strings.TrimSpace(part)
		if item == "" {
			continue
		}
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		out = append(out, item)
	}
	return out
}

func envListOrDefault(name string, fallback []string) []string {
	items := envList(name)
	if len(items) > 0 {
		return items
	}
	if len(fallback) == 0 {
		return nil
	}
	out := make([]string, len(fallback))
	copy(out, fallback)
	return out
}
