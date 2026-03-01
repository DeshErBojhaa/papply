package remoteok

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

func TestParseRemoteOKTime(t *testing.T) {
	item := apiItem{Epoch: 1700000000}
	parsed := parseRemoteOKTime(&item)
	if parsed == nil || !parsed.Equal(time.Unix(1700000000, 0).UTC()) {
		t.Fatalf("unexpected parsed time: %v", parsed)
	}

	item = apiItem{Date: "2024-01-02"}
	parsed = parseRemoteOKTime(&item)
	if parsed == nil || parsed.Location() != time.UTC {
		t.Fatalf("expected parsed date in UTC, got %v", parsed)
	}

	item = apiItem{Date: "2024-01-02 15:04:05"}
	parsed = parseRemoteOKTime(&item)
	if parsed == nil || parsed.Location() != time.UTC {
		t.Fatalf("expected parsed datetime in UTC, got %v", parsed)
	}

	item = apiItem{Date: "not-a-date"}
	if parseRemoteOKTime(&item) != nil {
		t.Fatal("expected nil for invalid date")
	}
}

func TestNewClient_DefaultHTTP(t *testing.T) {
	client := NewClient(nil)
	if client.HTTP == nil {
		t.Fatal("expected default http client")
	}
	if client.HTTP.Timeout != 20*time.Second {
		t.Fatalf("expected 20s timeout, got %v", client.HTTP.Timeout)
	}
	if client.Name() != "remoteok" {
		t.Fatalf("unexpected name: %q", client.Name())
	}
}

func TestClientFetch_Success(t *testing.T) {
	payload := `[{"id":0,"legal":"Remote OK data","date":"2024-01-01"},{"id":321,"position":"Backend Engineer","company":"Acme","location":"Worldwide","tags":["go","aws"],"url":"https://remoteok.com/remote-jobs/321","apply_url":"","description":"desc","epoch":1700000000},{"id":322,"position":"","company":"Skip"},{"id":323,"position":"QA Engineer","company":"Skip","legal":"1"},{"id":324,"position":"Data Engineer","company":"Globex","location":"US","tags":["python"],"url":"https://remoteok.com/remote-jobs/324","apply_url":"https://apply/324","description":"desc2","date":"2024-01-02 15:04:05"}]`
	client := NewClient(&http.Client{Transport: roundTripper(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodGet {
			return nil, errors.New("unexpected method")
		}
		if req.URL.String() != apiURL {
			return nil, errors.New("unexpected url")
		}
		if req.Header.Get("User-Agent") != "test-agent" {
			return nil, errors.New("unexpected user-agent")
		}
		return newResponse(http.StatusOK, payload), nil
	})})
	client.UserAgent = "test-agent"

	jobs, err := client.Fetch(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(jobs) != 2 {
		t.Fatalf("expected 2 jobs, got %d", len(jobs))
	}
	if jobs[0].ApplyURL != jobs[0].URL {
		t.Fatalf("expected ApplyURL fallback, got %q", jobs[0].ApplyURL)
	}
	if jobs[0].RemoteType != "remote" {
		t.Fatalf("expected RemoteType remote, got %q", jobs[0].RemoteType)
	}
	if jobs[0].Location != "Worldwide" {
		t.Fatalf("unexpected location: %q", jobs[0].Location)
	}
	if jobs[0].Title != "Backend Engineer" {
		t.Fatalf("unexpected title: %q", jobs[0].Title)
	}
	if jobs[0].PostedAt == nil {
		t.Fatal("expected posted time")
	}
	if jobs[1].ApplyURL != "https://apply/324" {
		t.Fatalf("unexpected apply url: %q", jobs[1].ApplyURL)
	}
	if jobs[1].Company != "Globex" {
		t.Fatalf("unexpected company: %q", jobs[1].Company)
	}
	if jobs[1].PostedAt == nil {
		t.Fatal("expected posted time from date")
	}
}

func TestClientFetch_StatusError(t *testing.T) {
	client := NewClient(&http.Client{Transport: roundTripper(func(req *http.Request) (*http.Response, error) {
		return newResponse(http.StatusServiceUnavailable, `{}`), nil
	})})

	_, err := client.Fetch(context.Background())
	if err == nil || !strings.Contains(err.Error(), "status 503") {
		t.Fatalf("expected status error, got %v", err)
	}
}

func TestClientFetch_InvalidJSON(t *testing.T) {
	client := NewClient(&http.Client{Transport: roundTripper(func(req *http.Request) (*http.Response, error) {
		return newResponse(http.StatusOK, `[`), nil
	})})

	_, err := client.Fetch(context.Background())
	if err == nil {
		t.Fatal("expected json error")
	}
}
