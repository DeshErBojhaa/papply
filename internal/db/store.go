package db

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

var ErrNotFound = errors.New("db: not found")

type Store struct {
	db      *sql.DB
	dialect Dialect
}

func NewStore(db *sql.DB, dialect Dialect) *Store {
	return &Store{db: db, dialect: dialect}
}

func (s *Store) ensure() error {
	if s == nil || s.db == nil {
		return errors.New("db: store is not initialized")
	}
	return nil
}

func (s *Store) DB() *sql.DB {
	if s == nil {
		return nil
	}
	return s.db
}

func newID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("db: generate id: %w", err)
	}
	return hex.EncodeToString(b[:]), nil
}

func encodeStringSlice(value []string) ([]byte, error) {
	if value == nil {
		value = []string{}
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("db: encode string slice: %w", err)
	}
	return raw, nil
}

func decodeStringSlice(raw []byte) ([]string, error) {
	if len(raw) == 0 {
		return []string{}, nil
	}
	var out []string
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("db: decode string slice: %w", err)
	}
	return out, nil
}

func encodeStringMap(value map[string]string) ([]byte, error) {
	if value == nil {
		value = map[string]string{}
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("db: encode string map: %w", err)
	}
	return raw, nil
}

func decodeStringMap(raw []byte) (map[string]string, error) {
	if len(raw) == 0 {
		return map[string]string{}, nil
	}
	out := map[string]string{}
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, fmt.Errorf("db: decode string map: %w", err)
	}
	return out, nil
}

func sqlNullTime(value *time.Time) sql.NullTime {
	if value == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: value.UTC(), Valid: true}
}

func timePtr(value sql.NullTime) *time.Time {
	if !value.Valid {
		return nil
	}
	t := value.Time.UTC()
	return &t
}
