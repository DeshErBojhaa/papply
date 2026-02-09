package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/tamjid/apply/internal/models"
)

func (s *Store) CreateApplicationEvent(ctx context.Context, event *models.ApplicationEvent) error {
	if err := s.ensure(); err != nil {
		return err
	}
	if event == nil {
		return errors.New("db: application event is nil")
	}
	if event.ApplicationID == "" {
		return errors.New("db: application_id is required")
	}
	if event.EventType == "" {
		return errors.New("db: event_type is required")
	}
	if event.ID == "" {
		id, err := newID()
		if err != nil {
			return err
		}
		event.ID = id
	}
	if event.CreatedAt.IsZero() {
		event.CreatedAt = time.Now().UTC()
	}

	metadataJSON, err := encodeStringMap(event.Metadata)
	if err != nil {
		return err
	}

	_, err = s.db.ExecContext(ctx, `
		INSERT INTO application_events (
			id, application_id, event_type, metadata, created_at
		) VALUES ($1, $2, $3, $4, $5)
	`, event.ID, event.ApplicationID, event.EventType, metadataJSON, event.CreatedAt)
	if err != nil {
		return fmt.Errorf("db: create application event: %w", err)
	}
	return nil
}

func (s *Store) ListApplicationEvents(ctx context.Context, applicationID string, limit int) ([]models.ApplicationEvent, error) {
	if err := s.ensure(); err != nil {
		return nil, err
	}
	if applicationID == "" {
		return nil, errors.New("db: application id is required")
	}
	if limit <= 0 {
		limit = 100
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT id, application_id, event_type, metadata, created_at
		FROM application_events
		WHERE application_id = $1
		ORDER BY created_at DESC
		LIMIT $2
	`, applicationID, limit)
	if err != nil {
		return nil, fmt.Errorf("db: list application events: %w", err)
	}
	defer rows.Close()

	var events []models.ApplicationEvent
	for rows.Next() {
		var (
			event     models.ApplicationEvent
			metadata  []byte
			createdAt time.Time
			eventType sql.NullString
			appID     sql.NullString
		)
		if err := rows.Scan(&event.ID, &appID, &eventType, &metadata, &createdAt); err != nil {
			return nil, fmt.Errorf("db: list application events scan: %w", err)
		}
		event.ApplicationID = appID.String
		event.EventType = eventType.String
		event.CreatedAt = createdAt
		meta, err := decodeStringMap(metadata)
		if err != nil {
			return nil, err
		}
		event.Metadata = meta
		events = append(events, event)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("db: list application events rows: %w", err)
	}
	return events, nil
}

func (s *Store) DeleteApplicationEvent(ctx context.Context, id string) error {
	if err := s.ensure(); err != nil {
		return err
	}
	if id == "" {
		return errors.New("db: application event id is required")
	}
	res, err := s.db.ExecContext(ctx, `DELETE FROM application_events WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("db: delete application event: %w", err)
	}
	affected, err := res.RowsAffected()
	if err == nil && affected == 0 {
		return ErrNotFound
	}
	return err
}
