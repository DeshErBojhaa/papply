package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DeshErBojhaa/apply/backend/internal/auth"
	"github.com/DeshErBojhaa/apply/backend/internal/crypto"
	"github.com/DeshErBojhaa/apply/backend/internal/domain"
	"github.com/DeshErBojhaa/apply/backend/internal/middleware"
	"github.com/DeshErBojhaa/apply/backend/internal/service"
	"github.com/DeshErBojhaa/apply/backend/internal/store/postgres"
)

const userHandlerTestJWTSecret = "user-handler-test-secret"
const userHandlerTestEncKey = "1111111111111111111111111111111111111111111111111111111111111111"

// ── Builder ────────────────────────────────────────────────────────────────────

func buildUserHandler(t *testing.T, userStore postgres.UserStore) (*UserHandler, *service.UserService) {
	t.Helper()
	enc, err := crypto.NewEmailEncryptor(userHandlerTestEncKey)
	if err != nil {
		t.Fatalf("NewEmailEncryptor: %v", err)
	}
	svc := service.NewUserService(userStore, enc)
	h := NewUserHandler(svc, &authMockAuditStore{}, userHandlerTestJWTSecret, false)
	return h, svc
}

// authWithUserID wraps a request in the AuthMiddleware so that userID is
// set in the request context by the time the handler runs.
func authWithUserID(req *http.Request, userID, email string, onboarded bool) *http.Request {
	tok, err := auth.MintToken(userHandlerTestJWTSecret, userID, email, onboarded)
	if err != nil {
		panic(err)
	}
	req.AddCookie(&http.Cookie{Name: auth.CookieName, Value: tok})

	// Run the request through AuthMiddleware to populate context.
	var authedReq *http.Request
	mw := middleware.AuthMiddleware(userHandlerTestJWTSecret)
	mw(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		authedReq = r
	})).ServeHTTP(httptest.NewRecorder(), req)
	return authedReq
}

// seedUser creates a user in the store with encrypted email and returns it.
func seedUser(t *testing.T, store *authMockUserStore, id, email string, onboarded bool) *domain.User {
	t.Helper()
	enc, err := crypto.NewEmailEncryptor(userHandlerTestEncKey)
	if err != nil {
		t.Fatalf("NewEmailEncryptor: %v", err)
	}
	ciphertext, err := enc.Encrypt(email)
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	hash := enc.Hash(email)
	u := &domain.User{
		ID:        id,
		Email:     ciphertext,
		Onboarded: onboarded,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	store.users[id] = u
	store.emailHashMap[hash] = u
	return u
}

// ── GetProfile tests ───────────────────────────────────────────────────────────

func TestGetProfile_ReturnsUserWithDecryptedEmail(t *testing.T) {
	store := newAuthMockUserStore()
	seedUser(t, store, "u1", "alice@example.com", false)

	h, _ := buildUserHandler(t, store)

	req := authWithUserID(
		httptest.NewRequest(http.MethodGet, "/v1/users/me", nil),
		"u1", "alice@example.com", false,
	)
	rec := httptest.NewRecorder()
	h.GetProfile(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
	var resp userResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.ID != "u1" {
		t.Errorf("id = %q, want u1", resp.ID)
	}
	if resp.Email != "alice@example.com" {
		t.Errorf("email = %q, want alice@example.com (decrypted)", resp.Email)
	}
}

func TestGetProfile_NotFound_Returns404(t *testing.T) {
	store := newAuthMockUserStore()
	h, _ := buildUserHandler(t, store)

	req := authWithUserID(
		httptest.NewRequest(http.MethodGet, "/v1/users/me", nil),
		"missing-id", "x@y.com", false,
	)
	rec := httptest.NewRecorder()
	h.GetProfile(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

// ── UpdateProfile tests ────────────────────────────────────────────────────────

func TestUpdateProfile_UpdatesAndReturnsUser(t *testing.T) {
	store := newAuthMockUserStore()
	seedUser(t, store, "u2", "bob@example.com", false)
	h, _ := buildUserHandler(t, store)

	body := `{"name":"Bob","region":"US","skills":["Go","SQL"]}`
	req := authWithUserID(
		httptest.NewRequest(http.MethodPut, "/v1/users/me", strings.NewReader(body)),
		"u2", "bob@example.com", false,
	)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.UpdateProfile(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
	var resp userResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.Name != "Bob" {
		t.Errorf("name = %q, want Bob", resp.Name)
	}
	if resp.Region != "US" {
		t.Errorf("region = %q, want US", resp.Region)
	}
}

func TestUpdateProfile_BadJSON_Returns400(t *testing.T) {
	store := newAuthMockUserStore()
	seedUser(t, store, "u3", "c@example.com", false)
	h, _ := buildUserHandler(t, store)

	req := authWithUserID(
		httptest.NewRequest(http.MethodPut, "/v1/users/me", strings.NewReader(`not json`)),
		"u3", "c@example.com", false,
	)
	rec := httptest.NewRecorder()
	h.UpdateProfile(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

// ── CompleteOnboarding tests ───────────────────────────────────────────────────

func TestCompleteOnboarding_Returns200AndSetsFlag(t *testing.T) {
	store := newAuthMockUserStore()
	seedUser(t, store, "u4", "d@example.com", false)
	h, _ := buildUserHandler(t, store)

	req := authWithUserID(
		httptest.NewRequest(http.MethodPost, "/v1/users/me/onboarding", nil),
		"u4", "d@example.com", false,
	)
	rec := httptest.NewRecorder()
	h.CompleteOnboarding(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
	// Verify onboarded flag was set in store
	ctx := context.Background()
	u, err := store.FindByID(ctx, "u4")
	if err != nil {
		t.Fatalf("FindByID after onboarding: %v", err)
	}
	if !u.Onboarded {
		t.Error("Onboarded = false after CompleteOnboarding")
	}
}
