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
	if got := resolveLocation(&item); got != "Remote" {
		t.Fatalf("expected location Remote, got %q", got)
	}

	item = jobItem{Offices: []office{{Name: "NYC"}, {Location: "Berlin"}}}
	if got := resolveLocation(&item); got != "NYC | Berlin" {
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
	payloads := map[string]string{
		"/v1/boards/acme/jobs": `{"jobs":[{"id":101,"title":"Senior Software Engineer","location":{"name":"Remote - North America"},"absolute_url":"https://boards.greenhouse.io/acme/jobs/101","updated_at":"2024-01-02T03:04:05Z","content":"<p>Build systems</p>","departments":[{"name":"Engineering"}],"offices":[{"name":"Remote"}]},{"id":102,"title":"Product Designer","location":{"name":""},"offices":[{"name":"New York, NY"},{"location":"Berlin, DE"}],"absolute_url":"https://boards.greenhouse.io/acme/jobs/102","updated_at":"bad time","content":"<p>Design things</p>"}]}`,
		"/v1/boards/beta/jobs": `{"jobs":[{"id":201,"title":"Data Engineer","location":{"name":"Toronto, ON"},"absolute_url":"https://boards.greenhouse.io/beta/jobs/201","updated_at":"2024-02-10T11:12:13Z","content":"<p>Data stack</p>","departments":[{"name":"Data"}],"offices":[{"location":"Toronto"}]}]}`,
	}
	client := NewClient(&http.Client{Transport: roundTripper(func(req *http.Request) (*http.Response, error) {
		if req.Method != http.MethodGet {
			return nil, errors.New("unexpected method")
		}
		if req.URL.Host != "boards-api.greenhouse.io" {
			return nil, errors.New("unexpected host")
		}
		if req.URL.RawQuery != "content=true" {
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
	})}, []Board{{Token: "acme", CompanyName: "Acme Corp"}, {Token: "beta"}})
	client.UserAgent = "test-agent"

	jobs, err := client.Fetch(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(jobs) != 3 {
		t.Fatalf("expected 3 jobs, got %d", len(jobs))
	}
	if jobs[0].Source != "greenhouse" {
		t.Fatalf("expected greenhouse source, got %q", jobs[0].Source)
	}
	if jobs[0].Company != "Acme Corp" {
		t.Fatalf("expected company name, got %q", jobs[0].Company)
	}
	if jobs[0].SourceJobID != "101" {
		t.Fatalf("expected source job id 101, got %q", jobs[0].SourceJobID)
	}
	if jobs[0].Title != "Senior Software Engineer" {
		t.Fatalf("unexpected title: %q", jobs[0].Title)
	}
	if jobs[0].Location != "Remote - North America" {
		t.Fatalf("unexpected location: %q", jobs[0].Location)
	}
	if jobs[0].PostedAt == nil {
		t.Fatal("expected posted time")
	}
	if jobs[0].ApplyURL != jobs[0].URL {
		t.Fatalf("expected apply url to match url, got %q", jobs[0].ApplyURL)
	}
	if jobs[1].Location != "New York, NY | Berlin, DE" {
		t.Fatalf("unexpected location: %q", jobs[1].Location)
	}
	if jobs[1].PostedAt != nil {
		t.Fatal("expected nil posted time for invalid timestamp")
	}
	if jobs[2].Company != "beta" {
		t.Fatalf("expected company fallback to token, got %q", jobs[2].Company)
	}
	if jobs[2].Location != "Toronto, ON" {
		t.Fatalf("unexpected location: %q", jobs[2].Location)
	}
	if jobs[2].PostedAt == nil {
		t.Fatal("expected posted time for board beta")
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

func TestClientFetch_InvalidJSON(t *testing.T) {
	client := NewClient(&http.Client{Transport: roundTripper(func(req *http.Request) (*http.Response, error) {
		return newResponse(http.StatusOK, `{"jobs":[`), nil
	})}, []Board{{Token: "acme"}})

	_, err := client.Fetch(context.Background())
	if err == nil {
		t.Fatal("expected json error")
	}
}
