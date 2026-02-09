package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tamjid/apply/internal/db"
	"github.com/tamjid/apply/internal/models"
)

func TestNewServerHandler(t *testing.T) {
	srv := New()
	if srv == nil {
		t.Fatal("expected server")
	}
	h := srv.Handler()
	if h == nil {
		t.Fatal("expected handler")
	}
	if _, ok := h.(*http.ServeMux); !ok {
		t.Fatalf("expected *http.ServeMux, got %T", h)
	}
}

func TestHealthz(t *testing.T) {
	srv := New()
	req := httptest.NewRequest(http.MethodGet, "/healthz", http.NoBody)
	rec := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if got := strings.TrimSpace(rec.Body.String()); got != `{"ok":true}` {
		t.Fatalf("unexpected response: %q", got)
	}
}

func TestCreateUser(t *testing.T) {
	userSvc := &fakeUserService{
		createFn: func(_ context.Context, user *models.User) error {
			user.ID = "u_123"
			user.CreatedAt = time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
			user.UpdatedAt = user.CreatedAt
			return nil
		},
	}
	srv := New(WithServices(Services{Users: userSvc}))
	body := bytes.NewBufferString(`{"email":"sam@example.com","plan_tier":"free"}`)
	req := httptest.NewRequest(http.MethodPost, "/v1/users", body)
	rec := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d: %s", rec.Code, rec.Body.String())
	}
	var got models.User
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.ID != "u_123" {
		t.Fatalf("expected generated user id, got %q", got.ID)
	}
	if got.Email != "sam@example.com" {
		t.Fatalf("expected email to round trip, got %q", got.Email)
	}
}

func TestGetUserNotFound(t *testing.T) {
	userSvc := &fakeUserService{
		getFn: func(_ context.Context, _ string) (*models.User, error) {
			return nil, db.ErrNotFound
		},
	}
	srv := New(WithServices(Services{Users: userSvc}))
	req := httptest.NewRequest(http.MethodGet, "/v1/users/missing", http.NoBody)
	rec := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "not found") {
		t.Fatalf("expected not found error, got %q", rec.Body.String())
	}
}

func TestListUsersInvalidLimit(t *testing.T) {
	srv := New()
	req := httptest.NewRequest(http.MethodGet, "/v1/users?limit=abc", http.NoBody)
	rec := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
}

func TestDefaultServicesReturnServiceUnavailable(t *testing.T) {
	srv := New()
	req := httptest.NewRequest(http.MethodGet, "/v1/users", http.NoBody)
	rec := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected status 503, got %d", rec.Code)
	}
}

func TestCreateApplicationEventUsesPathID(t *testing.T) {
	appSvc := &fakeApplicationService{
		addEventFn: func(_ context.Context, event *models.ApplicationEvent) error {
			event.ID = "evt_1"
			return nil
		},
	}
	srv := New(WithServices(Services{Applications: appSvc}))
	req := httptest.NewRequest(http.MethodPost, "/v1/applications/app_123/events",
		bytes.NewBufferString(`{"event_type":"submitted","metadata":{"step":"done"}}`))
	rec := httptest.NewRecorder()

	srv.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d: %s", rec.Code, rec.Body.String())
	}
	var got models.ApplicationEvent
	if err := json.NewDecoder(rec.Body).Decode(&got); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if got.ApplicationID != "app_123" {
		t.Fatalf("expected application id from path, got %q", got.ApplicationID)
	}
}

type fakeUserService struct {
	createFn func(context.Context, *models.User) error
	updateFn func(context.Context, *models.User) error
	getFn    func(context.Context, string) (*models.User, error)
	listFn   func(context.Context, int) ([]models.User, error)
	deleteFn func(context.Context, string) error
}

func (f *fakeUserService) Create(ctx context.Context, user *models.User) error {
	if f.createFn != nil {
		return f.createFn(ctx, user)
	}
	return nil
}

func (f *fakeUserService) Update(ctx context.Context, user *models.User) error {
	if f.updateFn != nil {
		return f.updateFn(ctx, user)
	}
	return nil
}

func (f *fakeUserService) Get(ctx context.Context, id string) (*models.User, error) {
	if f.getFn != nil {
		return f.getFn(ctx, id)
	}
	return &models.User{}, nil
}

func (f *fakeUserService) List(ctx context.Context, limit int) ([]models.User, error) {
	if f.listFn != nil {
		return f.listFn(ctx, limit)
	}
	return []models.User{}, nil
}

func (f *fakeUserService) Delete(ctx context.Context, id string) error {
	if f.deleteFn != nil {
		return f.deleteFn(ctx, id)
	}
	return nil
}

type fakeApplicationService struct {
	createFn      func(context.Context, *models.Application) error
	updateFn      func(context.Context, *models.Application) error
	getFn         func(context.Context, string) (*models.Application, error)
	listByUserFn  func(context.Context, string, int) ([]models.Application, error)
	addEventFn    func(context.Context, *models.ApplicationEvent) error
	listEventsFn  func(context.Context, string, int) ([]models.ApplicationEvent, error)
	deleteFn      func(context.Context, string) error
	deleteEventFn func(context.Context, string) error
}

func (f *fakeApplicationService) Create(ctx context.Context, application *models.Application) error {
	if f.createFn != nil {
		return f.createFn(ctx, application)
	}
	return nil
}

func (f *fakeApplicationService) Update(ctx context.Context, application *models.Application) error {
	if f.updateFn != nil {
		return f.updateFn(ctx, application)
	}
	return nil
}

func (f *fakeApplicationService) Get(ctx context.Context, id string) (*models.Application, error) {
	if f.getFn != nil {
		return f.getFn(ctx, id)
	}
	return &models.Application{}, nil
}

func (f *fakeApplicationService) ListByUser(ctx context.Context, userID string, limit int) ([]models.Application, error) {
	if f.listByUserFn != nil {
		return f.listByUserFn(ctx, userID, limit)
	}
	return []models.Application{}, nil
}

func (f *fakeApplicationService) AddEvent(ctx context.Context, event *models.ApplicationEvent) error {
	if f.addEventFn != nil {
		return f.addEventFn(ctx, event)
	}
	return nil
}

func (f *fakeApplicationService) ListEvents(ctx context.Context, applicationID string, limit int) ([]models.ApplicationEvent, error) {
	if f.listEventsFn != nil {
		return f.listEventsFn(ctx, applicationID, limit)
	}
	return []models.ApplicationEvent{}, nil
}

func (f *fakeApplicationService) Delete(ctx context.Context, id string) error {
	if f.deleteFn != nil {
		return f.deleteFn(ctx, id)
	}
	return nil
}

func (f *fakeApplicationService) DeleteEvent(ctx context.Context, id string) error {
	if f.deleteEventFn != nil {
		return f.deleteEventFn(ctx, id)
	}
	return nil
}
