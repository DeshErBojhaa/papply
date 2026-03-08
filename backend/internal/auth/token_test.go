package auth

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const testSecret = "test-jwt-secret"

func TestMintParseToken_Roundtrip(t *testing.T) {
	token, err := MintToken(testSecret, "user-123", "user@example.com", true)
	if err != nil {
		t.Fatalf("MintToken: %v", err)
	}

	claims, err := ParseToken(token, testSecret)
	if err != nil {
		t.Fatalf("ParseToken: %v", err)
	}

	if claims.Subject != "user-123" {
		t.Errorf("Subject = %q, want user-123", claims.Subject)
	}
	if claims.Email != "user@example.com" {
		t.Errorf("Email = %q, want user@example.com", claims.Email)
	}
	if !claims.Onboarded {
		t.Error("Onboarded = false, want true")
	}
}

func TestParseToken_Expired(t *testing.T) {
	// Mint a token with past expiry
	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "user-123",
			IssuedAt:  jwt.NewNumericDate(time.Now().Add(-2 * time.Hour)),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(-1 * time.Hour)),
		},
		Email:     "user@example.com",
		Onboarded: false,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, _ := token.SignedString([]byte(testSecret))

	_, err := ParseToken(signed, testSecret)
	if err == nil {
		t.Error("expected error for expired token, got nil")
	}
}

func TestParseToken_TamperedPayload(t *testing.T) {
	tok, _ := MintToken(testSecret, "user-123", "user@example.com", false)
	// Corrupt the payload section
	parts := splitToken(tok)
	if len(parts) != 3 {
		t.Fatal("unexpected token format")
	}
	tampered := parts[0] + ".AAAAAAAAAA." + parts[2]

	_, err := ParseToken(tampered, testSecret)
	if err == nil {
		t.Error("expected error for tampered token, got nil")
	}
}

func TestParseToken_WrongSecret(t *testing.T) {
	tok, _ := MintToken(testSecret, "user-123", "user@example.com", false)

	_, err := ParseToken(tok, "wrong-secret")
	if err == nil {
		t.Error("expected error for wrong secret, got nil")
	}
}

func TestParseToken_EmptySubject(t *testing.T) {
	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "",
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(TokenTTL)),
		},
		Email:     "user@example.com",
		Onboarded: false,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, _ := token.SignedString([]byte(testSecret))

	_, err := ParseToken(signed, testSecret)
	if err == nil {
		t.Error("expected error for empty subject, got nil")
	}
}

func TestParseToken_EmptyEmail(t *testing.T) {
	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   "user-123",
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(TokenTTL)),
		},
		Email:     "",
		Onboarded: false,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, _ := token.SignedString([]byte(testSecret))

	_, err := ParseToken(signed, testSecret)
	if err == nil {
		t.Error("expected error for empty email, got nil")
	}
}

func TestSetSessionCookie_Attributes(t *testing.T) {
	rec := httptest.NewRecorder()
	SetSessionCookie(rec, "test-token", false)

	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("expected 1 cookie, got %d", len(cookies))
	}
	c := cookies[0]

	if c.Name != CookieName {
		t.Errorf("Name = %q, want %q", c.Name, CookieName)
	}
	if c.Value != "test-token" {
		t.Errorf("Value = %q, want test-token", c.Value)
	}
	if !c.HttpOnly {
		t.Error("HttpOnly = false, want true")
	}
	if c.SameSite != http.SameSiteLaxMode {
		t.Errorf("SameSite = %v, want Lax", c.SameSite)
	}
	if c.MaxAge != int(TokenTTL.Seconds()) {
		t.Errorf("MaxAge = %d, want %d", c.MaxAge, int(TokenTTL.Seconds()))
	}
	if c.Path != "/" {
		t.Errorf("Path = %q, want /", c.Path)
	}
}

func TestClearSessionCookie_MaxAgeZero(t *testing.T) {
	rec := httptest.NewRecorder()
	ClearSessionCookie(rec, false)

	cookies := rec.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("expected 1 cookie, got %d", len(cookies))
	}
	if cookies[0].MaxAge != 0 {
		t.Errorf("MaxAge = %d, want 0", cookies[0].MaxAge)
	}
}

// splitToken splits a JWT string into its three parts.
func splitToken(tok string) []string {
	var parts []string
	start := 0
	for i, c := range tok {
		if c == '.' {
			parts = append(parts, tok[start:i])
			start = i + 1
		}
	}
	parts = append(parts, tok[start:])
	return parts
}
