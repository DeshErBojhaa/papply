package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/DeshErBojhaa/apply/backend/internal/domain"
	"github.com/DeshErBojhaa/apply/backend/internal/errs"
)

// UserStore interface — implemented below, defined here for use in service layer.
type UserStore interface {
	FindByID(ctx context.Context, id string) (*domain.User, error)
	FindByEmailHash(ctx context.Context, emailHash string) (*domain.User, error)
	Create(ctx context.Context, id, encryptedEmail, emailHash string) error
	Update(ctx context.Context, user *domain.User) (*domain.User, error)
	SetOnboarded(ctx context.Context, id string) error
	Delete(ctx context.Context, id string) error
}

// PgUserStore is the Postgres-backed UserStore implementation.
type PgUserStore struct {
	pool *pgxpool.Pool
}

// NewUserStore creates a new Postgres-backed UserStore.
func NewUserStore(pool *pgxpool.Pool) *PgUserStore {
	return &PgUserStore{pool: pool}
}

const userSelectCols = `
	id, email, name, plan_tier, region, preferred_roles, skills,
	seniority, remote_pref, employment_pref, onboarded,
	terms_accepted_at, notification_prefs, created_at, updated_at`

func scanUser(row pgx.Row) (*domain.User, error) {
	var u domain.User
	var preferredRolesJSON, skillsJSON, notifPrefsJSON []byte

	err := row.Scan(
		&u.ID, &u.Email, &u.Name, &u.PlanTier, &u.Region,
		&preferredRolesJSON, &skillsJSON,
		&u.Seniority, &u.RemotePref, &u.EmploymentPref, &u.Onboarded,
		&u.TermsAcceptedAt, &notifPrefsJSON,
		&u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.ErrNotFound
		}
		return nil, err
	}

	if err := json.Unmarshal(preferredRolesJSON, &u.PreferredRoles); err != nil {
		u.PreferredRoles = []string{}
	}
	if err := json.Unmarshal(skillsJSON, &u.Skills); err != nil {
		u.Skills = []string{}
	}
	if err := json.Unmarshal(notifPrefsJSON, &u.NotificationPrefs); err != nil {
		u.NotificationPrefs = map[string]bool{}
	}

	return &u, nil
}

// FindByID returns a user by primary key. Returns errs.ErrNotFound if missing.
// Note: the email field in the returned User is the raw encrypted ciphertext —
// the service layer decrypts it before returning to callers.
func (s *PgUserStore) FindByID(ctx context.Context, id string) (*domain.User, error) {
	row := s.pool.QueryRow(ctx,
		`SELECT `+userSelectCols+` FROM users WHERE id = $1`, id)
	return scanUser(row)
}

// FindByEmailHash returns a user by their HMAC email hash. Returns errs.ErrNotFound if missing.
func (s *PgUserStore) FindByEmailHash(ctx context.Context, emailHash string) (*domain.User, error) {
	row := s.pool.QueryRow(ctx,
		`SELECT `+userSelectCols+` FROM users WHERE email_hash = $1`, emailHash)
	return scanUser(row)
}

// Create inserts a new user row with encrypted email. ON CONFLICT DO NOTHING handles JIT races.
func (s *PgUserStore) Create(ctx context.Context, id, encryptedEmail, emailHash string) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO users (id, email, email_hash, created_at, updated_at)
		 VALUES ($1, $2, $3, NOW(), NOW())
		 ON CONFLICT (id) DO NOTHING`,
		id, encryptedEmail, emailHash,
	)
	return err
}

// Update writes profile fields for the user and returns the updated record.
func (s *PgUserStore) Update(ctx context.Context, user *domain.User) (*domain.User, error) {
	preferredRoles, _ := json.Marshal(user.PreferredRoles)
	skills, _ := json.Marshal(user.Skills)

	row := s.pool.QueryRow(ctx,
		`UPDATE users
		 SET name = $2, region = $3, preferred_roles = $4,
		     skills = $5, seniority = $6, remote_pref = $7,
		     employment_pref = $8, updated_at = NOW()
		 WHERE id = $1
		 RETURNING `+userSelectCols,
		user.ID, user.Name, user.Region,
		preferredRoles, skills,
		user.Seniority, user.RemotePref, user.EmploymentPref,
	)
	return scanUser(row)
}

// SetOnboarded marks the user as onboarded.
func (s *PgUserStore) SetOnboarded(ctx context.Context, id string) error {
	tag, err := s.pool.Exec(ctx,
		`UPDATE users SET onboarded = TRUE, updated_at = NOW() WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errs.ErrNotFound
	}
	return nil
}

// Delete removes a user and all cascaded data (GDPR Article 17).
func (s *PgUserStore) Delete(ctx context.Context, id string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, id)
	return err
}

// TokenStore interface for magic link verification tokens.
type TokenStore interface {
	Create(ctx context.Context, token, email string, expiresAt time.Time) error
	FindAndDelete(ctx context.Context, token string) (email string, err error)
	DeleteByEmail(ctx context.Context, email string) error
	DeleteExpired(ctx context.Context) (int64, error)
}

// PgTokenStore is the Postgres-backed TokenStore implementation.
type PgTokenStore struct {
	pool *pgxpool.Pool
}

// NewTokenStore creates a new Postgres-backed TokenStore.
func NewTokenStore(pool *pgxpool.Pool) *PgTokenStore {
	return &PgTokenStore{pool: pool}
}

// Create stores a new magic link token.
func (s *PgTokenStore) Create(ctx context.Context, token, email string, expiresAt time.Time) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO verification_tokens (token, email, expires_at) VALUES ($1, $2, $3)`,
		token, email, expiresAt,
	)
	return err
}

// FindAndDelete atomically consumes a token and returns its email.
// Returns errs.ErrNotFound if the token doesn't exist or has expired.
func (s *PgTokenStore) FindAndDelete(ctx context.Context, token string) (string, error) {
	var email string
	err := s.pool.QueryRow(ctx,
		`DELETE FROM verification_tokens
		 WHERE token = $1 AND expires_at > NOW()
		 RETURNING email`,
		token,
	).Scan(&email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", errs.ErrNotFound
		}
		return "", err
	}
	return email, nil
}

// DeleteByEmail invalidates all pending tokens for an email (called on resend).
func (s *PgTokenStore) DeleteByEmail(ctx context.Context, email string) error {
	_, err := s.pool.Exec(ctx,
		`DELETE FROM verification_tokens WHERE email = $1`, email)
	return err
}

// DeleteExpired cleans up expired tokens and returns the number deleted.
func (s *PgTokenStore) DeleteExpired(ctx context.Context) (int64, error) {
	tag, err := s.pool.Exec(ctx,
		`DELETE FROM verification_tokens WHERE expires_at <= NOW()`)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// OAuthStore interface for OAuth provider account links.
type OAuthStore interface {
	FindUserByProvider(ctx context.Context, provider, providerAccountID string) (*domain.User, error)
	LinkAccount(ctx context.Context, userID, provider, providerAccountID string) error
}

// PgOAuthStore is the Postgres-backed OAuthStore implementation.
type PgOAuthStore struct {
	pool *pgxpool.Pool
}

// NewOAuthStore creates a new Postgres-backed OAuthStore.
func NewOAuthStore(pool *pgxpool.Pool) *PgOAuthStore {
	return &PgOAuthStore{pool: pool}
}

// FindUserByProvider returns the user linked to the given OAuth provider account.
func (s *PgOAuthStore) FindUserByProvider(ctx context.Context, provider, providerAccountID string) (*domain.User, error) {
	row := s.pool.QueryRow(ctx,
		`SELECT u.id, u.email, u.name, u.plan_tier, u.region, u.preferred_roles, u.skills,
		        u.seniority, u.remote_pref, u.employment_pref, u.onboarded,
		        u.terms_accepted_at, u.notification_prefs, u.created_at, u.updated_at
		 FROM users u
		 JOIN oauth_accounts oa ON oa.user_id = u.id
		 WHERE oa.provider = $1 AND oa.provider_account_id = $2`,
		provider, providerAccountID,
	)
	return scanUser(row)
}

// LinkAccount links an OAuth provider account to a user (upsert).
func (s *PgOAuthStore) LinkAccount(ctx context.Context, userID, provider, providerAccountID string) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO oauth_accounts (user_id, provider, provider_account_id)
		 VALUES ($1, $2, $3)
		 ON CONFLICT (provider, provider_account_id) DO NOTHING`,
		userID, provider, providerAccountID,
	)
	return err
}
