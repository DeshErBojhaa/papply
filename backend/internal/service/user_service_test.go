package service

import (
	"context"
	"errors"
	"testing"

	"github.com/DeshErBojhaa/apply/backend/internal/crypto"
	"github.com/DeshErBojhaa/apply/backend/internal/domain"
	"github.com/DeshErBojhaa/apply/backend/internal/errs"
)

const testEncKey = "0000000000000000000000000000000000000000000000000000000000000000"

func newTestEncryptor(t *testing.T) *crypto.EmailEncryptor {
	t.Helper()
	e, err := crypto.NewEmailEncryptor(testEncKey)
	if err != nil {
		t.Fatalf("NewEmailEncryptor: %v", err)
	}
	return e
}

// ── Mock store ────────────────────────────────────────────────────────────────

type mockUserStore struct {
	users         map[string]*domain.User // keyed by ID
	emailHashMap  map[string]*domain.User // keyed by email_hash
	updateCalled  bool
	onboardCalled bool
	deleteCalled  bool
	createCalled  bool
	lastCreatedID string
}

func newMockStore() *mockUserStore {
	return &mockUserStore{
		users:        make(map[string]*domain.User),
		emailHashMap: make(map[string]*domain.User),
	}
}

func (m *mockUserStore) FindByID(_ context.Context, id string) (*domain.User, error) {
	u, ok := m.users[id]
	if !ok {
		return nil, errs.ErrNotFound
	}
	// Return a copy so callers (e.g. decryptEmail) don't mutate the stored record.
	cp := *u
	return &cp, nil
}

func (m *mockUserStore) FindByEmailHash(_ context.Context, hash string) (*domain.User, error) {
	u, ok := m.emailHashMap[hash]
	if !ok {
		return nil, errs.ErrNotFound
	}
	return u, nil
}

func (m *mockUserStore) Create(_ context.Context, id, encryptedEmail, emailHash string) error {
	m.createCalled = true
	m.lastCreatedID = id
	u := &domain.User{ID: id, Email: encryptedEmail}
	m.users[id] = u
	m.emailHashMap[emailHash] = u
	return nil
}

func (m *mockUserStore) Update(_ context.Context, u *domain.User) (*domain.User, error) {
	m.updateCalled = true
	stored, ok := m.users[u.ID]
	if !ok {
		return nil, errs.ErrNotFound
	}
	stored.Name = u.Name
	stored.Region = u.Region
	stored.Skills = u.Skills
	stored.PreferredRoles = u.PreferredRoles
	return stored, nil
}

func (m *mockUserStore) SetOnboarded(_ context.Context, id string) error {
	m.onboardCalled = true
	u, ok := m.users[id]
	if !ok {
		return errs.ErrNotFound
	}
	u.Onboarded = true
	return nil
}

func (m *mockUserStore) Delete(_ context.Context, id string) error {
	m.deleteCalled = true
	delete(m.users, id)
	return nil
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func storeUserWithEmail(t *testing.T, store *mockUserStore, enc *crypto.EmailEncryptor, id, email string) *domain.User {
	t.Helper()
	ciphertext, err := enc.Encrypt(email)
	if err != nil {
		t.Fatalf("encrypt: %v", err)
	}
	hash := enc.Hash(email)
	u := &domain.User{ID: id, Email: ciphertext}
	store.users[id] = u
	store.emailHashMap[hash] = u
	return u
}

// ── Tests ─────────────────────────────────────────────────────────────────────

func TestGetProfile_DecryptsEmail(t *testing.T) {
	enc := newTestEncryptor(t)
	store := newMockStore()
	svc := NewUserService(store, enc)

	storeUserWithEmail(t, store, enc, "u1", "user@example.com")

	user, err := svc.GetProfile(context.Background(), "u1")
	if err != nil {
		t.Fatalf("GetProfile: %v", err)
	}
	if user.Email != "user@example.com" {
		t.Errorf("Email = %q, want user@example.com", user.Email)
	}
}

func TestGetProfile_NotFound(t *testing.T) {
	enc := newTestEncryptor(t)
	svc := NewUserService(newMockStore(), enc)

	_, err := svc.GetProfile(context.Background(), "missing")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestUpdateProfile_CallsStore(t *testing.T) {
	enc := newTestEncryptor(t)
	store := newMockStore()
	svc := NewUserService(store, enc)

	storeUserWithEmail(t, store, enc, "u1", "user@example.com")

	_, err := svc.UpdateProfile(context.Background(), "u1", UpdateProfileRequest{Name: "Alice"})
	if err != nil {
		t.Fatalf("UpdateProfile: %v", err)
	}
	if !store.updateCalled {
		t.Error("store.Update was not called")
	}
}

func TestCompleteOnboarding_CallsStore(t *testing.T) {
	enc := newTestEncryptor(t)
	store := newMockStore()
	svc := NewUserService(store, enc)

	storeUserWithEmail(t, store, enc, "u1", "user@example.com")

	if err := svc.CompleteOnboarding(context.Background(), "u1"); err != nil {
		t.Fatalf("CompleteOnboarding: %v", err)
	}
	if !store.onboardCalled {
		t.Error("store.SetOnboarded was not called")
	}
}

func TestFindOrCreate_ExistingUser(t *testing.T) {
	enc := newTestEncryptor(t)
	store := newMockStore()
	svc := NewUserService(store, enc)

	storeUserWithEmail(t, store, enc, "u1", "user@example.com")

	user, err := svc.FindOrCreate(context.Background(), "user@example.com")
	if err != nil {
		t.Fatalf("FindOrCreate: %v", err)
	}
	if user.ID != "u1" {
		t.Errorf("ID = %q, want u1", user.ID)
	}
	if user.Email != "user@example.com" {
		t.Errorf("Email = %q, want user@example.com", user.Email)
	}
	if store.createCalled {
		t.Error("store.Create should not be called for existing user")
	}
}

func TestFindOrCreate_NewUser_EmailEncryptedBeforeStore(t *testing.T) {
	enc := newTestEncryptor(t)
	store := newMockStore()
	svc := NewUserService(store, enc)

	user, err := svc.FindOrCreate(context.Background(), "new@example.com")
	if err != nil {
		t.Fatalf("FindOrCreate: %v", err)
	}
	if !store.createCalled {
		t.Fatal("store.Create was not called for new user")
	}
	// The email stored in the mock should be ciphertext (not plaintext)
	stored := store.users[user.ID]
	if stored.Email == "new@example.com" {
		t.Error("email stored in plain text, expected ciphertext")
	}
	// Returned user should have decrypted email
	if user.Email != "new@example.com" {
		t.Errorf("returned Email = %q, want new@example.com", user.Email)
	}
}

func TestIsOnboarded_ReturnsFlag(t *testing.T) {
	enc := newTestEncryptor(t)
	store := newMockStore()
	svc := NewUserService(store, enc)

	ciphertext, _ := enc.Encrypt("u@e.com")
	store.users["u1"] = &domain.User{ID: "u1", Email: ciphertext, Onboarded: true}

	ok, err := svc.IsOnboarded(context.Background(), "u1")
	if err != nil {
		t.Fatalf("IsOnboarded: %v", err)
	}
	if !ok {
		t.Error("IsOnboarded = false, want true")
	}
}

func TestDeleteUser_CallsStore(t *testing.T) {
	enc := newTestEncryptor(t)
	store := newMockStore()
	svc := NewUserService(store, enc)

	store.users["u1"] = &domain.User{ID: "u1"}

	if err := svc.DeleteUser(context.Background(), "u1"); err != nil {
		t.Fatalf("DeleteUser: %v", err)
	}
	if !store.deleteCalled {
		t.Error("store.Delete was not called")
	}
}

// Verify isNotFound handles errors.Is correctly.
func TestIsNotFound_Helper(t *testing.T) {
	if !isNotFound(errs.ErrNotFound) {
		t.Error("isNotFound(ErrNotFound) = false, want true")
	}
	if isNotFound(nil) {
		t.Error("isNotFound(nil) = true, want false")
	}
	if isNotFound(errors.New("other error")) {
		t.Error("isNotFound(other) = true, want false")
	}
}
