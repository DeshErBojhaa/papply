package postgres

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// AuditEntry represents a single audit log record.
type AuditEntry struct {
	UserID     string            // May be empty for failed/unauthenticated events
	Action     string            // e.g. "auth.login", "auth.login_failed", "user.profile_update"
	EntityType string            // e.g. "user", "session"
	EntityID   string            // e.g. user ID
	Metadata   map[string]string // Additional context
	IPAddress  string            // SHA-256 hashed for GDPR compliance
}

// AuditStore writes audit log entries.
type AuditStore interface {
	Log(ctx context.Context, entry AuditEntry) error
}

// PgAuditStore is the Postgres-backed AuditStore.
type PgAuditStore struct {
	pool *pgxpool.Pool
}

// NewAuditStore creates a new Postgres-backed AuditStore.
func NewAuditStore(pool *pgxpool.Pool) *PgAuditStore {
	return &PgAuditStore{pool: pool}
}

// Log inserts an audit log entry. Fire-and-forget safe — callers should not fail on audit errors.
func (s *PgAuditStore) Log(ctx context.Context, entry AuditEntry) error {
	metadata := entry.Metadata
	if metadata == nil {
		metadata = map[string]string{}
	}
	metaJSON, err := json.Marshal(metadata)
	if err != nil {
		metaJSON = []byte("{}")
	}

	_, err = s.pool.Exec(ctx,
		`INSERT INTO audit_log (id, user_id, action, entity_type, entity_id, metadata, ip_address, created_at)
		 VALUES ($1, NULLIF($2, ''), $3, $4, $5, $6, $7, NOW())`,
		uuid.New().String(),
		entry.UserID,
		entry.Action,
		entry.EntityType,
		entry.EntityID,
		metaJSON,
		entry.IPAddress,
	)
	return err
}
