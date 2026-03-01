package db

import (
	"context"
	"errors"
	"fmt"
)

func (d *DB) Migrate(ctx context.Context) error {
	if d == nil || d.sql == nil {
		return errors.New("db: migrate: database is not initialized")
	}
	if d.dialect != DialectPostgres {
		return fmt.Errorf("db: migrate: unsupported dialect %q", d.dialect)
	}

	statements := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id TEXT PRIMARY KEY,
			email TEXT NOT NULL UNIQUE,
			plan_tier TEXT NOT NULL DEFAULT 'free',
			region TEXT,
			preferred_roles JSONB NOT NULL DEFAULT '[]',
			remote_only BOOLEAN NOT NULL DEFAULT FALSE,
			created_at TIMESTAMPTZ NOT NULL,
			updated_at TIMESTAMPTZ NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS jobs (
			id TEXT PRIMARY KEY,
			source TEXT NOT NULL,
			source_job_id TEXT NOT NULL,
			url TEXT,
			apply_url TEXT,
			title TEXT,
			company TEXT,
			location TEXT,
			remote_type TEXT,
			seniority TEXT,
			employment_type TEXT,
			description TEXT,
			requirements JSONB NOT NULL DEFAULT '[]',
			tags JSONB NOT NULL DEFAULT '[]',
			required_phrases JSONB NOT NULL DEFAULT '[]',
			posted_at TIMESTAMPTZ,
			ingested_at TIMESTAMPTZ NOT NULL,
			UNIQUE (source, source_job_id)
		);`,
		`CREATE TABLE IF NOT EXISTS resumes (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			label TEXT,
			focus_role TEXT,
			file_url TEXT,
			file_hash TEXT,
			is_primary BOOLEAN NOT NULL DEFAULT FALSE,
			created_at TIMESTAMPTZ NOT NULL,
			updated_at TIMESTAMPTZ NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS applications (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			job_id TEXT NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
			resume_id TEXT REFERENCES resumes(id) ON DELETE SET NULL,
			status TEXT NOT NULL,
			cover_letter TEXT,
			form_answers JSONB NOT NULL DEFAULT '{}',
			submitted_at TIMESTAMPTZ,
			created_at TIMESTAMPTZ NOT NULL,
			updated_at TIMESTAMPTZ NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS application_events (
			id TEXT PRIMARY KEY,
			application_id TEXT NOT NULL REFERENCES applications(id) ON DELETE CASCADE,
			event_type TEXT NOT NULL,
			metadata JSONB NOT NULL DEFAULT '{}',
			created_at TIMESTAMPTZ NOT NULL
		);`,
		`CREATE INDEX IF NOT EXISTS idx_resumes_user_id ON resumes(user_id);`,
		`CREATE INDEX IF NOT EXISTS idx_jobs_source ON jobs(source);`,
		`CREATE INDEX IF NOT EXISTS idx_applications_user_id ON applications(user_id);`,
		`CREATE INDEX IF NOT EXISTS idx_application_events_app_id ON application_events(application_id);`,
	}

	for _, stmt := range statements {
		if _, err := d.sql.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("db: migrate: %w", err)
		}
	}

	return nil
}
