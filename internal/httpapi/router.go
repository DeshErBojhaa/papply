package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/tamjid/apply/internal/applications"
	"github.com/tamjid/apply/internal/db"
	"github.com/tamjid/apply/internal/jobs"
	"github.com/tamjid/apply/internal/models"
	"github.com/tamjid/apply/internal/resumes"
	"github.com/tamjid/apply/internal/users"
)

const (
	defaultListLimit = 100
	maxBodyBytes     = 1 << 20
)

type UserService interface {
	Create(ctx context.Context, user *models.User) error
	Update(ctx context.Context, user *models.User) error
	Get(ctx context.Context, id string) (*models.User, error)
	List(ctx context.Context, limit int) ([]models.User, error)
	Delete(ctx context.Context, id string) error
}

type JobService interface {
	Upsert(ctx context.Context, job *models.Job) error
	Get(ctx context.Context, id string) (*models.Job, error)
	List(ctx context.Context, limit int) ([]models.Job, error)
	Delete(ctx context.Context, id string) error
}

type ResumeService interface {
	Create(ctx context.Context, resume *models.Resume) error
	Update(ctx context.Context, resume *models.Resume) error
	Get(ctx context.Context, id string) (*models.Resume, error)
	ListByUser(ctx context.Context, userID string) ([]models.Resume, error)
	Delete(ctx context.Context, id string) error
}

type ApplicationService interface {
	Create(ctx context.Context, application *models.Application) error
	Update(ctx context.Context, application *models.Application) error
	Get(ctx context.Context, id string) (*models.Application, error)
	ListByUser(ctx context.Context, userID string, limit int) ([]models.Application, error)
	AddEvent(ctx context.Context, event *models.ApplicationEvent) error
	ListEvents(ctx context.Context, applicationID string, limit int) ([]models.ApplicationEvent, error)
	Delete(ctx context.Context, id string) error
	DeleteEvent(ctx context.Context, id string) error
}

type Services struct {
	Users        UserService
	Jobs         JobService
	Resumes      ResumeService
	Applications ApplicationService
}

type Server struct {
	mux          *http.ServeMux
	users        UserService
	jobs         JobService
	resumes      ResumeService
	applications ApplicationService
}

type Option func(*Server)

func WithStore(store *db.Store) Option {
	return func(s *Server) {
		if s == nil || store == nil {
			return
		}
		s.users = users.NewWithStore(store)
		s.jobs = jobs.NewWithStore(store)
		s.resumes = resumes.NewWithStore(store)
		s.applications = applications.NewWithStore(store)
	}
}

func WithServices(services Services) Option {
	return func(s *Server) {
		if s == nil {
			return
		}
		if services.Users != nil {
			s.users = services.Users
		}
		if services.Jobs != nil {
			s.jobs = services.Jobs
		}
		if services.Resumes != nil {
			s.resumes = services.Resumes
		}
		if services.Applications != nil {
			s.applications = services.Applications
		}
	}
}

func New(opts ...Option) *Server {
	srv := &Server{
		mux:          http.NewServeMux(),
		users:        users.New(),
		jobs:         jobs.New(),
		resumes:      resumes.New(),
		applications: applications.New(),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(srv)
		}
	}
	srv.registerRoutes()
	return srv
}

func (s *Server) registerRoutes() {
	s.mux.HandleFunc("GET /healthz", s.handleHealth)

	s.mux.HandleFunc("GET /v1/users", s.handleListUsers)
	s.mux.HandleFunc("POST /v1/users", s.handleCreateUser)
	s.mux.HandleFunc("GET /v1/users/{id}", s.handleGetUser)
	s.mux.HandleFunc("PUT /v1/users/{id}", s.handleUpdateUser)
	s.mux.HandleFunc("DELETE /v1/users/{id}", s.handleDeleteUser)
	s.mux.HandleFunc("GET /v1/users/{id}/resumes", s.handleListResumesByUserPath)
	s.mux.HandleFunc("GET /v1/users/{id}/applications", s.handleListApplicationsByUserPath)
	s.mux.HandleFunc("POST /v1/users/{id}/applications", s.handleCreateApplicationForUser)

	s.mux.HandleFunc("GET /v1/jobs", s.handleListJobs)
	s.mux.HandleFunc("POST /v1/jobs", s.handleCreateJob)
	s.mux.HandleFunc("GET /v1/jobs/{id}", s.handleGetJob)
	s.mux.HandleFunc("PUT /v1/jobs/{id}", s.handleUpdateJob)
	s.mux.HandleFunc("DELETE /v1/jobs/{id}", s.handleDeleteJob)

	s.mux.HandleFunc("GET /v1/resumes", s.handleListResumesByUserQuery)
	s.mux.HandleFunc("POST /v1/resumes", s.handleCreateResume)
	s.mux.HandleFunc("GET /v1/resumes/{id}", s.handleGetResume)
	s.mux.HandleFunc("PUT /v1/resumes/{id}", s.handleUpdateResume)
	s.mux.HandleFunc("DELETE /v1/resumes/{id}", s.handleDeleteResume)

	s.mux.HandleFunc("GET /v1/applications", s.handleListApplicationsByUserQuery)
	s.mux.HandleFunc("POST /v1/applications", s.handleCreateApplication)
	s.mux.HandleFunc("GET /v1/applications/{id}", s.handleGetApplication)
	s.mux.HandleFunc("PUT /v1/applications/{id}", s.handleUpdateApplication)
	s.mux.HandleFunc("DELETE /v1/applications/{id}", s.handleDeleteApplication)
	s.mux.HandleFunc("GET /v1/applications/{id}/events", s.handleListApplicationEvents)
	s.mux.HandleFunc("POST /v1/applications/{id}/events", s.handleCreateApplicationEvent)
	s.mux.HandleFunc("DELETE /v1/application-events/{id}", s.handleDeleteApplicationEvent)
}

func (s *Server) Handler() http.Handler {
	return s.mux
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleListUsers(w http.ResponseWriter, r *http.Request) {
	limit, err := parseLimit(r.URL.Query().Get("limit"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	items, err := s.users.List(r.Context(), limit)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	var payload models.User
	if err := decodeJSONBody(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.users.Create(r.Context(), &payload); err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, payload)
}

func (s *Server) handleGetUser(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, "user id is required")
		return
	}
	item, err := s.users.Get(r.Context(), id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) handleUpdateUser(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, "user id is required")
		return
	}
	var payload models.User
	if err := decodeJSONBody(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	payload.ID = id
	if err := s.users.Update(r.Context(), &payload); err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, payload)
}

func (s *Server) handleDeleteUser(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, "user id is required")
		return
	}
	if err := s.users.Delete(r.Context(), id); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleListJobs(w http.ResponseWriter, r *http.Request) {
	limit, err := parseLimit(r.URL.Query().Get("limit"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	items, err := s.jobs.List(r.Context(), limit)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleCreateJob(w http.ResponseWriter, r *http.Request) {
	var payload models.Job
	if err := decodeJSONBody(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.jobs.Upsert(r.Context(), &payload); err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, payload)
}

func (s *Server) handleGetJob(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, "job id is required")
		return
	}
	item, err := s.jobs.Get(r.Context(), id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) handleUpdateJob(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, "job id is required")
		return
	}
	var payload models.Job
	if err := decodeJSONBody(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	payload.ID = id
	if err := s.jobs.Upsert(r.Context(), &payload); err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, payload)
}

func (s *Server) handleDeleteJob(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, "job id is required")
		return
	}
	if err := s.jobs.Delete(r.Context(), id); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleListResumesByUserPath(w http.ResponseWriter, r *http.Request) {
	userID := strings.TrimSpace(r.PathValue("id"))
	if userID == "" {
		writeError(w, http.StatusBadRequest, "user id is required")
		return
	}
	items, err := s.resumes.ListByUser(r.Context(), userID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleListResumesByUserQuery(w http.ResponseWriter, r *http.Request) {
	userID := strings.TrimSpace(r.URL.Query().Get("user_id"))
	if userID == "" {
		writeError(w, http.StatusBadRequest, "user_id is required")
		return
	}
	items, err := s.resumes.ListByUser(r.Context(), userID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleCreateResume(w http.ResponseWriter, r *http.Request) {
	var payload models.Resume
	if err := decodeJSONBody(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.resumes.Create(r.Context(), &payload); err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, payload)
}

func (s *Server) handleGetResume(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, "resume id is required")
		return
	}
	item, err := s.resumes.Get(r.Context(), id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) handleUpdateResume(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, "resume id is required")
		return
	}
	var payload models.Resume
	if err := decodeJSONBody(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	payload.ID = id
	if err := s.resumes.Update(r.Context(), &payload); err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, payload)
}

func (s *Server) handleDeleteResume(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, "resume id is required")
		return
	}
	if err := s.resumes.Delete(r.Context(), id); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleListApplicationsByUserPath(w http.ResponseWriter, r *http.Request) {
	userID := strings.TrimSpace(r.PathValue("id"))
	if userID == "" {
		writeError(w, http.StatusBadRequest, "user id is required")
		return
	}
	s.handleListApplicationsByUser(w, r, userID)
}

func (s *Server) handleListApplicationsByUserQuery(w http.ResponseWriter, r *http.Request) {
	userID := strings.TrimSpace(r.URL.Query().Get("user_id"))
	if userID == "" {
		writeError(w, http.StatusBadRequest, "user_id is required")
		return
	}
	s.handleListApplicationsByUser(w, r, userID)
}

func (s *Server) handleListApplicationsByUser(w http.ResponseWriter, r *http.Request, userID string) {
	limit, err := parseLimit(r.URL.Query().Get("limit"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	items, err := s.applications.ListByUser(r.Context(), userID, limit)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleCreateApplicationForUser(w http.ResponseWriter, r *http.Request) {
	userID := strings.TrimSpace(r.PathValue("id"))
	if userID == "" {
		writeError(w, http.StatusBadRequest, "user id is required")
		return
	}
	var payload models.Application
	if err := decodeJSONBody(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	payload.UserID = userID
	if err := s.applications.Create(r.Context(), &payload); err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, payload)
}

func (s *Server) handleCreateApplication(w http.ResponseWriter, r *http.Request) {
	var payload models.Application
	if err := decodeJSONBody(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.applications.Create(r.Context(), &payload); err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, payload)
}

func (s *Server) handleGetApplication(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, "application id is required")
		return
	}
	item, err := s.applications.Get(r.Context(), id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, item)
}

func (s *Server) handleUpdateApplication(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, "application id is required")
		return
	}
	var payload models.Application
	if err := decodeJSONBody(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	payload.ID = id
	if err := s.applications.Update(r.Context(), &payload); err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, payload)
}

func (s *Server) handleDeleteApplication(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, "application id is required")
		return
	}
	if err := s.applications.Delete(r.Context(), id); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleListApplicationEvents(w http.ResponseWriter, r *http.Request) {
	applicationID := strings.TrimSpace(r.PathValue("id"))
	if applicationID == "" {
		writeError(w, http.StatusBadRequest, "application id is required")
		return
	}
	limit, err := parseLimit(r.URL.Query().Get("limit"))
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	items, err := s.applications.ListEvents(r.Context(), applicationID, limit)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, items)
}

func (s *Server) handleCreateApplicationEvent(w http.ResponseWriter, r *http.Request) {
	applicationID := strings.TrimSpace(r.PathValue("id"))
	if applicationID == "" {
		writeError(w, http.StatusBadRequest, "application id is required")
		return
	}
	var payload models.ApplicationEvent
	if err := decodeJSONBody(r, &payload); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	payload.ApplicationID = applicationID
	if err := s.applications.AddEvent(r.Context(), &payload); err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, payload)
}

func (s *Server) handleDeleteApplicationEvent(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, "application event id is required")
		return
	}
	if err := s.applications.DeleteEvent(r.Context(), id); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func parseLimit(raw string) (int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return defaultListLimit, nil
	}
	limit, err := strconv.Atoi(raw)
	if err != nil || limit <= 0 {
		return 0, errors.New("limit must be a positive integer")
	}
	return limit, nil
}

func decodeJSONBody(r *http.Request, dst any) error {
	if r == nil || r.Body == nil {
		return errors.New("request body is required")
	}
	defer r.Body.Close()

	decoder := json.NewDecoder(io.LimitReader(r.Body, maxBodyBytes))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			return errors.New("request body is required")
		}
		return fmt.Errorf("invalid json: %w", err)
	}

	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return errors.New("request body must contain a single json object")
	}
	return nil
}

func writeServiceError(w http.ResponseWriter, err error) {
	if err == nil {
		return
	}

	if errors.Is(err, db.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not found")
		return
	}

	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "not configured"), strings.Contains(msg, "not initialized"):
		writeError(w, http.StatusServiceUnavailable, "service unavailable")
	case strings.Contains(msg, "required"), strings.Contains(msg, "invalid"), strings.Contains(msg, "nil"):
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if value == nil {
		return
	}
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(value)
}
