package middleware

import (
	"context"
	"net/http"
)

// OnboardingChecker is the interface the gate needs to check onboarding status.
type OnboardingChecker interface {
	IsOnboarded(ctx context.Context, userID string) (bool, error)
}

// onboardingAllowlist defines routes that non-onboarded users may access.
// Exact match only — prefix matching would implicitly allow subpaths.
var onboardingAllowlist = map[string]map[string]bool{
	http.MethodGet: {
		"/v1/users/me":                        true,
		"/v1/users/me/onboarding/suggestions": true,
		"/v1/resumes":                         true,
	},
	http.MethodPut: {
		"/v1/users/me": true,
	},
	http.MethodPost: {
		"/v1/users/me/onboarding": true,
		"/v1/resumes":             true,
	},
}

// OnboardingGate blocks non-onboarded users from accessing routes outside the allowlist.
// Must be chained after AuthMiddleware (requires user_id and onboarded in context).
func OnboardingGate(checker OnboardingChecker) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if isOnboardingRoute(r.Method, r.URL.Path) {
				next.ServeHTTP(w, r)
				return
			}

			userID, ok := UserIDFromContext(r.Context())
			if !ok {
				writeJSONError(w, http.StatusUnauthorized, "unauthorized", "Missing authentication token")
				return
			}

			// Fast path: JWT claims already attest onboarded=true — skip the DB call.
			// The JWT is re-minted with onboarded:true after CompleteOnboarding, so this
			// value is reliable for the common case (already onboarded users).
			if OnboardedFromContext(r.Context()) {
				next.ServeHTTP(w, r)
				return
			}

			// Slow path: JWT says not onboarded — verify against DB in case JWT is stale.
			onboarded, err := checker.IsOnboarded(r.Context(), userID)
			if err != nil {
				writeJSONError(w, http.StatusInternalServerError, "internal", "Failed to check user status")
				return
			}

			if !onboarded {
				writeJSONError(w, http.StatusForbidden, "forbidden", "Complete onboarding first")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func isOnboardingRoute(method, path string) bool {
	methods, ok := onboardingAllowlist[method]
	if !ok {
		return false
	}
	return methods[path]
}
