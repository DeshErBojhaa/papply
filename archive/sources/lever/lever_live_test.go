package lever

import (
	"context"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

func requireLive(t *testing.T) {
	t.Helper()
	if os.Getenv("RUN_LIVE_TESTS") != "1" {
		t.Skip("set RUN_LIVE_TESTS=1 to enable live tests")
	}
}

func envList(t *testing.T, name string) []string {
	t.Helper()
	raw := strings.Split(os.Getenv(name), ",")
	items := make([]string, 0, len(raw))
	for _, value := range raw {
		value = strings.TrimSpace(value)
		if value != "" {
			items = append(items, value)
		}
	}
	if len(items) == 0 {
		t.Skipf("set %s to a comma-separated list of site slugs", name)
	}
	if len(items) > 3 {
		items = items[:3]
	}
	return items
}

func liveUserAgent() string {
	if ua := strings.TrimSpace(os.Getenv("APPLY_LIVE_USER_AGENT")); ua != "" {
		return ua
	}
	return "apply-live-test"
}

func TestClientFetch_Live(t *testing.T) {
	requireLive(t)
	sites := envList(t, "LEVER_SITES")
	cfg := make([]Site, 0, len(sites))
	for _, slug := range sites {
		cfg = append(cfg, Site{Slug: slug})
	}

	client := NewClient(&http.Client{Timeout: 20 * time.Second}, cfg)
	client.UserAgent = liveUserAgent()

	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	jobs, err := client.Fetch(ctx)
	if err != nil {
		t.Fatalf("live fetch failed: %v", err)
	}
	if len(jobs) == 0 {
		t.Log("no jobs returned; site may be empty")
		return
	}
	for _, job := range jobs {
		if job.Source != "lever" {
			t.Fatalf("unexpected source: %q", job.Source)
		}
		if job.SourceJobID == "" {
			t.Fatal("expected source job id")
		}
		if job.URL == "" {
			t.Fatal("expected url to be set")
		}
		if job.Title == "" {
			t.Fatal("expected title to be set")
		}
		if job.PostedAt != nil && job.PostedAt.Location() != time.UTC {
			t.Fatalf("expected PostedAt in UTC, got %v", job.PostedAt.Location())
		}
	}
}
