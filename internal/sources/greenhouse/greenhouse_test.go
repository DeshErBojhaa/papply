package greenhouse

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type roundTripper func(*http.Request) (*http.Response, error)

func (rt roundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	return rt(req)
}

func newResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Body:       io.NopCloser(strings.NewReader(body)),
		Header:     make(http.Header),
	}
}

func TestResolveLocation(t *testing.T) {
	item := jobItem{Location: location{Name: "Remote"}}
	if got := resolveLocation(item); got != "Remote" {
		t.Fatalf("expected location Remote, got %q", got)
	}

	item = jobItem{Offices: []office{{Name: "NYC"}, {Location: "Berlin"}}}
	if got := resolveLocation(item); got != "NYC | Berlin" {
		t.Fatalf("expected office location, got %q", got)
	}
}

func TestNewClient_DefaultHTTP(t *testing.T) {
	client := NewClient(nil, []Board{{Token: "acme"}})
	if client.HTTP == nil {
		t.Fatal("expected default http client")
	}
	if client.HTTP.Timeout != 20*time.Second {
		t.Fatalf("expected 20s timeout, got %v", client.HTTP.Timeout)
	}
	if client.Name() != "greenhouse" {
		t.Fatalf("unexpected name: %q", client.Name())
	}
}

func TestParseGreenhouseTime(t *testing.T) {
	if parseGreenhouseTime("") != nil {
		t.Fatal("expected nil for empty value")
	}
	if parseGreenhouseTime("not-a-date") != nil {
		t.Fatal("expected nil for invalid value")
	}
	parsed := parseGreenhouseTime("2024-01-02T03:04:05Z")
	if parsed == nil {
		t.Fatal("expected parsed time")
	}
	if parsed.Location() != time.UTC {
		t.Fatal("expected UTC time")
	}
}

func TestClientFetch_NoBoards(t *testing.T) {
	client := NewClient(nil, nil)
	_, err := client.Fetch(context.Background())
	if err == nil || !strings.Contains(err.Error(), "no boards configured") {
		t.Fatalf("expected no boards error, got %v", err)
	}
}

func TestClientFetch_Success(t *testing.T) {
	payload := `{"jobs":[{"id":123,"title":"Engineer","location":{"name":"Remote"},"absolute_url":"https://example.com/jobs/123","updated_at":"2024-01-02T03:04:05Z","content":"desc"},{"id":456,"title":"Designer","location":{"name":""},"offices":[{"name":"NYC"},{"location":"Berlin"}],"absolute_url":"https://example.com/jobs/456","updated_at":"bad time","content":"more"}]}`
	client := NewClient(&http.Client{Transport: roundTripper(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodGet {
			return nil, errors.New("unexpected method")
		}
		if req.URL.Host != "boards-api.greenhouse.io" {
			return nil, errors.New("unexpected host")
		}
		if req.URL.Path != "/v1/boards/acme/jobs" {
			return nil, errors.New("unexpected path")
		}
		if req.URL.RawQuery != "content=true" {
			return nil, errors.New("unexpected query")
		}
		if req.Header.Get("User-Agent") != "test-agent" {
			return nil, errors.New("unexpected user-agent")
		}
		return newResponse(http.StatusOK, payload), nil
	})}, []Board{{Token: "acme", CompanyName: "Acme Corp"}})
	client.UserAgent = "test-agent"

	jobs, err := client.Fetch(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(jobs) != 2 {
		t.Fatalf("expected 2 jobs, got %d", len(jobs))
	}
	if jobs[0].Company != "Acme Corp" {
		t.Fatalf("expected company name, got %q", jobs[0].Company)
	}
	if jobs[0].SourceJobID != "123" {
		t.Fatalf("expected source job id 123, got %q", jobs[0].SourceJobID)
	}
	if jobs[0].Location != "Remote" {
		t.Fatalf("unexpected location: %q", jobs[0].Location)
	}
	if jobs[0].PostedAt == nil {
		t.Fatal("expected posted time")
	}
	if jobs[1].Location != "NYC | Berlin" {
		t.Fatalf("unexpected location: %q", jobs[1].Location)
	}
	if jobs[1].PostedAt != nil {
		t.Fatal("expected nil posted time for invalid timestamp")
	}
}

func TestClientFetch_StatusError(t *testing.T) {
	client := NewClient(&http.Client{Transport: roundTripper(func(req *http.Request) (*http.Response, error) {
		return newResponse(http.StatusInternalServerError, `{}`), nil
	})}, []Board{{Token: "acme"}})

	_, err := client.Fetch(context.Background())
	if err == nil || !strings.Contains(err.Error(), "status 500") {
		t.Fatalf("expected status error, got %v", err)
	}
}
