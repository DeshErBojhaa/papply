package ingest

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/tamjid/apply/internal/models"
)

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

func TestRunnerRun_NoSources(t *testing.T) {
	runner := Runner{}
	jobs, err := runner.Run(context.Background())
	if err == nil {
		t.Fatal("expected error for no sources")
	}
	if jobs != nil {
		t.Fatalf("expected nil jobs, got %v", jobs)
	}
}

func TestRunnerRun_MixesErrorsAndSuccess(t *testing.T) {
	boom := errors.New("boom")
	good := &stubSource{
		name:  "good",
		jobs:  []models.Job{{Description: "include the phrase: \"alpha\""}},
		delay: 10 * time.Millisecond,
	}
	bad := &stubSource{
		name:  "bad",
		err:   boom,
		delay: 2 * time.Millisecond,
	}

	runner := Runner{Sources: []Source{good, bad}}
	jobs, err := runner.Run(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
	if err.Error() != "bad: boom" {
		t.Fatalf("unexpected error: %v", err)
	}
	if !errors.Is(err, boom) {
		t.Fatalf("expected wrapped boom error, got %v", err)
	}
	if len(jobs) != 1 {
		t.Fatalf("expected 1 job, got %d", len(jobs))
	}
	if jobs[0].IngestedAt.IsZero() {
		t.Fatal("expected IngestedAt to be set")
	}
	if len(jobs[0].RequiredPhrases) != 1 || jobs[0].RequiredPhrases[0] != "alpha" {
		t.Fatalf("unexpected required phrases: %v", jobs[0].RequiredPhrases)
	}
}

func TestRunnerRun_PrefersNonPartnerError(t *testing.T) {
	partner := &stubSource{
		name:  "linkedin",
		err:   ErrRequiresPartnerAPI,
		delay: 1 * time.Millisecond,
	}
	boom := errors.New("network timeout")
	bad := &stubSource{
		name:  "remoteok",
		err:   boom,
		delay: 5 * time.Millisecond,
	}

	runner := Runner{Sources: []Source{partner, bad}}
	jobs, err := runner.Run(context.Background())
	if err == nil {
		t.Fatal("expected error")
	}
	if len(jobs) != 0 {
		t.Fatalf("expected no jobs, got %d", len(jobs))
	}
	if !errors.Is(err, boom) {
		t.Fatalf("expected non-partner error to win, got %v", err)
	}
}
