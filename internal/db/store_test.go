package db

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/tamjid/apply/internal/models"
)

func openTestStore(t *testing.T) *Store {
	t.Helper()
	if testDBURL == "" {
		t.Fatal("test database url not initialized")
	}
	ctx := context.Background()
	var conn *DB
	var err error
	for attempt := 0; attempt < 6; attempt++ {
		conn, err = OpenURL(ctx, testDBURL)
		if err == nil {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := conn.Migrate(ctx); err != nil {
		_ = conn.Close()
		t.Fatalf("migrate: %v", err)
	}
	store := conn.Store()
	if err := truncateTables(ctx, store); err != nil {
		_ = conn.Close()
		t.Fatalf("truncate: %v", err)
	}
	t.Cleanup(func() {
		_ = conn.Close()
	})
	return store
}

func truncateTables(ctx context.Context, store *Store) error {
	_, err := store.DB().ExecContext(ctx, `
		TRUNCATE application_events, applications, resumes, jobs, users
		RESTART IDENTITY CASCADE;
	`)
	return err
}

func TestStoreUserLifecycle(t *testing.T) {
	store := openTestStore(t)
	ctx := context.Background()

	user := &models.User{
		Email:          "user@example.com",
		PlanTier:       "free",
		Region:         "us",
		PreferredRoles: []string{"Engineer", "Backend"},
		RemoteOnly:     true,
	}
	if err := store.CreateUser(ctx, user); err != nil {
		t.Fatalf("create user: %v", err)
	}
	if user.ID == "" {
		t.Fatal("expected user ID to be set")
	}

	got, err := store.GetUser(ctx, user.ID)
	if err != nil {
		t.Fatalf("get user: %v", err)
	}
	if got.Email != user.Email || got.PlanTier != user.PlanTier || got.Region != user.Region || got.RemoteOnly != user.RemoteOnly {
		t.Fatalf("user mismatch: %+v", got)
	}
	if !reflect.DeepEqual(got.PreferredRoles, user.PreferredRoles) {
		t.Fatalf("preferred roles mismatch: %+v", got.PreferredRoles)
	}

	byEmail, err := store.GetUserByEmail(ctx, user.Email)
	if err != nil {
		t.Fatalf("get user by email: %v", err)
	}
	if byEmail.ID != user.ID {
		t.Fatalf("expected same user id, got %q", byEmail.ID)
	}

	user.PlanTier = "paid"
	user.PreferredRoles = []string{"Staff Engineer"}
	if err := store.UpdateUser(ctx, user); err != nil {
		t.Fatalf("update user: %v", err)
	}

	updated, err := store.GetUser(ctx, user.ID)
	if err != nil {
		t.Fatalf("get updated user: %v", err)
	}
	if updated.PlanTier != "paid" {
		t.Fatalf("expected plan tier paid, got %q", updated.PlanTier)
	}
	if !reflect.DeepEqual(updated.PreferredRoles, user.PreferredRoles) {
		t.Fatalf("preferred roles mismatch after update: %+v", updated.PreferredRoles)
	}

	users, err := store.ListUsers(ctx, 10)
	if err != nil {
		t.Fatalf("list users: %v", err)
	}
	found := false
	for _, u := range users {
		if u.ID == user.ID {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("expected user in list")
	}

	if err := store.DeleteUser(ctx, user.ID); err != nil {
		t.Fatalf("delete user: %v", err)
	}
	if _, err := store.GetUser(ctx, user.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestStoreJobUpsertAndGet(t *testing.T) {
	store := openTestStore(t)
	ctx := context.Background()

	job := &models.Job{
		Source:          "remoteok",
		SourceJobID:     "job-123",
		URL:             "https://example.com/job/123",
		ApplyURL:        "https://example.com/apply/123",
		Title:           "Backend Engineer",
		Company:         "Acme",
		Location:        "Remote",
		RemoteType:      "remote",
		Seniority:       "mid",
		EmploymentType:  "full-time",
		Description:     "Build APIs",
		Requirements:    []string{"Go", "Postgres"},
		Tags:            []string{"backend"},
		RequiredPhrases: []string{"experience with Go"},
		IngestedAt:      time.Now().UTC(),
	}
	if err := store.UpsertJob(ctx, job); err != nil {
		t.Fatalf("upsert job: %v", err)
	}
	if job.ID == "" {
		t.Fatal("expected job ID to be set")
	}

	updatedJob := &models.Job{
		Source:          job.Source,
		SourceJobID:     job.SourceJobID,
		Title:           "Senior Backend Engineer",
		Company:         "Acme",
		Requirements:    []string{"Go", "Postgres", "Kubernetes"},
		Tags:            []string{"backend", "senior"},
		RequiredPhrases: []string{"golang", "postgres"},
		IngestedAt:      time.Now().UTC(),
	}
	if err := store.UpsertJob(ctx, updatedJob); err != nil {
		t.Fatalf("upsert job update: %v", err)
	}
	if updatedJob.ID != job.ID {
		t.Fatalf("expected upsert to return existing id %q, got %q", job.ID, updatedJob.ID)
	}

	got, err := store.GetJob(ctx, job.ID)
	if err != nil {
		t.Fatalf("get job: %v", err)
	}
	if got.Title != "Senior Backend Engineer" {
		t.Fatalf("expected updated title, got %q", got.Title)
	}
	if len(got.Requirements) != 3 {
		t.Fatalf("expected 3 requirements, got %d", len(got.Requirements))
	}

	if err := store.DeleteJob(ctx, job.ID); err != nil {
		t.Fatalf("delete job: %v", err)
	}
	if _, err := store.GetJob(ctx, job.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestStoreResumeAndApplicationLifecycle(t *testing.T) {
	store := openTestStore(t)
	ctx := context.Background()

	user := &models.User{
		Email:          "resume@example.com",
		PlanTier:       "free",
		PreferredRoles: []string{"Engineer"},
		RemoteOnly:     true,
	}
	if err := store.CreateUser(ctx, user); err != nil {
		t.Fatalf("create user: %v", err)
	}

	job := &models.Job{
		Source:      "remoteok",
		SourceJobID: "job-456",
		Title:       "Platform Engineer",
		Company:     "Acme",
		IngestedAt:  time.Now().UTC(),
	}
	if err := store.UpsertJob(ctx, job); err != nil {
		t.Fatalf("upsert job: %v", err)
	}

	resume := &models.Resume{
		UserID:    user.ID,
		Label:     "Primary",
		FocusRole: "Platform",
		FileURL:   "s3://bucket/resume.pdf",
		FileHash:  "hash",
		IsPrimary: true,
	}
	if err := store.CreateResume(ctx, resume); err != nil {
		t.Fatalf("create resume: %v", err)
	}
	if resume.ID == "" {
		t.Fatal("expected resume ID to be set")
	}

	resume.Label = "Updated"
	if err := store.UpdateResume(ctx, resume); err != nil {
		t.Fatalf("update resume: %v", err)
	}

	listed, err := store.ListResumesByUser(ctx, user.ID)
	if err != nil {
		t.Fatalf("list resumes: %v", err)
	}
	if len(listed) != 1 || listed[0].Label != "Updated" {
		t.Fatal("expected updated resume in list")
	}

	application := &models.Application{
		UserID:      user.ID,
		JobID:       job.ID,
		ResumeID:    resume.ID,
		Status:      "draft",
		CoverLetter: "Hello",
		FormAnswers: map[string]string{"q1": "a1"},
	}
	if err := store.CreateApplication(ctx, application); err != nil {
		t.Fatalf("create application: %v", err)
	}
	if application.ID == "" {
		t.Fatal("expected application ID to be set")
	}

	submittedAt := time.Now().UTC()
	application.Status = "submitted"
	application.SubmittedAt = &submittedAt
	application.FormAnswers["q2"] = "a2"
	if err := store.UpdateApplication(ctx, application); err != nil {
		t.Fatalf("update application: %v", err)
	}

	got, err := store.GetApplication(ctx, application.ID)
	if err != nil {
		t.Fatalf("get application: %v", err)
	}
	if got.Status != "submitted" {
		t.Fatalf("expected submitted status, got %q", got.Status)
	}
	if got.SubmittedAt == nil {
		t.Fatal("expected submitted_at to be set")
	}
	if got.FormAnswers["q2"] != "a2" {
		t.Fatalf("expected updated form answer, got %+v", got.FormAnswers)
	}

	apps, err := store.ListApplicationsByUser(ctx, user.ID, 5)
	if err != nil {
		t.Fatalf("list applications: %v", err)
	}
	if len(apps) != 1 {
		t.Fatalf("expected 1 application, got %d", len(apps))
	}

	event := &models.ApplicationEvent{
		ApplicationID: application.ID,
		EventType:     "created",
		Metadata:      map[string]string{"source": "test"},
	}
	if err := store.CreateApplicationEvent(ctx, event); err != nil {
		t.Fatalf("create application event: %v", err)
	}

	events, err := store.ListApplicationEvents(ctx, application.ID, 10)
	if err != nil {
		t.Fatalf("list application events: %v", err)
	}
	if len(events) != 1 || events[0].EventType != "created" {
		t.Fatalf("expected event in list, got %+v", events)
	}

	if err := store.DeleteApplicationEvent(ctx, event.ID); err != nil {
		t.Fatalf("delete application event: %v", err)
	}
	if err := store.DeleteApplication(ctx, application.ID); err != nil {
		t.Fatalf("delete application: %v", err)
	}
	if _, err := store.GetApplication(ctx, application.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}

	if err := store.DeleteResume(ctx, resume.ID); err != nil {
		t.Fatalf("delete resume: %v", err)
	}
	if _, err := store.GetResume(ctx, resume.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete resume, got %v", err)
	}

	if err := store.DeleteJob(ctx, job.ID); err != nil {
		t.Fatalf("delete job: %v", err)
	}
	if err := store.DeleteUser(ctx, user.ID); err != nil {
		t.Fatalf("delete user: %v", err)
	}
}
