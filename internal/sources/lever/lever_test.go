package lever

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

func TestClientFetch_NoSites(t *testing.T) {
	client := NewClient(nil, nil)
	_, err := client.Fetch(context.Background())
	if err == nil || !strings.Contains(err.Error(), "no sites configured") {
		t.Fatalf("expected no sites error, got %v", err)
	}
}

func TestNewClient_DefaultHTTP(t *testing.T) {
	client := NewClient(nil, []Site{{Slug: "acme"}})
	if client.HTTP == nil {
		t.Fatal("expected default http client")
	}
	if client.HTTP.Timeout != 20*time.Second {
		t.Fatalf("expected 20s timeout, got %v", client.HTTP.Timeout)
	}
	if client.Name() != "lever" {
		t.Fatalf("unexpected name: %q", client.Name())
	}
}

func TestClientFetch_Success(t *testing.T) {
	payloads := map[string]string{
		"/v0/postings/acme":   `[{"id":"acme-123","text":"Backend Engineer","description":"<p>HTML</p>","descriptionPlain":"Plain text","hostedUrl":"https://jobs.lever.co/acme/acme-123","applyUrl":"https://jobs.lever.co/acme/acme-123/apply","createdAt":1700000000000,"categories":{"location":"Remote - US","commitment":"Full-time","level":"Senior","team":"Platform"},"tags":["go","aws"]},{"id":"acme-124","text":"Product Designer","description":"HTML-only","descriptionPlain":"","hostedUrl":"https://jobs.lever.co/acme/acme-124","applyUrl":"https://jobs.lever.co/acme/acme-124/apply","createdAt":0,"categories":{"location":"New York, NY","commitment":"Contract","level":"","team":"Design"},"tags":[]}]`,
		"/v0/postings/globex": `[{"id":"globex-201","text":"Data Scientist","description":"<p>ML</p>","descriptionPlain":"ML role","hostedUrl":"https://jobs.lever.co/globex/globex-201","applyUrl":"https://jobs.lever.co/globex/globex-201/apply","createdAt":1700000100000,"categories":{"location":"Toronto, ON","commitment":"Full-time","level":"Mid","team":"Data"},"tags":["python","ml"]}]`,
	}
	client := NewClient(&http.Client{Transport: roundTripper(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodGet {
			return nil, errors.New("unexpected method")
		}
		if req.URL.Host != "api.lever.co" {
			return nil, errors.New("unexpected host")
		}
		if req.URL.RawQuery != "mode=json" {
			return nil, errors.New("unexpected query")
		}
		if req.Header.Get("User-Agent") != "test-agent" {
			return nil, errors.New("unexpected user-agent")
		}
		body, ok := payloads[req.URL.Path]
		if !ok {
			return nil, errors.New("unexpected path")
		}
		return newResponse(http.StatusOK, body), nil
	})}, []Site{{Slug: "acme", CompanyName: "Acme Inc"}, {Slug: "globex"}})
	client.UserAgent = "test-agent"

	jobs, err := client.Fetch(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(jobs) != 3 {
		t.Fatalf("expected 3 jobs, got %d", len(jobs))
	}
	if jobs[0].Source != "lever" {
		t.Fatalf("expected lever source, got %q", jobs[0].Source)
	}
	if jobs[0].Company != "Acme Inc" {
		t.Fatalf("expected company to be Acme Inc, got %q", jobs[0].Company)
	}
	if jobs[0].Description != "Plain text" {
		t.Fatalf("expected descriptionPlain to win, got %q", jobs[0].Description)
	}
	if jobs[0].EmploymentType != "Full-time" {
		t.Fatalf("unexpected employment type: %q", jobs[0].EmploymentType)
	}
	if jobs[0].Seniority != "Senior" {
		t.Fatalf("unexpected seniority: %q", jobs[0].Seniority)
	}
	if jobs[0].Location != "Remote - US" {
		t.Fatalf("unexpected location: %q", jobs[0].Location)
	}
	if len(jobs[0].Tags) != 2 {
		t.Fatalf("expected tags to be preserved, got %v", jobs[0].Tags)
	}
	if jobs[0].PostedAt == nil {
		t.Fatal("expected posted time")
	}
	if !jobs[0].PostedAt.Equal(time.Unix(1700000000, 0).UTC()) {
		t.Fatalf("unexpected posted time: %v", jobs[0].PostedAt)
	}
	if jobs[1].Description != "HTML-only" {
		t.Fatalf("expected description fallback, got %q", jobs[1].Description)
	}
	if jobs[1].PostedAt != nil {
		t.Fatal("expected nil posted time for createdAt 0")
	}
	if jobs[2].Company != "globex" {
		t.Fatalf("expected company to fallback to slug, got %q", jobs[2].Company)
	}
	if jobs[2].Title != "Data Scientist" {
		t.Fatalf("unexpected title: %q", jobs[2].Title)
	}
	if jobs[2].PostedAt == nil {
		t.Fatal("expected posted time for globex job")
	}
}

func TestClientFetch_StatusError(t *testing.T) {
	client := NewClient(&http.Client{Transport: roundTripper(func(req *http.Request) (*http.Response, error) {
		return newResponse(http.StatusBadGateway, `{}`), nil
	})}, []Site{{Slug: "acme"}})

	_, err := client.Fetch(context.Background())
	if err == nil || !strings.Contains(err.Error(), "status 502") {
		t.Fatalf("expected status error, got %v", err)
	}
}

func TestClientFetch_InvalidJSON(t *testing.T) {
	client := NewClient(&http.Client{Transport: roundTripper(func(req *http.Request) (*http.Response, error) {
		return newResponse(http.StatusOK, `[`), nil
	})}, []Site{{Slug: "acme"}})

	_, err := client.Fetch(context.Background())
	if err == nil {
		t.Fatal("expected json error")
	}
}
