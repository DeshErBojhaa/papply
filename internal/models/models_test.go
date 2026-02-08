package models

import "testing"

func TestZeroValues(t *testing.T) {
	var job Job
	if job.PostedAt != nil {
		t.Fatal("expected Job.PostedAt to be nil")
	}
	if !job.IngestedAt.IsZero() {
		t.Fatal("expected Job.IngestedAt to be zero")
	}

	var user User
	if !user.CreatedAt.IsZero() || !user.UpdatedAt.IsZero() {
		t.Fatal("expected User timestamps to be zero")
	}

	var resume Resume
	if !resume.CreatedAt.IsZero() || !resume.UpdatedAt.IsZero() {
		t.Fatal("expected Resume timestamps to be zero")
	}

	var app Application
	if app.SubmittedAt != nil {
		t.Fatal("expected Application.SubmittedAt to be nil")
	}
	if app.FormAnswers != nil {
		t.Fatal("expected Application.FormAnswers to be nil")
	}

	var event ApplicationEvent
	if !event.CreatedAt.IsZero() {
		t.Fatal("expected ApplicationEvent.CreatedAt to be zero")
	}
}
