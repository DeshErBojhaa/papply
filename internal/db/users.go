package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/tamjid/apply/internal/models"
)

func (s *Store) CreateUser(ctx context.Context, user *models.User) error {
	if err := s.ensure(); err != nil {
		return err
	}
	if user == nil {
		return errors.New("db: user is nil")
	}
	if user.Email == "" {
		return errors.New("db: user email is required")
	}
	if user.PlanTier == "" {
		user.PlanTier = "free"
	}
	if user.ID == "" {
		id, err := newID()
		if err != nil {
			return err
		}
		user.ID = id
	}
	now := time.Now().UTC()
	if user.CreatedAt.IsZero() {
		user.CreatedAt = now
	}
	user.UpdatedAt = now

	rolesJSON, err := encodeStringSlice(user.PreferredRoles)
	if err != nil {
		return err
	}

	_, err = s.db.ExecContext(ctx, `
		INSERT INTO users (
			id, email, plan_tier, region, preferred_roles, remote_only, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`, user.ID, user.Email, user.PlanTier, user.Region, rolesJSON, user.RemoteOnly, user.CreatedAt, user.UpdatedAt)
	if err != nil {
		return fmt.Errorf("db: create user: %w", err)
	}
	return nil
}

func (s *Store) UpdateUser(ctx context.Context, user *models.User) error {
	if err := s.ensure(); err != nil {
		return err
	}
	if user == nil {
		return errors.New("db: user is nil")
	}
	if user.ID == "" {
		return errors.New("db: user id is required")
	}
	if user.PlanTier == "" {
		user.PlanTier = "free"
	}

	user.UpdatedAt = time.Now().UTC()
	rolesJSON, err := encodeStringSlice(user.PreferredRoles)
	if err != nil {
		return err
	}

	res, err := s.db.ExecContext(ctx, `
		UPDATE users
		SET email = $2,
			plan_tier = $3,
			region = $4,
			preferred_roles = $5,
			remote_only = $6,
			updated_at = $7
		WHERE id = $1
	`, user.ID, user.Email, user.PlanTier, user.Region, rolesJSON, user.RemoteOnly, user.UpdatedAt)
	if err != nil {
		return fmt.Errorf("db: update user: %w", err)
	}
	affected, err := res.RowsAffected()
	if err == nil && affected == 0 {
		return ErrNotFound
	}
	return err
}

func (s *Store) GetUser(ctx context.Context, id string) (*models.User, error) {
	if err := s.ensure(); err != nil {
		return nil, err
	}
	if id == "" {
		return nil, errors.New("db: user id is required")
	}

	var (
		user       models.User
		rolesRaw   []byte
		region     sql.NullString
		planTier   sql.NullString
		remoteOnly bool
	)

	row := s.db.QueryRowContext(ctx, `
		SELECT id, email, plan_tier, region, preferred_roles, remote_only, created_at, updated_at
		FROM users
		WHERE id = $1
	`, id)

	if err := row.Scan(&user.ID, &user.Email, &planTier, &region, &rolesRaw, &remoteOnly, &user.CreatedAt, &user.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("db: get user: %w", err)
	}

	user.PlanTier = planTier.String
	user.Region = region.String
	user.RemoteOnly = remoteOnly
	roles, err := decodeStringSlice(rolesRaw)
	if err != nil {
		return nil, err
	}
	user.PreferredRoles = roles

	return &user, nil
}

func (s *Store) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	if err := s.ensure(); err != nil {
		return nil, err
	}
	if email == "" {
		return nil, errors.New("db: user email is required")
	}

	var (
		user       models.User
		rolesRaw   []byte
		region     sql.NullString
		planTier   sql.NullString
		remoteOnly bool
	)

	row := s.db.QueryRowContext(ctx, `
		SELECT id, email, plan_tier, region, preferred_roles, remote_only, created_at, updated_at
		FROM users
		WHERE email = $1
	`, email)

	if err := row.Scan(&user.ID, &user.Email, &planTier, &region, &rolesRaw, &remoteOnly, &user.CreatedAt, &user.UpdatedAt); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("db: get user by email: %w", err)
	}

	user.PlanTier = planTier.String
	user.Region = region.String
	user.RemoteOnly = remoteOnly
	roles, err := decodeStringSlice(rolesRaw)
	if err != nil {
		return nil, err
	}
	user.PreferredRoles = roles

	return &user, nil
}

func (s *Store) ListUsers(ctx context.Context, limit int) ([]models.User, error) {
	if err := s.ensure(); err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 100
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT id, email, plan_tier, region, preferred_roles, remote_only, created_at, updated_at
		FROM users
		ORDER BY created_at DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("db: list users: %w", err)
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var (
			user       models.User
			rolesRaw   []byte
			region     sql.NullString
			planTier   sql.NullString
			remoteOnly bool
		)
		if err := rows.Scan(&user.ID, &user.Email, &planTier, &region, &rolesRaw, &remoteOnly, &user.CreatedAt, &user.UpdatedAt); err != nil {
			return nil, fmt.Errorf("db: list users scan: %w", err)
		}
		user.PlanTier = planTier.String
		user.Region = region.String
		user.RemoteOnly = remoteOnly
		roles, err := decodeStringSlice(rolesRaw)
		if err != nil {
			return nil, err
		}
		user.PreferredRoles = roles
		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("db: list users rows: %w", err)
	}
	return users, nil
}

func (s *Store) DeleteUser(ctx context.Context, id string) error {
	if err := s.ensure(); err != nil {
		return err
	}
	if id == "" {
		return errors.New("db: user id is required")
	}
	res, err := s.db.ExecContext(ctx, `DELETE FROM users WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("db: delete user: %w", err)
	}
	affected, err := res.RowsAffected()
	if err == nil && affected == 0 {
		return ErrNotFound
	}
	return err
}
