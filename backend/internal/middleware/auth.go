package middleware

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/DeshErBojhaa/apply/backend/internal/auth"
)

// contextKey is an unexported type to prevent context key collisions.
type contextKey string

const (
	userIDKey    contextKey = "user_id"
	onboardedKey contextKey = "onboarded"
)

// UserIDFromContext extracts the authenticated user ID from the request context.
func UserIDFromContext(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(userIDKey).(string)
	return id, ok
}

// OnboardedFromContext extracts the onboarded flag stored by AuthMiddleware from JWT claims.
func OnboardedFromContext(ctx context.Context) bool {
	v, _ := ctx.Value(onboardedKey).(bool)
	return v
}

// AuthMiddleware validates the JWT session cookie and injects user_id and onboarded into context.
func AuthMiddleware(jwtSecret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie(auth.CookieName)
			if err != nil {
				writeJSONError(w, http.StatusUnauthorized, "unauthorized", "Missing authentication token")
				return
			}

			claims, err := auth.ParseToken(cookie.Value, jwtSecret)
			if err != nil {
				writeJSONError(w, http.StatusUnauthorized, "unauthorized", "Invalid or expired token")
				return
			}

			ctx := context.WithValue(r.Context(), userIDKey, claims.Subject)
			ctx = context.WithValue(ctx, onboardedKey, claims.Onboarded)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func writeJSONError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]string{"code": code, "message": message},
	})
}
