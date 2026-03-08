// Package auth provides JWT minting/parsing and session cookie helpers.
package auth

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	CookieName = "apply_session"
	TokenTTL   = 24 * time.Hour
)

// Claims represents the JWT payload.
type Claims struct {
	jwt.RegisteredClaims
	Email     string `json:"email"`
	Onboarded bool   `json:"onboarded"`
}

// MintToken creates an HS256-signed JWT with the given claims.
func MintToken(secret, userID, email string, onboarded bool) (string, error) {
	now := time.Now()
	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(TokenTTL)),
		},
		Email:     email,
		Onboarded: onboarded,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", fmt.Errorf("auth: sign token: %w", err)
	}
	return signed, nil
}

// ParseToken validates and parses an HS256-signed JWT.
// Checks: signature, expiry, non-empty sub and email.
func ParseToken(tokenString, secret string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("auth: unexpected signing method: %v", t.Header["alg"])
		}
		return []byte(secret), nil
	})
	if err != nil {
		return nil, fmt.Errorf("auth: parse token: %w", err)
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, errors.New("auth: invalid token claims")
	}
	if claims.Subject == "" {
		return nil, errors.New("auth: missing subject claim")
	}
	if claims.Email == "" {
		return nil, errors.New("auth: missing email claim")
	}
	return claims, nil
}

// SetSessionCookie writes the JWT as an HttpOnly cookie on the response.
func SetSessionCookie(w http.ResponseWriter, token string, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   int(TokenTTL.Seconds()),
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}

// ClearSessionCookie removes the session cookie by setting Max-Age=0.
func ClearSessionCookie(w http.ResponseWriter, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     CookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   0,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}

// CookieDomain returns the appropriate domain for cookies.
// Returns "localhost" in development, or the registrable domain from frontendURL in production.
func CookieDomain(frontendURL string, isDev bool) string {
	if isDev {
		return "localhost"
	}
	u, err := url.Parse(frontendURL)
	if err != nil || u.Hostname() == "" {
		return ""
	}
	return u.Hostname()
}
