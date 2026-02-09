package resumes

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

func (s *Service) Create(ctx context.Context, resume *models.Resume) error {
	store, err := s.requireStore()
	if err != nil {
		return err
	}
	return store.CreateResume(ctx, resume)
}

func (s *Service) Update(ctx context.Context, resume *models.Resume) error {
	store, err := s.requireStore()
	if err != nil {
		return err
	}
	return store.UpdateResume(ctx, resume)
}

func (s *Service) Get(ctx context.Context, id string) (*models.Resume, error) {
	store, err := s.requireStore()
	if err != nil {
		return nil, err
	}
	return store.GetResume(ctx, id)
}

func (s *Service) ListByUser(ctx context.Context, userID string) ([]models.Resume, error) {
	store, err := s.requireStore()
	if err != nil {
		return nil, err
	}
	return store.ListResumesByUser(ctx, userID)
}

func (s *Service) Delete(ctx context.Context, id string) error {
	store, err := s.requireStore()
	if err != nil {
		return err
	}
	return store.DeleteResume(ctx, id)
}

func (s *Service) requireStore() (*db.Store, error) {
	if s == nil || s.store == nil {
		return nil, errors.New("resumes: store is not configured")
	}
	return s.store, nil
}
