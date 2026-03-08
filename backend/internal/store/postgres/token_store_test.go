package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DeshErBojhaa/apply/backend/internal/errs"
)

func setupTokenStore(t *testing.T) (*PgTokenStore, func()) {
	t.Helper()
	connStr := startPostgres(t)
	if err := RunMigrations(connStr); err != nil {
		t.Fatalf("RunMigrations: %v", err)
	}
	ctx := context.Background()
	pool, err := NewPool(ctx, connStr)
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	return NewTokenStore(pool), func() { pool.Close() }
}

func TestTokenStore_CreateAndFindAndDelete(t *testing.T) {
	store, cleanup := setupTokenStore(t)
	defer cleanup()
	ctx := context.Background()

	token := "test-token-abc"
	email := "user@example.com"
	expiresAt := time.Now().Add(10 * time.Minute)

	if err := store.Create(ctx, token, email, expiresAt); err != nil {
		t.Fatalf("Create: %v", err)
	}

	got, err := store.FindAndDelete(ctx, token)
	if err != nil {
		t.Fatalf("FindAndDelete: %v", err)
	}
	if got != email {
		t.Errorf("email = %q, want %q", got, email)
	}
}

func TestTokenStore_FindAndDelete_Expired(t *testing.T) {
	store, cleanup := setupTokenStore(t)
	defer cleanup()
	ctx := context.Background()

	if err := store.Create(ctx, "expired-token", "user@example.com", time.Now().Add(-1*time.Minute)); err != nil {
		t.Fatalf("Create: %v", err)
	}

	_, err := store.FindAndDelete(ctx, "expired-token")
	if !errors.Is(err, errs.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound for expired token", err)
	}
}

func TestTokenStore_FindAndDelete_NonExistent(t *testing.T) {
	store, cleanup := setupTokenStore(t)
	defer cleanup()

	_, err := store.FindAndDelete(context.Background(), "no-such-token")
	if !errors.Is(err, errs.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestTokenStore_FindAndDelete_Idempotent(t *testing.T) {
	store, cleanup := setupTokenStore(t)
	defer cleanup()
	ctx := context.Background()

	if err := store.Create(ctx, "one-time", "u@e.com", time.Now().Add(10*time.Minute)); err != nil {
		t.Fatalf("Create: %v", err)
	}

	if _, err := store.FindAndDelete(ctx, "one-time"); err != nil {
		t.Fatalf("first FindAndDelete: %v", err)
	}
	_, err := store.FindAndDelete(ctx, "one-time")
	if !errors.Is(err, errs.ErrNotFound) {
		t.Errorf("second call: err = %v, want ErrNotFound", err)
	}
}

func TestTokenStore_DeleteByEmail(t *testing.T) {
	store, cleanup := setupTokenStore(t)
	defer cleanup()
	ctx := context.Background()

	email := "resend@example.com"
	for _, tok := range []string{"tok1", "tok2"} {
		if err := store.Create(ctx, tok, email, time.Now().Add(10*time.Minute)); err != nil {
			t.Fatalf("Create %s: %v", tok, err)
		}
	}

	if err := store.DeleteByEmail(ctx, email); err != nil {
		t.Fatalf("DeleteByEmail: %v", err)
	}

	for _, tok := range []string{"tok1", "tok2"} {
		_, err := store.FindAndDelete(ctx, tok)
		if !errors.Is(err, errs.ErrNotFound) {
			t.Errorf("token %s: err = %v, want ErrNotFound after DeleteByEmail", tok, err)
		}
	}
}
