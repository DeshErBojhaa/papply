package postgres

import (
	"context"
	"errors"
	"testing"

	"github.com/DeshErBojhaa/apply/backend/internal/domain"
	"github.com/DeshErBojhaa/apply/backend/internal/errs"
)

func setupUserStore(t *testing.T) (*PgUserStore, func()) {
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
	return NewUserStore(pool), func() { pool.Close() }
}

func TestUserStore_Create_FindByID(t *testing.T) {
	store, cleanup := setupUserStore(t)
	defer cleanup()
	ctx := context.Background()

	if err := store.Create(ctx, "u1", "enc_email", "hash1"); err != nil {
		t.Fatalf("Create: %v", err)
	}

	user, err := store.FindByID(ctx, "u1")
	if err != nil {
		t.Fatalf("FindByID: %v", err)
	}
	if user.ID != "u1" {
		t.Errorf("ID = %q, want u1", user.ID)
	}
	if user.Email != "enc_email" {
		t.Errorf("Email = %q, want enc_email", user.Email)
	}
}

func TestUserStore_Create_DuplicateIDNoError(t *testing.T) {
	store, cleanup := setupUserStore(t)
	defer cleanup()
	ctx := context.Background()

	if err := store.Create(ctx, "u1", "enc1", "hash1"); err != nil {
		t.Fatalf("first Create: %v", err)
	}
	// ON CONFLICT DO NOTHING — should not error
	if err := store.Create(ctx, "u1", "enc2", "hash2"); err != nil {
		t.Errorf("duplicate Create: %v", err)
	}
}

func TestUserStore_FindByID_NotFound(t *testing.T) {
	store, cleanup := setupUserStore(t)
	defer cleanup()

	_, err := store.FindByID(context.Background(), "missing")
	if !errors.Is(err, errs.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestUserStore_FindByEmailHash(t *testing.T) {
	store, cleanup := setupUserStore(t)
	defer cleanup()
	ctx := context.Background()

	if err := store.Create(ctx, "u2", "enc_email2", "hash2"); err != nil {
		t.Fatalf("Create: %v", err)
	}

	user, err := store.FindByEmailHash(ctx, "hash2")
	if err != nil {
		t.Fatalf("FindByEmailHash: %v", err)
	}
	if user.ID != "u2" {
		t.Errorf("ID = %q, want u2", user.ID)
	}
}

func TestUserStore_FindByEmailHash_NotFound(t *testing.T) {
	store, cleanup := setupUserStore(t)
	defer cleanup()

	_, err := store.FindByEmailHash(context.Background(), "nonexistent_hash")
	if !errors.Is(err, errs.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestUserStore_Update(t *testing.T) {
	store, cleanup := setupUserStore(t)
	defer cleanup()
	ctx := context.Background()

	if err := store.Create(ctx, "u3", "enc3", "hash3"); err != nil {
		t.Fatalf("Create: %v", err)
	}

	updated, err := store.Update(ctx, &domain.User{
		ID:             "u3",
		Name:           "Alice",
		Region:         "EU",
		Skills:         []string{"Go", "SQL"},
		RemotePref:     "remote_only",
		EmploymentPref: "full_time",
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Name != "Alice" {
		t.Errorf("Name = %q, want Alice", updated.Name)
	}
	if updated.Region != "EU" {
		t.Errorf("Region = %q, want EU", updated.Region)
	}
	if len(updated.Skills) != 2 {
		t.Errorf("Skills len = %d, want 2", len(updated.Skills))
	}
}

func TestUserStore_SetOnboarded(t *testing.T) {
	store, cleanup := setupUserStore(t)
	defer cleanup()
	ctx := context.Background()

	if err := store.Create(ctx, "u4", "enc4", "hash4"); err != nil {
		t.Fatalf("Create: %v", err)
	}

	if err := store.SetOnboarded(ctx, "u4"); err != nil {
		t.Fatalf("SetOnboarded: %v", err)
	}

	user, _ := store.FindByID(ctx, "u4")
	if !user.Onboarded {
		t.Error("Onboarded = false after SetOnboarded")
	}
}

func TestUserStore_Delete(t *testing.T) {
	store, cleanup := setupUserStore(t)
	defer cleanup()
	ctx := context.Background()

	if err := store.Create(ctx, "u5", "enc5", "hash5"); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := store.Delete(ctx, "u5"); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	_, err := store.FindByID(ctx, "u5")
	if !errors.Is(err, errs.ErrNotFound) {
		t.Errorf("after delete: err = %v, want ErrNotFound", err)
	}
}
