package jobs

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

func (s *Service) Upsert(ctx context.Context, job *models.Job) error {
	store, err := s.requireStore()
	if err != nil {
		return err
	}
	return store.UpsertJob(ctx, job)
}

func (s *Service) Get(ctx context.Context, id string) (*models.Job, error) {
	store, err := s.requireStore()
	if err != nil {
		return nil, err
	}
	return store.GetJob(ctx, id)
}

func (s *Service) List(ctx context.Context, limit int) ([]models.Job, error) {
	store, err := s.requireStore()
	if err != nil {
		return nil, err
	}
	return store.ListJobs(ctx, limit)
}

func (s *Service) Delete(ctx context.Context, id string) error {
	store, err := s.requireStore()
	if err != nil {
		return err
	}
	return store.DeleteJob(ctx, id)
}

func (s *Service) requireStore() (*db.Store, error) {
	if s == nil || s.store == nil {
		return nil, errors.New("jobs: store is not configured")
	}
	return s.store, nil
}
