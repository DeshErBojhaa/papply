package handler

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	goredis "github.com/redis/go-redis/v9"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"

	"github.com/DeshErBojhaa/apply/backend/internal/auth"
	"github.com/DeshErBojhaa/apply/backend/internal/email"
	"github.com/DeshErBojhaa/apply/backend/internal/errs"
	"github.com/DeshErBojhaa/apply/backend/internal/service"
	"github.com/DeshErBojhaa/apply/backend/internal/store/postgres"
)

const (
	magicLinkTTL  = 10 * time.Minute
	oauthStateTTL = 10 * time.Minute
)

// oauthHTTPClient is used for fetching user info from OAuth providers.
// A 10s timeout prevents goroutine leaks if Google/GitHub is slow or unresponsive.
var oauthHTTPClient = &http.Client{Timeout: 10 * time.Second}

// AuthHandler handles all authentication endpoints.
type AuthHandler struct {
	tokenStore       postgres.TokenStore
	oauthStore       postgres.OAuthStore
	auditStore       postgres.AuditStore
	userService      *service.UserService
	emailSender      *email.Sender
	jwtSecret        string
	frontendURL      string
	backendURL       string
	secureCookie     bool
	devEmailOverride string         // when set, all emails are redirected here (dev only)
	googleOAuth      *oauth2.Config // nil if not configured
	githubOAuth      *oauth2.Config // nil if not configured
	redisClient      *goredis.Client
}

// AuthHandlerConfig holds all dependencies for the AuthHandler.
type AuthHandlerConfig struct {
	TokenStore       postgres.TokenStore
	OAuthStore       postgres.OAuthStore
	AuditStore       postgres.AuditStore
	UserService      *service.UserService
	EmailSender      *email.Sender
	JWTSecret        string
	FrontendURL      string
	BackendURL       string
	SecureCookie     bool
	DevEmailOverride string // dev only: redirect all emails to this address
	RedisClient      *goredis.Client
	// OAuth — provide non-nil config to enable each provider
	GoogleClientID     string
	GoogleClientSecret string
	GithubClientID     string
	GithubClientSecret string
}

// NewAuthHandler creates an AuthHandler from config.
func NewAuthHandler(cfg AuthHandlerConfig) *AuthHandler {
	h := &AuthHandler{
		tokenStore:       cfg.TokenStore,
		oauthStore:       cfg.OAuthStore,
		auditStore:       cfg.AuditStore,
		userService:      cfg.UserService,
		emailSender:      cfg.EmailSender,
		jwtSecret:        cfg.JWTSecret,
		frontendURL:      cfg.FrontendURL,
		backendURL:       cfg.BackendURL,
		secureCookie:     cfg.SecureCookie,
		devEmailOverride: cfg.DevEmailOverride,
		redisClient:      cfg.RedisClient,
	}

	if cfg.GoogleClientID != "" && cfg.GoogleClientSecret != "" {
		h.googleOAuth = &oauth2.Config{
			ClientID:     cfg.GoogleClientID,
			ClientSecret: cfg.GoogleClientSecret,
			RedirectURL:  cfg.BackendURL + "/v1/auth/callback/google",
			Endpoint:     google.Endpoint,
			Scopes:       []string{"openid", "email", "profile"},
		}
	}

	if cfg.GithubClientID != "" && cfg.GithubClientSecret != "" {
		h.githubOAuth = &oauth2.Config{
			ClientID:     cfg.GithubClientID,
			ClientSecret: cfg.GithubClientSecret,
			RedirectURL:  cfg.BackendURL + "/v1/auth/callback/github",
			Endpoint: oauth2.Endpoint{
				AuthURL:  "https://github.com/login/oauth/authorize",
				TokenURL: "https://github.com/login/oauth/access_token",
			},
			Scopes: []string{"read:user", "user:email"},
		}
	}

	return h
}

// ── Magic Link ────────────────────────────────────────────────────────────────

// SendMagicLink handles POST /v1/auth/magic-link.
func (h *AuthHandler) SendMagicLink(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, errBadJSON)
		return
	}
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if req.Email == "" || !strings.Contains(req.Email, "@") {
		respondError(w, errs.NewValidation("invalid email address"))
		return
	}

	// Invalidate any existing tokens for this email
	_ = h.tokenStore.DeleteByEmail(r.Context(), req.Email)

	token, err := generateToken()
	if err != nil {
		respondError(w, fmt.Errorf("generate token: %w", err))
		return
	}

	expiresAt := time.Now().Add(magicLinkTTL)
	if err := h.tokenStore.Create(r.Context(), token, req.Email, expiresAt); err != nil {
		respondError(w, fmt.Errorf("store token: %w", err))
		return
	}

	callbackURL := h.backendURL + "/v1/auth/callback/magic-link?token=" + token

	// Always log the URL in development so you can test without a real email provider.
	if h.devEmailOverride != "" {
		slog.Info("magic link (dev)", "url", callbackURL, "original_email", req.Email, "sending_to", h.devEmailOverride)
	}

	sendTo := req.Email
	if h.devEmailOverride != "" {
		sendTo = h.devEmailOverride
	}
	if err := h.emailSender.SendMagicLink(sendTo, callbackURL); err != nil {
		slog.Error("send magic link email failed", "error", err)
		slog.Info("magic link (dev fallback)", "url", callbackURL, "email", req.Email)
	}

	respondJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// VerifyMagicLink handles GET /v1/auth/callback/magic-link.
func (h *AuthHandler) VerifyMagicLink(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if token == "" {
		http.Redirect(w, r, h.frontendURL+"/auth/signin?error=invalid_link", http.StatusFound)
		return
	}

	emailAddr, err := h.tokenStore.FindAndDelete(r.Context(), token)
	if err != nil {
		h.audit(r.Context(), "", "auth.login_failed", "session", "", map[string]string{"reason": "invalid_token", "provider": "magic_link"})
		http.Redirect(w, r, h.frontendURL+"/auth/signin?error=invalid_link", http.StatusFound)
		return
	}

	user, err := h.userService.FindOrCreate(r.Context(), emailAddr)
	if err != nil {
		slog.Error("magic link: find or create user", "error", err)
		http.Redirect(w, r, h.frontendURL+"/auth/signin?error=server_error", http.StatusFound)
		return
	}

	if err := h.mintAndSetCookie(w, user.ID, user.Email, user.Onboarded); err != nil {
		slog.Error("magic link: mint token", "error", err)
		http.Redirect(w, r, h.frontendURL+"/auth/signin?error=server_error", http.StatusFound)
		return
	}

	h.audit(r.Context(), user.ID, "auth.login", "user", user.ID, map[string]string{"provider": "magic_link"})

	if user.Onboarded {
		http.Redirect(w, r, h.frontendURL+"/dashboard", http.StatusFound)
	} else {
		http.Redirect(w, r, h.frontendURL+"/onboarding", http.StatusFound)
	}
}

// ── Google OAuth ──────────────────────────────────────────────────────────────

// GoogleRedirect handles GET /v1/auth/google.
func (h *AuthHandler) GoogleRedirect(w http.ResponseWriter, r *http.Request) {
	if h.googleOAuth == nil {
		http.Redirect(w, r, h.frontendURL+"/auth/signin?error=oauth_not_configured", http.StatusFound)
		return
	}
	state, err := h.storeOAuthState(r.Context())
	if err != nil {
		http.Redirect(w, r, h.frontendURL+"/auth/signin?error=server_error", http.StatusFound)
		return
	}
	http.Redirect(w, r, h.googleOAuth.AuthCodeURL(state), http.StatusFound)
}

// GoogleCallback handles GET /v1/auth/callback/google.
func (h *AuthHandler) GoogleCallback(w http.ResponseWriter, r *http.Request) {
	if h.googleOAuth == nil {
		http.Redirect(w, r, h.frontendURL+"/auth/signin?error=oauth_not_configured", http.StatusFound)
		return
	}

	if !h.validateOAuthState(r.Context(), r.URL.Query().Get("state")) {
		http.Redirect(w, r, h.frontendURL+"/auth/signin?error=invalid_state", http.StatusFound)
		return
	}

	token, err := h.googleOAuth.Exchange(r.Context(), r.URL.Query().Get("code"))
	if err != nil {
		slog.Error("google oauth exchange", "error", err)
		http.Redirect(w, r, h.frontendURL+"/auth/signin?error=oauth_failed", http.StatusFound)
		return
	}

	info, err := fetchGoogleUserInfo(r.Context(), token.AccessToken)
	if err != nil || info.Email == "" {
		slog.Error("google fetch user info", "error", err)
		http.Redirect(w, r, h.frontendURL+"/auth/signin?error=oauth_failed", http.StatusFound)
		return
	}

	h.handleOAuthUser(w, r, "google", info.ID, info.Email)
}

// ── GitHub OAuth ──────────────────────────────────────────────────────────────

// GithubRedirect handles GET /v1/auth/github.
func (h *AuthHandler) GithubRedirect(w http.ResponseWriter, r *http.Request) {
	if h.githubOAuth == nil {
		http.Redirect(w, r, h.frontendURL+"/auth/signin?error=oauth_not_configured", http.StatusFound)
		return
	}
	state, err := h.storeOAuthState(r.Context())
	if err != nil {
		http.Redirect(w, r, h.frontendURL+"/auth/signin?error=server_error", http.StatusFound)
		return
	}
	http.Redirect(w, r, h.githubOAuth.AuthCodeURL(state), http.StatusFound)
}

// GithubCallback handles GET /v1/auth/callback/github.
func (h *AuthHandler) GithubCallback(w http.ResponseWriter, r *http.Request) {
	if h.githubOAuth == nil {
		http.Redirect(w, r, h.frontendURL+"/auth/signin?error=oauth_not_configured", http.StatusFound)
		return
	}

	if !h.validateOAuthState(r.Context(), r.URL.Query().Get("state")) {
		http.Redirect(w, r, h.frontendURL+"/auth/signin?error=invalid_state", http.StatusFound)
		return
	}

	token, err := h.githubOAuth.Exchange(r.Context(), r.URL.Query().Get("code"))
	if err != nil {
		slog.Error("github oauth exchange", "error", err)
		http.Redirect(w, r, h.frontendURL+"/auth/signin?error=oauth_failed", http.StatusFound)
		return
	}

	githubID, emailAddr, err := fetchGithubUserInfo(r.Context(), token.AccessToken)
	if err != nil || emailAddr == "" {
		slog.Error("github fetch user info", "error", err)
		http.Redirect(w, r, h.frontendURL+"/auth/signin?error=oauth_failed", http.StatusFound)
		return
	}

	h.handleOAuthUser(w, r, "github", githubID, emailAddr)
}

// ── Session & Sign-out ────────────────────────────────────────────────────────

// GetSession handles GET /v1/auth/session. Public endpoint — no auth middleware.
func (h *AuthHandler) GetSession(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(auth.CookieName)
	if err != nil {
		respondJSON(w, http.StatusOK, map[string]any{"authenticated": false})
		return
	}

	claims, err := auth.ParseToken(cookie.Value, h.jwtSecret)
	if err != nil {
		auth.ClearSessionCookie(w, h.secureCookie)
		respondJSON(w, http.StatusOK, map[string]any{"authenticated": false})
		return
	}

	respondJSON(w, http.StatusOK, map[string]any{
		"authenticated": true,
		"onboarded":     claims.Onboarded,
		"user": map[string]string{
			"id":    claims.Subject,
			"email": claims.Email,
		},
	})
}

// SignOut handles POST /v1/auth/signout.
func (h *AuthHandler) SignOut(w http.ResponseWriter, r *http.Request) {
	// Best-effort: extract user ID from cookie for audit log
	if cookie, err := r.Cookie(auth.CookieName); err == nil {
		if claims, err := auth.ParseToken(cookie.Value, h.jwtSecret); err == nil {
			h.audit(r.Context(), claims.Subject, "auth.signout", "session", claims.Subject, nil)
		}
	}
	auth.ClearSessionCookie(w, h.secureCookie)
	respondJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func (h *AuthHandler) handleOAuthUser(w http.ResponseWriter, r *http.Request, provider, providerID, emailAddr string) {
	// Check if this OAuth account is already linked
	user, err := h.oauthStore.FindUserByProvider(r.Context(), provider, providerID)
	if err != nil && err != errs.ErrNotFound {
		slog.Error("oauth: find user by provider", "provider", provider, "error", err)
		http.Redirect(w, r, h.frontendURL+"/auth/signin?error=server_error", http.StatusFound)
		return
	}

	if user == nil {
		// New OAuth login — find or create user by email, then link account
		user, err = h.userService.FindOrCreate(r.Context(), emailAddr)
		if err != nil {
			slog.Error("oauth: find or create user", "provider", provider, "error", err)
			http.Redirect(w, r, h.frontendURL+"/auth/signin?error=server_error", http.StatusFound)
			return
		}
		if err := h.oauthStore.LinkAccount(r.Context(), user.ID, provider, providerID); err != nil {
			slog.Error("oauth: link account", "provider", provider, "error", err)
			// Non-fatal — user is created, just log
		}
	}

	if err := h.mintAndSetCookie(w, user.ID, user.Email, user.Onboarded); err != nil {
		slog.Error("oauth: mint token", "provider", provider, "error", err)
		http.Redirect(w, r, h.frontendURL+"/auth/signin?error=server_error", http.StatusFound)
		return
	}

	h.audit(r.Context(), user.ID, "auth.login", "user", user.ID, map[string]string{"provider": provider})

	if user.Onboarded {
		http.Redirect(w, r, h.frontendURL+"/dashboard", http.StatusFound)
	} else {
		http.Redirect(w, r, h.frontendURL+"/onboarding", http.StatusFound)
	}
}

func (h *AuthHandler) mintAndSetCookie(w http.ResponseWriter, userID, emailAddr string, onboarded bool) error {
	token, err := auth.MintToken(h.jwtSecret, userID, emailAddr, onboarded)
	if err != nil {
		return err
	}
	auth.SetSessionCookie(w, token, h.secureCookie)
	return nil
}

func (h *AuthHandler) storeOAuthState(ctx context.Context) (string, error) {
	state, err := generateToken()
	if err != nil {
		return "", err
	}
	if err := h.redisClient.Set(ctx, "oauth_state:"+state, "1", oauthStateTTL).Err(); err != nil {
		return "", fmt.Errorf("store oauth state: %w", err)
	}
	return state, nil
}

func (h *AuthHandler) validateOAuthState(ctx context.Context, state string) bool {
	if state == "" {
		return false
	}
	key := "oauth_state:" + state
	val, err := h.redisClient.GetDel(ctx, key).Result()
	return err == nil && val == "1"
}

func generateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// ── OAuth user info fetchers ──────────────────────────────────────────────────

type googleUserInfo struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}

func fetchGoogleUserInfo(ctx context.Context, accessToken string) (*googleUserInfo, error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet,
		"https://www.googleapis.com/oauth2/v2/userinfo", nil)
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := oauthHTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	var info googleUserInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, err
	}
	return &info, nil
}

// audit logs an event fire-and-forget — never fails the request.
func (h *AuthHandler) audit(ctx context.Context, userID, action, entityType, entityID string, metadata map[string]string) {
	if h.auditStore == nil {
		return
	}
	if err := h.auditStore.Log(ctx, postgres.AuditEntry{
		UserID:     userID,
		Action:     action,
		EntityType: entityType,
		EntityID:   entityID,
		Metadata:   metadata,
	}); err != nil {
		slog.Error("audit log failed", "action", action, "error", err)
	}
}

func fetchGithubUserInfo(ctx context.Context, accessToken string) (githubID, primaryEmail string, err error) {
	do := func(url string) ([]byte, error) {
		req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		req.Header.Set("Authorization", "Bearer "+accessToken)
		req.Header.Set("Accept", "application/vnd.github+json")
		resp, err := oauthHTTPClient.Do(req)
		if err != nil {
			return nil, err
		}
		defer func() { _ = resp.Body.Close() }()
		return io.ReadAll(resp.Body)
	}

	// Fetch user ID
	userBody, err := do("https://api.github.com/user")
	if err != nil {
		return "", "", err
	}
	var user struct {
		ID    int64  `json:"id"`
		Email string `json:"email"`
	}
	if err := json.Unmarshal(userBody, &user); err != nil {
		return "", "", err
	}
	githubID = fmt.Sprintf("%d", user.ID)

	// Always fetch from the emails endpoint — the public profile email field is not
	// guaranteed to be verified. Only the emails API marks primary+verified status.
	// Fetch verified primary email from emails endpoint
	emailBody, err := do("https://api.github.com/user/emails")
	if err != nil {
		return githubID, "", err
	}
	var emails []struct {
		Email    string `json:"email"`
		Primary  bool   `json:"primary"`
		Verified bool   `json:"verified"`
	}
	if err := json.Unmarshal(emailBody, &emails); err != nil {
		return githubID, "", err
	}
	for _, e := range emails {
		if e.Primary && e.Verified {
			return githubID, e.Email, nil
		}
	}
	return githubID, "", fmt.Errorf("no verified primary email found for github user")
}
