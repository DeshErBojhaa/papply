package remoteok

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

func liveUserAgent() string {
	if ua := strings.TrimSpace(os.Getenv("APPLY_LIVE_USER_AGENT")); ua != "" {
		return ua
	}
	return "apply-live-test"
}

func TestClientFetch_Live(t *testing.T) {
	requireLive(t)
	client := NewClient(&http.Client{Timeout: 20 * time.Second})
	client.UserAgent = liveUserAgent()

	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	jobs, err := client.Fetch(ctx)
	if err != nil {
		t.Fatalf("live fetch failed: %v", err)
	}
	if len(jobs) == 0 {
		t.Fatal("expected at least one job from remoteok")
	}
	for _, job := range jobs {
		if job.Source != "remoteok" {
			t.Fatalf("unexpected source: %q", job.Source)
		}
		if job.SourceJobID == "" {
			t.Fatal("expected source job id")
		}
		if job.Title == "" {
			t.Fatal("expected title to be set")
		}
		if job.Company == "" {
			t.Fatal("expected company to be set")
		}
		if job.RemoteType != "remote" {
			t.Fatalf("expected remote type, got %q", job.RemoteType)
		}
		if job.PostedAt != nil && job.PostedAt.Location() != time.UTC {
			t.Fatalf("expected PostedAt in UTC, got %v", job.PostedAt.Location())
		}
	}
}
