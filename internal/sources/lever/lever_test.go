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
	payload := `[{"id":"abc","text":"Engineer","description":"<p>html</p>","descriptionPlain":"plain","hostedUrl":"https://lever.co/abc","applyUrl":"https://apply/abc","createdAt":1700000000000,"categories":{"location":"Remote","commitment":"Full-time","level":"Senior"},"tags":["go"]},{"id":"def","text":"Designer","description":"html-only","descriptionPlain":"","hostedUrl":"https://lever.co/def","applyUrl":"https://apply/def","createdAt":0,"categories":{"location":"NYC","commitment":"Contract","level":""},"tags":[]}]`
	client := NewClient(&http.Client{Transport: roundTripper(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodGet {
			return nil, errors.New("unexpected method")
		}
		if req.URL.Host != "api.lever.co" {
			return nil, errors.New("unexpected host")
		}
		if req.URL.Path != "/v0/postings/acme" {
			return nil, errors.New("unexpected path")
		}
		if req.URL.RawQuery != "mode=json" {
			return nil, errors.New("unexpected query")
		}
		if req.Header.Get("User-Agent") != "test-agent" {
			return nil, errors.New("unexpected user-agent")
		}
		return newResponse(http.StatusOK, payload), nil
	})}, []Site{{Slug: "acme", CompanyName: ""}})
	client.UserAgent = "test-agent"

	jobs, err := client.Fetch(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(jobs) != 2 {
		t.Fatalf("expected 2 jobs, got %d", len(jobs))
	}
	if jobs[0].Company != "acme" {
		t.Fatalf("expected company to fallback to slug, got %q", jobs[0].Company)
	}
	if jobs[0].Description != "plain" {
		t.Fatalf("expected descriptionPlain to win, got %q", jobs[0].Description)
	}
	if jobs[0].PostedAt == nil {
		t.Fatal("expected posted time")
	}
	if !jobs[0].PostedAt.Equal(time.Unix(1700000000, 0).UTC()) {
		t.Fatalf("unexpected posted time: %v", jobs[0].PostedAt)
	}
	if jobs[1].Description != "html-only" {
		t.Fatalf("expected description fallback, got %q", jobs[1].Description)
	}
	if jobs[1].PostedAt != nil {
		t.Fatal("expected nil posted time for createdAt 0")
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
