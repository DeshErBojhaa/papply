package main

import (
	"bytes"
	"context"
	"errors"
	"log"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/tamjid/apply/internal/compliance"
	"github.com/tamjid/apply/internal/config"
	"github.com/tamjid/apply/internal/ingest"
	"github.com/tamjid/apply/internal/models"
)

type stubUpserter struct {
	items []models.Job
	err   error
}

func (s *stubUpserter) Upsert(ctx context.Context, job *models.Job) error {
	if s.err != nil {
		return s.err
	}
	if job == nil {
		return errors.New("job is nil")
	}
	s.items = append(s.items, *job)
	return nil
}

type stubSource struct {
	name  string
	jobs  []models.Job
	err   error
	delay time.Duration
}

func (s *stubSource) Name() string {
	return s.name
}

func (s *stubSource) Fetch(ctx context.Context) ([]models.Job, error) {
	if s.delay > 0 {
		select {
		case <-time.After(s.delay):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	if s.err != nil {
		return nil, s.err
	}
	return s.jobs, nil
}

func TestRunWithoutDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "")

	var buf bytes.Buffer
	prevOut := log.Writer()
	prevFlags := log.Flags()
	log.SetOutput(&buf)
	log.SetFlags(0)
	defer func() {
		log.SetOutput(prevOut)
		log.SetFlags(prevFlags)
	}()

	if err := run(context.Background()); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if !strings.Contains(buf.String(), "worker: database disabled (DATABASE_URL not set)") {
		t.Fatalf("unexpected log output: %q", buf.String())
	}
}

func TestRunIngestionCycle_EnforcesApprovedSources(t *testing.T) {
	cfg := &config.Config{
		ApprovedJobSources: []string{"remoteok"},
	}
	sink := &stubUpserter{}
	sources := []ingest.Source{
		&stubSource{
			name: "remoteok",
			jobs: []models.Job{{Source: "remoteok", SourceJobID: "job-1", Description: "include the phrase: \"alpha\""}},
		},
		&stubSource{
			name: "evilboard",
			jobs: []models.Job{{Source: "evilboard", SourceJobID: "job-2"}},
		},
	}

	summary, err := runIngestionCycle(context.Background(), cfg, sink, sources)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if summary.ConfiguredSources != 2 {
		t.Fatalf("expected 2 configured sources, got %d", summary.ConfiguredSources)
	}
	if summary.ApprovedSources != 1 {
		t.Fatalf("expected 1 approved source, got %d", summary.ApprovedSources)
	}
	if !reflect.DeepEqual(summary.BlockedSources, []string{"evilboard"}) {
		t.Fatalf("unexpected blocked sources: %v", summary.BlockedSources)
	}
	if summary.FetchedJobs != 1 || summary.UpsertedJobs != 1 {
		t.Fatalf("unexpected ingestion counts: %+v", summary)
	}
	if len(sink.items) != 1 {
		t.Fatalf("expected 1 upserted item, got %d", len(sink.items))
	}
	if sink.items[0].Source != "remoteok" {
		t.Fatalf("unexpected upserted source: %q", sink.items[0].Source)
	}
	if sink.items[0].IngestedAt.IsZero() {
		t.Fatal("expected ingested timestamp to be set")
	}
}

func TestRunIngestionCycle_IgnoresPartnerAPIStubError(t *testing.T) {
	cfg := &config.Config{
		ApprovedJobSources: []string{"linkedin", "remoteok"},
	}
	sink := &stubUpserter{}
	sources := []ingest.Source{
		&stubSource{name: "linkedin", err: ingest.ErrRequiresPartnerAPI, delay: 1 * time.Millisecond},
		&stubSource{
			name:  "remoteok",
			delay: 5 * time.Millisecond,
			jobs:  []models.Job{{Source: "remoteok", SourceJobID: "job-1"}},
		},
	}

	summary, err := runIngestionCycle(context.Background(), cfg, sink, sources)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if summary.UpsertedJobs != 1 {
		t.Fatalf("expected one upserted job, got %+v", summary)
	}
	if !reflect.DeepEqual(summary.PartnerAPISources, []string{"linkedin"}) {
		t.Fatalf("expected linkedin partner warning, got %v", summary.PartnerAPISources)
	}
}

func TestRunIngestionCycle_ReturnsErrorOnFetchFailure(t *testing.T) {
	cfg := &config.Config{
		ApprovedJobSources: []string{"remoteok"},
	}
	sink := &stubUpserter{}
	sources := []ingest.Source{
		&stubSource{name: "remoteok", err: errors.New("timeout")},
	}

	_, err := runIngestionCycle(context.Background(), cfg, sink, sources)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "timeout") {
		t.Fatalf("expected timeout error, got %v", err)
	}
}

func TestRunIngestionCycle_NoApprovedSources(t *testing.T) {
	cfg := &config.Config{
		ApprovedJobSources: []string{"remoteok"},
	}
	sink := &stubUpserter{}
	sources := []ingest.Source{
		&stubSource{name: "custom"},
	}

	_, err := runIngestionCycle(context.Background(), cfg, sink, sources)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), "no approved sources configured") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestBuildSourcesFromConfig(t *testing.T) {
	cfg := &config.Config{
		RemoteOKEnabled:    true,
		GreenhouseBoards:   []string{"acme"},
		LeverSites:         []string{"globex"},
		AshbyJobBoards:     []string{"initech"},
		LinkedInPartnerKey: "linkedin-key",
		IndeedPartnerKey:   "indeed-key",
		SourceUserAgent:    "test-agent",
	}

	sources := buildSources(cfg, nil)
	if len(sources) != 6 {
		t.Fatalf("expected 6 sources, got %d", len(sources))
	}

	names := make([]string, 0, len(sources))
	for _, source := range sources {
		names = append(names, source.Name())
	}
	sort.Strings(names)

	want := []string{"ashby", "greenhouse", "indeed", "lever", "linkedin", "remoteok"}
	if !reflect.DeepEqual(names, want) {
		t.Fatalf("unexpected source names: got=%v want=%v", names, want)
	}
}

func TestFilterApprovedSources(t *testing.T) {
	policy := compliance.New(compliance.WithApprovedSources([]string{"remoteok"}))
	sources := []ingest.Source{
		&stubSource{name: "remoteok"},
		&stubSource{name: "custom"},
		&stubSource{name: "custom"},
	}

	approved, blocked := filterApprovedSources(policy, sources)
	if len(approved) != 1 || approved[0].Name() != "remoteok" {
		t.Fatalf("unexpected approved sources: %v", approved)
	}
	if !reflect.DeepEqual(blocked, []string{"custom"}) {
		t.Fatalf("unexpected blocked sources: %v", blocked)
	}
}
