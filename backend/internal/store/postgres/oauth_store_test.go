package postgres

import (
	"context"
	"errors"
	"testing"

	"github.com/DeshErBojhaa/apply/backend/internal/errs"
)

func setupOAuthStore(t *testing.T) (*PgOAuthStore, *PgUserStore, func()) {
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
	return NewOAuthStore(pool), NewUserStore(pool), func() { pool.Close() }
}

func TestOAuthStore_LinkAndFindByProvider(t *testing.T) {
	oauthStore, userStore, cleanup := setupOAuthStore(t)
	defer cleanup()
	ctx := context.Background()

	// Create a user first
	if err := userStore.Create(ctx, "user-oauth-1", "enc_email", "hash1"); err != nil {
		t.Fatalf("Create user: %v", err)
	}

	// Link an OAuth account
	if err := oauthStore.LinkAccount(ctx, "user-oauth-1", "google", "google-id-123"); err != nil {
		t.Fatalf("LinkAccount: %v", err)
	}

	// Find the user by provider
	user, err := oauthStore.FindUserByProvider(ctx, "google", "google-id-123")
	if err != nil {
		t.Fatalf("FindUserByProvider: %v", err)
	}
	if user.ID != "user-oauth-1" {
		t.Errorf("user.ID = %q, want user-oauth-1", user.ID)
	}
}

func TestOAuthStore_FindByProvider_NotFound(t *testing.T) {
	oauthStore, _, cleanup := setupOAuthStore(t)
	defer cleanup()

	_, err := oauthStore.FindUserByProvider(context.Background(), "google", "no-such-id")
	if !errors.Is(err, errs.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestOAuthStore_LinkAccount_IdempotentOnConflict(t *testing.T) {
	oauthStore, userStore, cleanup := setupOAuthStore(t)
	defer cleanup()
	ctx := context.Background()

	if err := userStore.Create(ctx, "user-oauth-2", "enc2", "hash2"); err != nil {
		t.Fatalf("Create user: %v", err)
	}

	// Link twice — ON CONFLICT DO NOTHING, should not error
	if err := oauthStore.LinkAccount(ctx, "user-oauth-2", "github", "gh-456"); err != nil {
		t.Fatalf("first LinkAccount: %v", err)
	}
	if err := oauthStore.LinkAccount(ctx, "user-oauth-2", "github", "gh-456"); err != nil {
		t.Errorf("second LinkAccount (duplicate): %v", err)
	}
}

func TestOAuthStore_MultipleProvidersForSameUser(t *testing.T) {
	oauthStore, userStore, cleanup := setupOAuthStore(t)
	defer cleanup()
	ctx := context.Background()

	if err := userStore.Create(ctx, "user-oauth-3", "enc3", "hash3"); err != nil {
		t.Fatalf("Create user: %v", err)
	}

	// Link both Google and GitHub to the same user
	if err := oauthStore.LinkAccount(ctx, "user-oauth-3", "google", "g-abc"); err != nil {
		t.Fatalf("LinkAccount google: %v", err)
	}
	if err := oauthStore.LinkAccount(ctx, "user-oauth-3", "github", "gh-abc"); err != nil {
		t.Fatalf("LinkAccount github: %v", err)
	}

	u1, err := oauthStore.FindUserByProvider(ctx, "google", "g-abc")
	if err != nil {
		t.Fatalf("FindUserByProvider google: %v", err)
	}
	u2, err := oauthStore.FindUserByProvider(ctx, "github", "gh-abc")
	if err != nil {
		t.Fatalf("FindUserByProvider github: %v", err)
	}
	if u1.ID != "user-oauth-3" || u2.ID != "user-oauth-3" {
		t.Errorf("expected both providers to resolve to user-oauth-3")
	}
}
