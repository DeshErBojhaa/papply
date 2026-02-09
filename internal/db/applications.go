package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/tamjid/apply/internal/models"
)

func (s *Store) CreateApplication(ctx context.Context, application *models.Application) error {
	if err := s.ensure(); err != nil {
		return err
	}
	if application == nil {
		return errors.New("db: application is nil")
	}
	if application.UserID == "" {
		return errors.New("db: application user_id is required")
	}
	if application.JobID == "" {
		return errors.New("db: application job_id is required")
	}
	if application.ID == "" {
		id, err := newID()
		if err != nil {
			return err
		}
		application.ID = id
	}
	if application.Status == "" {
		application.Status = "draft"
	}

	now := time.Now().UTC()
	if application.CreatedAt.IsZero() {
		application.CreatedAt = now
	}
	application.UpdatedAt = now

	formAnswersJSON, err := encodeStringMap(application.FormAnswers)
	if err != nil {
		return err
	}

	_, err = s.db.ExecContext(ctx, `
		INSERT INTO applications (
			id, user_id, job_id, resume_id, status, cover_letter, form_answers,
			submitted_at, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
	`, application.ID, application.UserID, application.JobID, nullIfEmpty(application.ResumeID),
		application.Status, nullIfEmpty(application.CoverLetter), formAnswersJSON,
		sqlNullTime(application.SubmittedAt), application.CreatedAt, application.UpdatedAt)
	if err != nil {
		return fmt.Errorf("db: create application: %w", err)
	}
	return nil
}

func (s *Store) UpdateApplication(ctx context.Context, application *models.Application) error {
	if err := s.ensure(); err != nil {
		return err
	}
	if application == nil {
		return errors.New("db: application is nil")
	}
	if application.ID == "" {
		return errors.New("db: application id is required")
	}
	if application.Status == "" {
		application.Status = "draft"
	}

	application.UpdatedAt = time.Now().UTC()
	formAnswersJSON, err := encodeStringMap(application.FormAnswers)
	if err != nil {
		return err
	}

	res, err := s.db.ExecContext(ctx, `
		UPDATE applications
		SET resume_id = $2,
			status = $3,
			cover_letter = $4,
			form_answers = $5,
			submitted_at = $6,
			updated_at = $7
		WHERE id = $1
	`, application.ID, nullIfEmpty(application.ResumeID), application.Status,
		nullIfEmpty(application.CoverLetter), formAnswersJSON, sqlNullTime(application.SubmittedAt),
		application.UpdatedAt)
	if err != nil {
		return fmt.Errorf("db: update application: %w", err)
	}
	affected, err := res.RowsAffected()
	if err == nil && affected == 0 {
		return ErrNotFound
	}
	return err
}

func (s *Store) GetApplication(ctx context.Context, id string) (*models.Application, error) {
	if err := s.ensure(); err != nil {
		return nil, err
	}
	if id == "" {
		return nil, errors.New("db: application id is required")
	}

	var (
		application models.Application
		formRaw     []byte
		resumeID    sql.NullString
		coverLetter sql.NullString
		submittedAt sql.NullTime
	)

	row := s.db.QueryRowContext(ctx, `
		SELECT id, user_id, job_id, resume_id, status, cover_letter, form_answers,
			   submitted_at, created_at, updated_at
		FROM applications
		WHERE id = $1
	`, id)

	if err := row.Scan(&application.ID, &application.UserID, &application.JobID, &resumeID,
		&application.Status, &coverLetter, &formRaw, &submittedAt, &application.CreatedAt,
		&application.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("db: get application: %w", err)
	}

	application.ResumeID = resumeID.String
	application.CoverLetter = coverLetter.String
	application.SubmittedAt = timePtr(submittedAt)

	formAnswers, err := decodeStringMap(formRaw)
	if err != nil {
		return nil, err
	}
	application.FormAnswers = formAnswers

	return &application, nil
}

func (s *Store) ListApplicationsByUser(ctx context.Context, userID string, limit int) ([]models.Application, error) {
	if err := s.ensure(); err != nil {
		return nil, err
	}
	if userID == "" {
		return nil, errors.New("db: user id is required")
	}
	if limit <= 0 {
		limit = 100
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT id, user_id, job_id, resume_id, status, cover_letter, form_answers,
			   submitted_at, created_at, updated_at
		FROM applications
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2
	`, userID, limit)
	if err != nil {
		return nil, fmt.Errorf("db: list applications: %w", err)
	}
	defer rows.Close()

	var apps []models.Application
	for rows.Next() {
		var (
			application models.Application
			formRaw     []byte
			resumeID    sql.NullString
			coverLetter sql.NullString
			submittedAt sql.NullTime
		)
		if err := rows.Scan(&application.ID, &application.UserID, &application.JobID, &resumeID,
			&application.Status, &coverLetter, &formRaw, &submittedAt, &application.CreatedAt,
			&application.UpdatedAt); err != nil {
			return nil, fmt.Errorf("db: list applications scan: %w", err)
		}

		application.ResumeID = resumeID.String
		application.CoverLetter = coverLetter.String
		application.SubmittedAt = timePtr(submittedAt)
		formAnswers, err := decodeStringMap(formRaw)
		if err != nil {
			return nil, err
		}
		application.FormAnswers = formAnswers
		apps = append(apps, application)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("db: list applications rows: %w", err)
	}
	return apps, nil
}

func nullIfEmpty(value string) sql.NullString {
	if value == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: value, Valid: true}
}

func (s *Store) DeleteApplication(ctx context.Context, id string) error {
	if err := s.ensure(); err != nil {
		return err
	}
	if id == "" {
		return errors.New("db: application id is required")
	}
	res, err := s.db.ExecContext(ctx, `DELETE FROM applications WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("db: delete application: %w", err)
	}
	affected, err := res.RowsAffected()
	if err == nil && affected == 0 {
		return ErrNotFound
	}
	return err
}
