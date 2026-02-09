package applications

import (
	"context"
	"errors"

	"github.com/tamjid/apply/internal/db"
	"github.com/tamjid/apply/internal/models"
)

type Service struct {
	store *db.Store
}

func New() *Service {
	return &Service{}
}

func NewWithStore(store *db.Store) *Service {
	return &Service{store: store}
}

func (s *Service) Create(ctx context.Context, application *models.Application) error {
	store, err := s.requireStore()
	if err != nil {
		return err
	}
	return store.CreateApplication(ctx, application)
}

func (s *Service) Update(ctx context.Context, application *models.Application) error {
	store, err := s.requireStore()
	if err != nil {
		return err
	}
	return store.UpdateApplication(ctx, application)
}

func (s *Service) Get(ctx context.Context, id string) (*models.Application, error) {
	store, err := s.requireStore()
	if err != nil {
		return nil, err
	}
	return store.GetApplication(ctx, id)
}

func (s *Service) ListByUser(ctx context.Context, userID string, limit int) ([]models.Application, error) {
	store, err := s.requireStore()
	if err != nil {
		return nil, err
	}
	return store.ListApplicationsByUser(ctx, userID, limit)
}

func (s *Service) AddEvent(ctx context.Context, event *models.ApplicationEvent) error {
	store, err := s.requireStore()
	if err != nil {
		return err
	}
	return store.CreateApplicationEvent(ctx, event)
}

func (s *Service) ListEvents(ctx context.Context, applicationID string, limit int) ([]models.ApplicationEvent, error) {
	store, err := s.requireStore()
	if err != nil {
		return nil, err
	}
	return store.ListApplicationEvents(ctx, applicationID, limit)
}

func (s *Service) Delete(ctx context.Context, id string) error {
	store, err := s.requireStore()
	if err != nil {
		return err
	}
	return store.DeleteApplication(ctx, id)
}

func (s *Service) DeleteEvent(ctx context.Context, id string) error {
	store, err := s.requireStore()
	if err != nil {
		return err
	}
	return store.DeleteApplicationEvent(ctx, id)
}

func (s *Service) requireStore() (*db.Store, error) {
	if s == nil || s.store == nil {
		return nil, errors.New("applications: store is not configured")
	}
	return s.store, nil
}
