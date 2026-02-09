package users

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

func (s *Service) Create(ctx context.Context, user *models.User) error {
	store, err := s.requireStore()
	if err != nil {
		return err
	}
	return store.CreateUser(ctx, user)
}

func (s *Service) Update(ctx context.Context, user *models.User) error {
	store, err := s.requireStore()
	if err != nil {
		return err
	}
	return store.UpdateUser(ctx, user)
}

func (s *Service) Get(ctx context.Context, id string) (*models.User, error) {
	store, err := s.requireStore()
	if err != nil {
		return nil, err
	}
	return store.GetUser(ctx, id)
}

func (s *Service) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	store, err := s.requireStore()
	if err != nil {
		return nil, err
	}
	return store.GetUserByEmail(ctx, email)
}

func (s *Service) List(ctx context.Context, limit int) ([]models.User, error) {
	store, err := s.requireStore()
	if err != nil {
		return nil, err
	}
	return store.ListUsers(ctx, limit)
}

func (s *Service) Delete(ctx context.Context, id string) error {
	store, err := s.requireStore()
	if err != nil {
		return err
	}
	return store.DeleteUser(ctx, id)
}

func (s *Service) requireStore() (*db.Store, error) {
	if s == nil || s.store == nil {
		return nil, errors.New("users: store is not configured")
	}
	return s.store, nil
}
