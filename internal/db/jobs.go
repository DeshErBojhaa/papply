package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/tamjid/apply/internal/models"
)

func (s *Store) UpsertJob(ctx context.Context, job *models.Job) error {
	if err := s.ensure(); err != nil {
		return err
	}
	if job == nil {
		return errors.New("db: job is nil")
	}
	if job.Source == "" {
		return errors.New("db: job source is required")
	}
	if job.SourceJobID == "" {
		return errors.New("db: job source_job_id is required")
	}

	if job.ID == "" {
		id, err := newID()
		if err != nil {
			return err
		}
		job.ID = id
	}

	if job.IngestedAt.IsZero() {
		job.IngestedAt = time.Now().UTC()
	}

	requirementsJSON, err := encodeStringSlice(job.Requirements)
	if err != nil {
		return err
	}
	tagsJSON, err := encodeStringSlice(job.Tags)
	if err != nil {
		return err
	}
	requiredJSON, err := encodeStringSlice(job.RequiredPhrases)
	if err != nil {
		return err
	}

	var returnedID string
	err = s.db.QueryRowContext(ctx, `
		INSERT INTO jobs (
			id, source, source_job_id, url, apply_url, title, company, location, remote_type,
			seniority, employment_type, description, requirements, tags, required_phrases,
			posted_at, ingested_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9,
			$10, $11, $12, $13, $14, $15,
			$16, $17
		)
		ON CONFLICT (source, source_job_id)
		DO UPDATE SET
			url = EXCLUDED.url,
			apply_url = EXCLUDED.apply_url,
			title = EXCLUDED.title,
			company = EXCLUDED.company,
			location = EXCLUDED.location,
			remote_type = EXCLUDED.remote_type,
			seniority = EXCLUDED.seniority,
			employment_type = EXCLUDED.employment_type,
			description = EXCLUDED.description,
			requirements = EXCLUDED.requirements,
			tags = EXCLUDED.tags,
			required_phrases = EXCLUDED.required_phrases,
			posted_at = EXCLUDED.posted_at,
			ingested_at = EXCLUDED.ingested_at
		RETURNING id
	`, job.ID, job.Source, job.SourceJobID, job.URL, job.ApplyURL, job.Title, job.Company, job.Location,
		job.RemoteType, job.Seniority, job.EmploymentType, job.Description, requirementsJSON, tagsJSON,
		requiredJSON, sqlNullTime(job.PostedAt), job.IngestedAt).Scan(&returnedID)
	if err != nil {
		return fmt.Errorf("db: upsert job: %w", err)
	}
	job.ID = returnedID
	return nil
}

func (s *Store) GetJob(ctx context.Context, id string) (*models.Job, error) {
	if err := s.ensure(); err != nil {
		return nil, err
	}
	if id == "" {
		return nil, errors.New("db: job id is required")
	}

	var (
		job             models.Job
		requirementsRaw []byte
		tagsRaw         []byte
		requiredRaw     []byte
		postedAt        sql.NullTime
		description     sql.NullString
		location        sql.NullString
		remoteType      sql.NullString
		seniority       sql.NullString
		employmentType  sql.NullString
		url             sql.NullString
		applyURL        sql.NullString
		title           sql.NullString
		company         sql.NullString
		sourceJobID     sql.NullString
		source          sql.NullString
	)

	row := s.db.QueryRowContext(ctx, `
		SELECT id, source, source_job_id, url, apply_url, title, company, location, remote_type,
			   seniority, employment_type, description, requirements, tags, required_phrases,
			   posted_at, ingested_at
		FROM jobs
		WHERE id = $1
	`, id)

	if err := row.Scan(
		&job.ID, &source, &sourceJobID, &url, &applyURL, &title, &company, &location, &remoteType,
		&seniority, &employmentType, &description, &requirementsRaw, &tagsRaw, &requiredRaw,
		&postedAt, &job.IngestedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("db: get job: %w", err)
	}

	job.Source = source.String
	job.SourceJobID = sourceJobID.String
	job.URL = url.String
	job.ApplyURL = applyURL.String
	job.Title = title.String
	job.Company = company.String
	job.Location = location.String
	job.RemoteType = remoteType.String
	job.Seniority = seniority.String
	job.EmploymentType = employmentType.String
	job.Description = description.String
	job.PostedAt = timePtr(postedAt)

	requirements, err := decodeStringSlice(requirementsRaw)
	if err != nil {
		return nil, err
	}
	tags, err := decodeStringSlice(tagsRaw)
	if err != nil {
		return nil, err
	}
	required, err := decodeStringSlice(requiredRaw)
	if err != nil {
		return nil, err
	}

	job.Requirements = requirements
	job.Tags = tags
	job.RequiredPhrases = required

	return &job, nil
}

func (s *Store) ListJobs(ctx context.Context, limit int) ([]models.Job, error) {
	if err := s.ensure(); err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 100
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT id, source, source_job_id, url, apply_url, title, company, location, remote_type,
			   seniority, employment_type, description, requirements, tags, required_phrases,
			   posted_at, ingested_at
		FROM jobs
		ORDER BY ingested_at DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("db: list jobs: %w", err)
	}
	defer rows.Close()

	var jobs []models.Job
	for rows.Next() {
		var (
			job             models.Job
			requirementsRaw []byte
			tagsRaw         []byte
			requiredRaw     []byte
			postedAt        sql.NullTime
			description     sql.NullString
			location        sql.NullString
			remoteType      sql.NullString
			seniority       sql.NullString
			employmentType  sql.NullString
			url             sql.NullString
			applyURL        sql.NullString
			title           sql.NullString
			company         sql.NullString
			sourceJobID     sql.NullString
			source          sql.NullString
		)
		if err := rows.Scan(
			&job.ID, &source, &sourceJobID, &url, &applyURL, &title, &company, &location, &remoteType,
			&seniority, &employmentType, &description, &requirementsRaw, &tagsRaw, &requiredRaw,
			&postedAt, &job.IngestedAt,
		); err != nil {
			return nil, fmt.Errorf("db: list jobs scan: %w", err)
		}

		job.Source = source.String
		job.SourceJobID = sourceJobID.String
		job.URL = url.String
		job.ApplyURL = applyURL.String
		job.Title = title.String
		job.Company = company.String
		job.Location = location.String
		job.RemoteType = remoteType.String
		job.Seniority = seniority.String
		job.EmploymentType = employmentType.String
		job.Description = description.String
		job.PostedAt = timePtr(postedAt)

		requirements, err := decodeStringSlice(requirementsRaw)
		if err != nil {
			return nil, err
		}
		tags, err := decodeStringSlice(tagsRaw)
		if err != nil {
			return nil, err
		}
		required, err := decodeStringSlice(requiredRaw)
		if err != nil {
			return nil, err
		}

		job.Requirements = requirements
		job.Tags = tags
		job.RequiredPhrases = required
		jobs = append(jobs, job)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("db: list jobs rows: %w", err)
	}

	return jobs, nil
}

func (s *Store) DeleteJob(ctx context.Context, id string) error {
	if err := s.ensure(); err != nil {
		return err
	}
	if id == "" {
		return errors.New("db: job id is required")
	}
	res, err := s.db.ExecContext(ctx, `DELETE FROM jobs WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("db: delete job: %w", err)
	}
	affected, err := res.RowsAffected()
	if err == nil && affected == 0 {
		return ErrNotFound
	}
	return err
}
