package handler

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/DeshErBojhaa/apply/backend/internal/auth"
	"github.com/DeshErBojhaa/apply/backend/internal/domain"
	"github.com/DeshErBojhaa/apply/backend/internal/middleware"
	"github.com/DeshErBojhaa/apply/backend/internal/service"
	"github.com/DeshErBojhaa/apply/backend/internal/store/postgres"
)

// UserHandler handles user profile and onboarding endpoints.
type UserHandler struct {
	service      *service.UserService
	auditStore   postgres.AuditStore
	jwtSecret    string
	secureCookie bool
}

// NewUserHandler creates a UserHandler.
func NewUserHandler(svc *service.UserService, auditStore postgres.AuditStore, jwtSecret string, secureCookie bool) *UserHandler {
	return &UserHandler{service: svc, auditStore: auditStore, jwtSecret: jwtSecret, secureCookie: secureCookie}
}

// userResponse is the JSON shape returned for user profile endpoints.
type userResponse struct {
	ID             string    `json:"id"`
	Email          string    `json:"email"`
	Name           string    `json:"name"`
	PlanTier       string    `json:"plan_tier"`
	Region         string    `json:"region"`
	PreferredRoles []string  `json:"preferred_roles"`
	Skills         []string  `json:"skills"`
	Seniority      string    `json:"seniority"`
	RemotePref     string    `json:"remote_pref"`
	EmploymentPref string    `json:"employment_pref"`
	Onboarded      bool      `json:"onboarded"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func toUserResponse(u *domain.User) userResponse {
	roles := u.PreferredRoles
	if roles == nil {
		roles = []string{}
	}
	skills := u.Skills
	if skills == nil {
		skills = []string{}
	}
	return userResponse{
		ID:             u.ID,
		Email:          u.Email,
		Name:           u.Name,
		PlanTier:       u.PlanTier,
		Region:         u.Region,
		PreferredRoles: roles,
		Skills:         skills,
		Seniority:      u.Seniority,
		RemotePref:     u.RemotePref,
		EmploymentPref: u.EmploymentPref,
		Onboarded:      u.Onboarded,
		CreatedAt:      u.CreatedAt,
		UpdatedAt:      u.UpdatedAt,
	}
}

// GetProfile handles GET /v1/users/me.
func (h *UserHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	user, err := h.service.GetProfile(r.Context(), userID)
	if err != nil {
		respondError(w, err)
		return
	}
	respondJSON(w, http.StatusOK, toUserResponse(user))
}

type updateProfileRequest struct {
	Name           string   `json:"name"`
	Region         string   `json:"region"`
	PreferredRoles []string `json:"preferred_roles"`
	Skills         []string `json:"skills"`
	Seniority      string   `json:"seniority"`
	RemotePref     string   `json:"remote_pref"`
	EmploymentPref string   `json:"employment_pref"`
}

// UpdateProfile handles PUT /v1/users/me.
func (h *UserHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())

	var req updateProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, errBadJSON)
		return
	}

	user, err := h.service.UpdateProfile(r.Context(), userID, service.UpdateProfileRequest{
		Name:           req.Name,
		Region:         req.Region,
		PreferredRoles: req.PreferredRoles,
		Skills:         req.Skills,
		Seniority:      req.Seniority,
		RemotePref:     req.RemotePref,
		EmploymentPref: req.EmploymentPref,
	})
	if err != nil {
		respondError(w, err)
		return
	}
	h.auditFireForget(r, userID, "user.profile_update", "user", userID, nil)
	respondJSON(w, http.StatusOK, toUserResponse(user))
}

// CompleteOnboarding handles POST /v1/users/me/onboarding.
func (h *UserHandler) CompleteOnboarding(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromContext(r.Context())
	if err := h.service.CompleteOnboarding(r.Context(), userID); err != nil {
		respondError(w, err)
		return
	}
	h.auditFireForget(r, userID, "user.onboarding_complete", "user", userID, nil)

	// Reissue the JWT cookie with onboarded:true so the Next.js middleware reflects the
	// new state immediately — without this, the frontend cookie still has onboarded:false
	// and would keep redirecting the user back to /onboarding.
	if h.jwtSecret != "" {
		if user, err := h.service.GetProfile(r.Context(), userID); err == nil {
			if token, err := auth.MintToken(h.jwtSecret, userID, user.Email, true); err == nil {
				auth.SetSessionCookie(w, token, h.secureCookie)
			}
		}
	}

	respondJSON(w, http.StatusOK, map[string]string{"message": "onboarding complete"})
}

func (h *UserHandler) auditFireForget(r *http.Request, userID, action, entityType, entityID string, metadata map[string]string) {
	if h.auditStore == nil {
		return
	}
	if err := h.auditStore.Log(r.Context(), postgres.AuditEntry{
		UserID:     userID,
		Action:     action,
		EntityType: entityType,
		EntityID:   entityID,
		Metadata:   metadata,
	}); err != nil {
		slog.Error("audit log failed", "action", action, "error", err)
	}
}
