package handler

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DeshErBojhaa/apply/backend/internal/auth"
	"github.com/DeshErBojhaa/apply/backend/internal/crypto"
	"github.com/DeshErBojhaa/apply/backend/internal/domain"
	"github.com/DeshErBojhaa/apply/backend/internal/email"
	"github.com/DeshErBojhaa/apply/backend/internal/errs"
	"github.com/DeshErBojhaa/apply/backend/internal/service"
	"github.com/DeshErBojhaa/apply/backend/internal/store/postgres"
)

const (
	authTestJWTSecret = "auth-handler-test-secret"
	authTestEncKey    = "0000000000000000000000000000000000000000000000000000000000000000"
	authFrontendURL   = "http://frontend.test"
	authBackendURL    = "http://backend.test"
)

// ── HTTP transport for email sender ───────────────────────────────────────────

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func noopEmailSender(t *testing.T) *email.Sender {
	t.Helper()
	c := &http.Client{
		Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusOK,
				Body:       io.NopCloser(strings.NewReader("{}")),
			}, nil
		}),
	}
	return email.NewSender("test-key", "noreply@test.com").WithHTTPClient(c)
}

// ── Mock stores ────────────────────────────────────────────────────────────────

type authMockTokenStore struct {
	tokens              map[string]string // token → email
	deleteByEmailCalled bool
	lastDeletedEmail    string
}

func newAuthMockTokenStore() *authMockTokenStore {
	return &authMockTokenStore{tokens: make(map[string]string)}
}

func (m *authMockTokenStore) Create(_ context.Context, token, emailAddr string, _ time.Time) error {
	m.tokens[token] = emailAddr
	return nil
}

func (m *authMockTokenStore) FindAndDelete(_ context.Context, token string) (string, error) {
	emailAddr, ok := m.tokens[token]
	if !ok {
		return "", errs.ErrNotFound
	}
	delete(m.tokens, token)
	return emailAddr, nil
}

func (m *authMockTokenStore) DeleteByEmail(_ context.Context, emailAddr string) error {
	m.deleteByEmailCalled = true
	m.lastDeletedEmail = emailAddr
	for tok, e := range m.tokens {
		if e == emailAddr {
			delete(m.tokens, tok)
		}
	}
	return nil
}

func (m *authMockTokenStore) DeleteExpired(_ context.Context) (int64, error) { return 0, nil }

type authMockOAuthStore struct{}

func (m *authMockOAuthStore) FindUserByProvider(_ context.Context, _, _ string) (*domain.User, error) {
	return nil, errs.ErrNotFound
}

func (m *authMockOAuthStore) LinkAccount(_ context.Context, _, _, _ string) error { return nil }

type authMockAuditStore struct{}

func (m *authMockAuditStore) Log(_ context.Context, _ postgres.AuditEntry) error { return nil }

// authMockUserStore is an in-memory UserStore for building UserService in handler tests.
type authMockUserStore struct {
	users        map[string]*domain.User
	emailHashMap map[string]*domain.User
}

func newAuthMockUserStore() *authMockUserStore {
	return &authMockUserStore{
		users:        make(map[string]*domain.User),
		emailHashMap: make(map[string]*domain.User),
	}
}

func (m *authMockUserStore) FindByID(_ context.Context, id string) (*domain.User, error) {
	u, ok := m.users[id]
	if !ok {
		return nil, errs.ErrNotFound
	}
	return u, nil
}

func (m *authMockUserStore) FindByEmailHash(_ context.Context, hash string) (*domain.User, error) {
	u, ok := m.emailHashMap[hash]
	if !ok {
		return nil, errs.ErrNotFound
	}
	return u, nil
}

func (m *authMockUserStore) Create(_ context.Context, id, encryptedEmail, emailHash string) error {
	u := &domain.User{ID: id, Email: encryptedEmail}
	m.users[id] = u
	m.emailHashMap[emailHash] = u
	return nil
}

func (m *authMockUserStore) Update(_ context.Context, u *domain.User) (*domain.User, error) {
	stored, ok := m.users[u.ID]
	if !ok {
		return nil, errs.ErrNotFound
	}
	stored.Name = u.Name
	stored.Region = u.Region
	stored.Skills = u.Skills
	stored.PreferredRoles = u.PreferredRoles
	stored.Seniority = u.Seniority
	stored.RemotePref = u.RemotePref
	stored.EmploymentPref = u.EmploymentPref
	cp := *stored
	return &cp, nil
}

func (m *authMockUserStore) SetOnboarded(_ context.Context, id string) error {
	if u, ok := m.users[id]; ok {
		u.Onboarded = true
	}
	return nil
}

func (m *authMockUserStore) Delete(_ context.Context, id string) error {
	delete(m.users, id)
	return nil
}

// ── Builder ────────────────────────────────────────────────────────────────────

func newAuthTestEncryptor(t *testing.T) *crypto.EmailEncryptor {
	t.Helper()
	enc, err := crypto.NewEmailEncryptor(authTestEncKey)
	if err != nil {
		t.Fatalf("NewEmailEncryptor: %v", err)
	}
	return enc
}

func buildAuthHandler(t *testing.T, tokenStore postgres.TokenStore, userStore postgres.UserStore) *AuthHandler {
	t.Helper()
	svc := service.NewUserService(userStore, newAuthTestEncryptor(t))
	return &AuthHandler{
		tokenStore:   tokenStore,
		oauthStore:   &authMockOAuthStore{},
		auditStore:   &authMockAuditStore{},
		userService:  svc,
		emailSender:  noopEmailSender(t),
		jwtSecret:    authTestJWTSecret,
		frontendURL:  authFrontendURL,
		backendURL:   authBackendURL,
		secureCookie: false,
	}
}

// ── SendMagicLink tests ────────────────────────────────────────────────────────

func TestSendMagicLink_MissingAtSign(t *testing.T) {
	h := buildAuthHandler(t, newAuthMockTokenStore(), newAuthMockUserStore())
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/magic-link",
		strings.NewReader(`{"email":"notanemail"}`))
	rec := httptest.NewRecorder()

	h.SendMagicLink(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestSendMagicLink_EmptyEmail(t *testing.T) {
	h := buildAuthHandler(t, newAuthMockTokenStore(), newAuthMockUserStore())
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/magic-link",
		strings.NewReader(`{"email":""}`))
	rec := httptest.NewRecorder()

	h.SendMagicLink(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
}

func TestSendMagicLink_Valid_InvalidatesOldTokens(t *testing.T) {
	tokenStore := newAuthMockTokenStore()
	_ = tokenStore.Create(context.Background(), "old-token", "user@example.com", time.Now().Add(time.Minute))

	h := buildAuthHandler(t, tokenStore, newAuthMockUserStore())
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/magic-link",
		strings.NewReader(`{"email":"user@example.com"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	h.SendMagicLink(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
	if !tokenStore.deleteByEmailCalled {
		t.Error("DeleteByEmail not called — old tokens not invalidated")
	}
	if tokenStore.lastDeletedEmail != "user@example.com" {
		t.Errorf("deleted email = %q, want user@example.com", tokenStore.lastDeletedEmail)
	}
	// old token deleted, new one stored
	if _, err := tokenStore.FindAndDelete(context.Background(), "old-token"); err == nil {
		t.Error("old token still present after SendMagicLink")
	}
	if len(tokenStore.tokens) == 0 {
		t.Error("no new token stored after SendMagicLink")
	}
}

// ── VerifyMagicLink tests ──────────────────────────────────────────────────────

func TestVerifyMagicLink_MissingToken(t *testing.T) {
	h := buildAuthHandler(t, newAuthMockTokenStore(), newAuthMockUserStore())
	req := httptest.NewRequest(http.MethodGet, "/v1/auth/callback/magic-link", nil)
	rec := httptest.NewRecorder()

	h.VerifyMagicLink(rec, req)

	if rec.Code != http.StatusFound {
		t.Errorf("status = %d, want 302", rec.Code)
	}
	if loc := rec.Header().Get("Location"); !strings.Contains(loc, "error=invalid_link") {
		t.Errorf("Location = %q, want error=invalid_link", loc)
	}
}

func TestVerifyMagicLink_InvalidToken(t *testing.T) {
	h := buildAuthHandler(t, newAuthMockTokenStore(), newAuthMockUserStore())
	req := httptest.NewRequest(http.MethodGet, "/v1/auth/callback/magic-link?token=no-such-token", nil)
	rec := httptest.NewRecorder()

	h.VerifyMagicLink(rec, req)

	if rec.Code != http.StatusFound {
		t.Errorf("status = %d, want 302", rec.Code)
	}
	if loc := rec.Header().Get("Location"); !strings.Contains(loc, "error=invalid_link") {
		t.Errorf("Location = %q, want error=invalid_link", loc)
	}
}

func TestVerifyMagicLink_NewUser_RedirectsToOnboarding(t *testing.T) {
	tokenStore := newAuthMockTokenStore()
	_ = tokenStore.Create(context.Background(), "good-token", "new@example.com", time.Now().Add(time.Minute))

	h := buildAuthHandler(t, tokenStore, newAuthMockUserStore())
	req := httptest.NewRequest(http.MethodGet, "/v1/auth/callback/magic-link?token=good-token", nil)
	rec := httptest.NewRecorder()

	h.VerifyMagicLink(rec, req)

	if rec.Code != http.StatusFound {
		t.Errorf("status = %d, want 302", rec.Code)
	}
	if loc := rec.Header().Get("Location"); !strings.Contains(loc, "/onboarding") {
		t.Errorf("Location = %q, want /onboarding for new user", loc)
	}
	if !hasSessionCookie(rec) {
		t.Error("session cookie not set after magic link verification")
	}
}

func TestVerifyMagicLink_OnboardedUser_RedirectsToDashboard(t *testing.T) {
	enc := newAuthTestEncryptor(t)
	userStore := newAuthMockUserStore()

	ciphertext, err := enc.Encrypt("returning@example.com")
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	hash := enc.Hash("returning@example.com")
	existing := &domain.User{ID: "existing-user", Email: ciphertext, Onboarded: true}
	userStore.users[existing.ID] = existing
	userStore.emailHashMap[hash] = existing

	tokenStore := newAuthMockTokenStore()
	_ = tokenStore.Create(context.Background(), "return-token", "returning@example.com", time.Now().Add(time.Minute))

	h := buildAuthHandler(t, tokenStore, userStore)
	req := httptest.NewRequest(http.MethodGet, "/v1/auth/callback/magic-link?token=return-token", nil)
	rec := httptest.NewRecorder()

	h.VerifyMagicLink(rec, req)

	if rec.Code != http.StatusFound {
		t.Errorf("status = %d, want 302", rec.Code)
	}
	if loc := rec.Header().Get("Location"); !strings.Contains(loc, "/dashboard") {
		t.Errorf("Location = %q, want /dashboard for onboarded user", loc)
	}
}

// ── GetSession tests ───────────────────────────────────────────────────────────

func TestGetSession_NoCookie(t *testing.T) {
	h := buildAuthHandler(t, newAuthMockTokenStore(), newAuthMockUserStore())
	req := httptest.NewRequest(http.MethodGet, "/v1/auth/session", nil)
	rec := httptest.NewRecorder()

	h.GetSession(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
	resp := decodeJSONMap(t, rec)
	if resp["authenticated"] != false {
		t.Errorf("authenticated = %v, want false", resp["authenticated"])
	}
}

func TestGetSession_InvalidJWT(t *testing.T) {
	h := buildAuthHandler(t, newAuthMockTokenStore(), newAuthMockUserStore())
	req := httptest.NewRequest(http.MethodGet, "/v1/auth/session", nil)
	req.AddCookie(&http.Cookie{Name: auth.CookieName, Value: "not.a.jwt"})
	rec := httptest.NewRecorder()

	h.GetSession(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
	resp := decodeJSONMap(t, rec)
	if resp["authenticated"] != false {
		t.Errorf("authenticated = %v, want false", resp["authenticated"])
	}
}

func TestGetSession_ValidJWT(t *testing.T) {
	h := buildAuthHandler(t, newAuthMockTokenStore(), newAuthMockUserStore())
	tok, err := auth.MintToken(authTestJWTSecret, "user-abc", "user@example.com", true)
	if err != nil {
		t.Fatalf("MintToken: %v", err)
	}
	req := httptest.NewRequest(http.MethodGet, "/v1/auth/session", nil)
	req.AddCookie(&http.Cookie{Name: auth.CookieName, Value: tok})
	rec := httptest.NewRecorder()

	h.GetSession(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
	resp := decodeJSONMap(t, rec)
	if resp["authenticated"] != true {
		t.Errorf("authenticated = %v, want true", resp["authenticated"])
	}
	if resp["onboarded"] != true {
		t.Errorf("onboarded = %v, want true", resp["onboarded"])
	}
	user, ok := resp["user"].(map[string]any)
	if !ok {
		t.Fatal("user field missing or wrong type")
	}
	if user["id"] != "user-abc" {
		t.Errorf("user.id = %v, want user-abc", user["id"])
	}
	if user["email"] != "user@example.com" {
		t.Errorf("user.email = %v, want user@example.com", user["email"])
	}
}

// ── SignOut tests ──────────────────────────────────────────────────────────────

func TestSignOut_ClearsCookie(t *testing.T) {
	h := buildAuthHandler(t, newAuthMockTokenStore(), newAuthMockUserStore())
	tok, err := auth.MintToken(authTestJWTSecret, "user-abc", "user@example.com", false)
	if err != nil {
		t.Fatalf("MintToken: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/signout", nil)
	req.AddCookie(&http.Cookie{Name: auth.CookieName, Value: tok})
	rec := httptest.NewRecorder()

	h.SignOut(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
	c := findCookie(rec, auth.CookieName)
	if c == nil {
		t.Fatal("Set-Cookie header not present after signout")
	}
	if c.MaxAge != 0 {
		t.Errorf("MaxAge = %d, want 0 (cookie cleared)", c.MaxAge)
	}
}

func TestSignOut_WithoutCookie_Returns200(t *testing.T) {
	h := buildAuthHandler(t, newAuthMockTokenStore(), newAuthMockUserStore())
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/signout", nil)
	rec := httptest.NewRecorder()

	h.SignOut(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
}

// ── Test helpers ───────────────────────────────────────────────────────────────

func decodeJSONMap(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.NewDecoder(rec.Body).Decode(&m); err != nil {
		t.Fatalf("decode response body: %v", err)
	}
	return m
}

func hasSessionCookie(rec *httptest.ResponseRecorder) bool {
	return findCookie(rec, auth.CookieName) != nil
}

func findCookie(rec *httptest.ResponseRecorder, name string) *http.Cookie {
	for _, c := range rec.Result().Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}
