package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/tamjid/apply/internal/config"
)

type Dialect string

const (
	DialectPostgres Dialect = "postgres"
)

type DB struct {
	sql     *sql.DB
	dialect Dialect
	store   *Store
}

func Open(ctx context.Context, cfg *config.Config) (*DB, error) {
	if cfg == nil {
		return nil, errors.New("db: config is nil")
	}
	return OpenURL(ctx, cfg.DatabaseURL)
}

func OpenURL(ctx context.Context, databaseURL string) (*DB, error) {
	dialect, driver, dsn, err := parseDatabaseURL(databaseURL)
	if err != nil {
		return nil, err
	}

	conn, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, fmt.Errorf("db: open: %w", err)
	}

	conn.SetMaxIdleConns(4)
	conn.SetMaxOpenConns(8)
	conn.SetConnMaxLifetime(30 * time.Minute)

	if err := conn.PingContext(ctx); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("db: ping: %w", err)
	}

	db := &DB{
		sql:     conn,
		dialect: dialect,
	}
	db.store = NewStore(conn, dialect)

	return db, nil
}

func (d *DB) Store() *Store {
	if d == nil {
		return nil
	}
	return d.store
}

func (d *DB) SQL() *sql.DB {
	if d == nil {
		return nil
	}
	return d.sql
}

func (d *DB) Dialect() Dialect {
	if d == nil {
		return ""
	}
	return d.dialect
}

func (d *DB) Close() error {
	if d == nil || d.sql == nil {
		return nil
	}
	return d.sql.Close()
}

func parseDatabaseURL(databaseURL string) (dialect Dialect, driver, dsn string, err error) {
	if strings.TrimSpace(databaseURL) == "" {
		return "", "", "", errors.New("db: database url is required")
	}

	lower := strings.ToLower(databaseURL)
	switch {
	case strings.HasPrefix(lower, "postgres://") || strings.HasPrefix(lower, "postgresql://"):
		return DialectPostgres, "pgx", databaseURL, nil
	default:
		if strings.Contains(lower, "://") {
			return "", "", "", fmt.Errorf("db: unsupported database url scheme: %s", databaseURL)
		}
		return DialectPostgres, "pgx", databaseURL, nil
	}
}
