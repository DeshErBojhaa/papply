package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DeshErBojhaa/apply/backend/internal/auth"
)

const authTestSecret = "test-secret"

func mintTestToken(t *testing.T, userID, email string, onboarded bool) string {
	t.Helper()
	tok, err := auth.MintToken(authTestSecret, userID, email, onboarded)
	if err != nil {
		t.Fatalf("MintToken: %v", err)
	}
	return tok
}

// nextHandler is a simple handler that writes 200 OK.
var nextHandler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
})

func TestAuthMiddleware_MissingCookie(t *testing.T) {
	h := AuthMiddleware(authTestSecret)(nextHandler)
	req := httptest.NewRequest(http.MethodGet, "/v1/users/me", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rec.Code)
	}
	assertErrorCode(t, rec, "unauthorized")
}

func TestAuthMiddleware_InvalidCookie(t *testing.T) {
	h := AuthMiddleware(authTestSecret)(nextHandler)
	req := httptest.NewRequest(http.MethodGet, "/v1/users/me", nil)
	req.AddCookie(&http.Cookie{Name: auth.CookieName, Value: "not-a-jwt"})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want 401", rec.Code)
	}
}

func TestAuthMiddleware_ValidToken_PassesThrough(t *testing.T) {
	var capturedUserID string
	capture := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		capturedUserID, _ = UserIDFromContext(r.Context())
	})

	h := AuthMiddleware(authTestSecret)(capture)
	req := httptest.NewRequest(http.MethodGet, "/v1/users/me", nil)
	req.AddCookie(&http.Cookie{Name: auth.CookieName, Value: mintTestToken(t, "user-abc", "u@e.com", false)})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if capturedUserID != "user-abc" {
		t.Errorf("user ID in context = %q, want user-abc", capturedUserID)
	}
}

// mockChecker implements OnboardingChecker for testing.
type mockChecker struct {
	onboarded map[string]bool
}

func (m *mockChecker) IsOnboarded(_ context.Context, userID string) (bool, error) {
	return m.onboarded[userID], nil
}

func TestOnboardingGate_AllowsOnboardingRoutes(t *testing.T) {
	checker := &mockChecker{onboarded: map[string]bool{"u1": false}}
	gate := OnboardingGate(checker)

	// Chain: inject user ID first, then gate
	inner := gate(nextHandler)
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), userIDKey, "u1")
		inner.ServeHTTP(w, r.WithContext(ctx))
	})

	req := httptest.NewRequest(http.MethodGet, "/v1/users/me", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("onboarding allowlist route: status = %d, want 200", rec.Code)
	}
}

func TestOnboardingGate_BlocksNonOnboardedOnProtectedRoute(t *testing.T) {
	checker := &mockChecker{onboarded: map[string]bool{"u1": false}}
	gate := OnboardingGate(checker)

	inner := gate(nextHandler)
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), userIDKey, "u1")
		inner.ServeHTTP(w, r.WithContext(ctx))
	})

	req := httptest.NewRequest(http.MethodGet, "/v1/jobs", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Errorf("blocked route: status = %d, want 403", rec.Code)
	}
	assertErrorCode(t, rec, "forbidden")
}

func TestOnboardingGate_AllowsOnboardedUser(t *testing.T) {
	checker := &mockChecker{onboarded: map[string]bool{"u1": true}}
	gate := OnboardingGate(checker)

	inner := gate(nextHandler)
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := context.WithValue(r.Context(), userIDKey, "u1")
		inner.ServeHTTP(w, r.WithContext(ctx))
	})

	req := httptest.NewRequest(http.MethodGet, "/v1/jobs", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("onboarded user: status = %d, want 200", rec.Code)
	}
}

func assertErrorCode(t *testing.T, rec *httptest.ResponseRecorder, wantCode string) {
	t.Helper()
	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Error.Code != wantCode {
		t.Errorf("error.code = %q, want %q", body.Error.Code, wantCode)
	}
}
