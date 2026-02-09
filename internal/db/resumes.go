package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/tamjid/apply/internal/models"
)

func (s *Store) CreateResume(ctx context.Context, resume *models.Resume) error {
	if err := s.ensure(); err != nil {
		return err
	}
	if resume == nil {
		return errors.New("db: resume is nil")
	}
	if resume.UserID == "" {
		return errors.New("db: resume user_id is required")
	}
	if resume.ID == "" {
		id, err := newID()
		if err != nil {
			return err
		}
		resume.ID = id
	}

	now := time.Now().UTC()
	if resume.CreatedAt.IsZero() {
		resume.CreatedAt = now
	}
	resume.UpdatedAt = now

	_, err := s.db.ExecContext(ctx, `
		INSERT INTO resumes (
			id, user_id, label, focus_role, file_url, file_hash, is_primary, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`, resume.ID, resume.UserID, resume.Label, resume.FocusRole, resume.FileURL, resume.FileHash,
		resume.IsPrimary, resume.CreatedAt, resume.UpdatedAt)
	if err != nil {
		return fmt.Errorf("db: create resume: %w", err)
	}
	return nil
}

func (s *Store) UpdateResume(ctx context.Context, resume *models.Resume) error {
	if err := s.ensure(); err != nil {
		return err
	}
	if resume == nil {
		return errors.New("db: resume is nil")
	}
	if resume.ID == "" {
		return errors.New("db: resume id is required")
	}

	resume.UpdatedAt = time.Now().UTC()

	res, err := s.db.ExecContext(ctx, `
		UPDATE resumes
		SET label = $2,
			focus_role = $3,
			file_url = $4,
			file_hash = $5,
			is_primary = $6,
			updated_at = $7
		WHERE id = $1
	`, resume.ID, resume.Label, resume.FocusRole, resume.FileURL, resume.FileHash,
		resume.IsPrimary, resume.UpdatedAt)
	if err != nil {
		return fmt.Errorf("db: update resume: %w", err)
	}
	affected, err := res.RowsAffected()
	if err == nil && affected == 0 {
		return ErrNotFound
	}
	return err
}

func (s *Store) GetResume(ctx context.Context, id string) (*models.Resume, error) {
	if err := s.ensure(); err != nil {
		return nil, err
	}
	if id == "" {
		return nil, errors.New("db: resume id is required")
	}

	var (
		resume    models.Resume
		label     sql.NullString
		focusRole sql.NullString
		fileURL   sql.NullString
		fileHash  sql.NullString
	)

	row := s.db.QueryRowContext(ctx, `
		SELECT id, user_id, label, focus_role, file_url, file_hash, is_primary, created_at, updated_at
		FROM resumes
		WHERE id = $1
	`, id)
	if err := row.Scan(&resume.ID, &resume.UserID, &label, &focusRole, &fileURL, &fileHash,
		&resume.IsPrimary, &resume.CreatedAt, &resume.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("db: get resume: %w", err)
	}

	resume.Label = label.String
	resume.FocusRole = focusRole.String
	resume.FileURL = fileURL.String
	resume.FileHash = fileHash.String

	return &resume, nil
}

func (s *Store) ListResumesByUser(ctx context.Context, userID string) ([]models.Resume, error) {
	if err := s.ensure(); err != nil {
		return nil, err
	}
	if userID == "" {
		return nil, errors.New("db: user id is required")
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT id, user_id, label, focus_role, file_url, file_hash, is_primary, created_at, updated_at
		FROM resumes
		WHERE user_id = $1
		ORDER BY created_at DESC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("db: list resumes: %w", err)
	}
	defer rows.Close()

	var resumes []models.Resume
	for rows.Next() {
		var (
			resume    models.Resume
			label     sql.NullString
			focusRole sql.NullString
			fileURL   sql.NullString
			fileHash  sql.NullString
		)
		if err := rows.Scan(&resume.ID, &resume.UserID, &label, &focusRole, &fileURL, &fileHash,
			&resume.IsPrimary, &resume.CreatedAt, &resume.UpdatedAt); err != nil {
			return nil, fmt.Errorf("db: list resumes scan: %w", err)
		}
		resume.Label = label.String
		resume.FocusRole = focusRole.String
		resume.FileURL = fileURL.String
		resume.FileHash = fileHash.String
		resumes = append(resumes, resume)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("db: list resumes rows: %w", err)
	}
	return resumes, nil
}

func (s *Store) DeleteResume(ctx context.Context, id string) error {
	if err := s.ensure(); err != nil {
		return err
	}
	if id == "" {
		return errors.New("db: resume id is required")
	}
	res, err := s.db.ExecContext(ctx, `DELETE FROM resumes WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("db: delete resume: %w", err)
	}
	affected, err := res.RowsAffected()
	if err == nil && affected == 0 {
		return ErrNotFound
	}
	return err
}
