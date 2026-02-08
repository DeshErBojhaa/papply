package ingest

import (
	"testing"
	"time"

	"github.com/tamjid/apply/internal/models"
)

func TestEnrichJob_NoJob(t *testing.T) {
	EnrichJob(nil)
}

func TestEnrichJob_SetsFields(t *testing.T) {
	job := &models.Job{
		Description: "include the phrase: " + "\"quick fox\"",
		Location:    "Remote - US",
	}
	before := time.Now().UTC()
	EnrichJob(job)
	after := time.Now().UTC()

	if len(job.RequiredPhrases) != 1 || job.RequiredPhrases[0] != "quick fox" {
		t.Fatalf("unexpected required phrases: %v", job.RequiredPhrases)
	}
	if job.IngestedAt.IsZero() {
		t.Fatal("expected IngestedAt to be set")
	}
	if job.IngestedAt.Before(before) || job.IngestedAt.After(after) {
		t.Fatalf("IngestedAt not within expected range: %v", job.IngestedAt)
	}
	if job.RemoteType != "remote" {
		t.Fatalf("expected RemoteType remote, got %q", job.RemoteType)
	}
}

func TestEnrichJob_DoesNotOverrideRemoteType(t *testing.T) {
	job := &models.Job{
		Location:   "Remote",
		RemoteType: "hybrid",
	}
	EnrichJob(job)
	if job.RemoteType != "hybrid" {
		t.Fatalf("expected RemoteType to remain hybrid, got %q", job.RemoteType)
	}
}
