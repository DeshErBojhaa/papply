package ashby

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

func TestSourceID(t *testing.T) {
	item := job{JobURL: "https://jobs/1"}
	if got := sourceID(&item); got != "https://jobs/1" {
		t.Fatalf("unexpected source id: %q", got)
	}
	item = job{ApplyURL: "https://apply/1"}
	if got := sourceID(&item); got != "https://apply/1" {
		t.Fatalf("unexpected source id: %q", got)
	}
	item = job{Title: "Engineer", Location: "NYC"}
	if got := sourceID(&item); got != "Engineer:NYC" {
		t.Fatalf("unexpected source id: %q", got)
	}
}

func TestRemoteType(t *testing.T) {
	if got := remoteType(true, ""); got != "remote" {
		t.Fatalf("expected remote, got %q", got)
	}
	if got := remoteType(false, "Remote - US"); got != "remote" {
		t.Fatalf("expected remote, got %q", got)
	}
	if got := remoteType(false, "Onsite"); got != "" {
		t.Fatalf("expected empty, got %q", got)
	}
}

func TestParseAshbyTime(t *testing.T) {
	if parseAshbyTime("") != nil {
		t.Fatal("expected nil for empty value")
	}
	if parseAshbyTime("bad") != nil {
		t.Fatal("expected nil for invalid value")
	}
	parsed := parseAshbyTime("2024-01-02T03:04:05Z")
	if parsed == nil {
		t.Fatal("expected parsed time")
	}
	if parsed.Location() != time.UTC {
		t.Fatal("expected UTC time")
	}
}

func TestNewClient_DefaultHTTP(t *testing.T) {
	client := NewClient(nil, []JobBoard{{Name: "acme"}})
	if client.HTTP == nil {
		t.Fatal("expected default http client")
	}
	if client.HTTP.Timeout != 20*time.Second {
		t.Fatalf("expected 20s timeout, got %v", client.HTTP.Timeout)
	}
	if client.Name() != "ashby" {
		t.Fatalf("unexpected name: %q", client.Name())
	}
}

func TestClientFetch_NoBoards(t *testing.T) {
	client := NewClient(nil, nil)
	_, err := client.Fetch(context.Background())
	if err == nil || !strings.Contains(err.Error(), "no job boards configured") {
		t.Fatalf("expected no boards error, got %v", err)
	}
}

func TestClientFetch_Success(t *testing.T) {
	payloads := map[string]string{
		"/posting-api/job-board/acme": `{"jobs":[{"title":"Senior Engineer","location":"Remote - US","isRemote":false,"department":"Eng","team":"Platform","employmentType":"Full-time","description":"<p>HTML</p>","descriptionPlain":"","jobUrl":"","applyUrl":"https://apply/1","publishedAt":"2024-01-02T03:04:05Z"},{"title":"Designer","location":"NYC","isRemote":true,"department":"Design","team":"UX","employmentType":"Contract","description":"html","descriptionPlain":"plain","jobUrl":"https://jobs/2","applyUrl":"","publishedAt":"bad"}]}`,
		"/posting-api/job-board/nova": `{"jobs":[{"title":"Data Analyst","location":"Toronto, ON","isRemote":false,"department":"Data","team":"Analytics","employmentType":"Full-time","description":"<p>Analyze</p>","descriptionPlain":"Analyze data","jobUrl":"https://jobs/3","applyUrl":"https://apply/3","publishedAt":"2024-02-10T11:12:13Z"}]}`,
	}
	client := NewClient(&http.Client{Transport: roundTripper(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodGet {
			return nil, errors.New("unexpected method")
		}
		if req.URL.Host != "api.ashbyhq.com" {
			return nil, errors.New("unexpected host")
		}
		if req.URL.RawQuery != "includeCompensation=false" {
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
	})}, []JobBoard{{Name: "acme", CompanyName: "Acme Corp"}, {Name: "nova"}})
	client.UserAgent = "test-agent"

	jobs, err := client.Fetch(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(jobs) != 3 {
		t.Fatalf("expected 3 jobs, got %d", len(jobs))
	}
	if jobs[0].Source != "ashby" {
		t.Fatalf("expected ashby source, got %q", jobs[0].Source)
	}
	if jobs[0].Company != "Acme Corp" {
		t.Fatalf("expected company to be Acme Corp, got %q", jobs[0].Company)
	}
	if jobs[0].RemoteType != "remote" {
		t.Fatalf("expected remote type, got %q", jobs[0].RemoteType)
	}
	if jobs[0].SourceJobID != "https://apply/1" {
		t.Fatalf("unexpected source job id: %q", jobs[0].SourceJobID)
	}
	if jobs[0].URL != "https://apply/1" {
		t.Fatalf("expected URL fallback to apply url, got %q", jobs[0].URL)
	}
	if jobs[0].PostedAt == nil {
		t.Fatal("expected posted time")
	}
	if jobs[1].Description != "plain" {
		t.Fatalf("expected descriptionPlain to win, got %q", jobs[1].Description)
	}
	if jobs[1].PostedAt != nil {
		t.Fatal("expected nil posted time for invalid timestamp")
	}
	if jobs[2].Company != "nova" {
		t.Fatalf("expected company fallback to board name, got %q", jobs[2].Company)
	}
	if jobs[2].RemoteType != "" {
		t.Fatalf("expected non-remote type, got %q", jobs[2].RemoteType)
	}
	if jobs[2].PostedAt == nil {
		t.Fatal("expected posted time for nova job")
	}
}

func TestClientFetch_StatusError(t *testing.T) {
	client := NewClient(&http.Client{Transport: roundTripper(func(req *http.Request) (*http.Response, error) {
		return newResponse(http.StatusBadRequest, `{}`), nil
	})}, []JobBoard{{Name: "acme"}})

	_, err := client.Fetch(context.Background())
	if err == nil || !strings.Contains(err.Error(), "status 400") {
		t.Fatalf("expected status error, got %v", err)
	}
}

func TestClientFetch_InvalidJSON(t *testing.T) {
	client := NewClient(&http.Client{Transport: roundTripper(func(req *http.Request) (*http.Response, error) {
		return newResponse(http.StatusOK, `{"jobs":[`), nil
	})}, []JobBoard{{Name: "acme"}})

	_, err := client.Fetch(context.Background())
	if err == nil {
		t.Fatal("expected json error")
	}
}
