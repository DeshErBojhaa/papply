// Package service contains business logic that sits between handlers and the store layer.
package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"

	"github.com/DeshErBojhaa/apply/backend/internal/crypto"
	"github.com/DeshErBojhaa/apply/backend/internal/domain"
	"github.com/DeshErBojhaa/apply/backend/internal/errs"
	"github.com/DeshErBojhaa/apply/backend/internal/store/postgres"
)

// UpdateProfileRequest holds the fields a user can update on their profile.
type UpdateProfileRequest struct {
	Name           string
	Region         string
	PreferredRoles []string
	Skills         []string
	Seniority      string
	RemotePref     string
	EmploymentPref string
}

// UserService handles user business logic including email encryption/decryption.
type UserService struct {
	store     postgres.UserStore
	encryptor *crypto.EmailEncryptor
}

// NewUserService creates a UserService with the given store and email encryptor.
func NewUserService(store postgres.UserStore, encryptor *crypto.EmailEncryptor) *UserService {
	return &UserService{store: store, encryptor: encryptor}
}

// GetProfile returns the user's profile with decrypted email.
func (s *UserService) GetProfile(ctx context.Context, userID string) (*domain.User, error) {
	user, err := s.store.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return s.decryptEmail(user)
}

// UpdateProfile updates mutable profile fields and returns the updated user.
func (s *UserService) UpdateProfile(ctx context.Context, userID string, req UpdateProfileRequest) (*domain.User, error) {
	user := &domain.User{
		ID:             userID,
		Name:           req.Name,
		Region:         req.Region,
		PreferredRoles: req.PreferredRoles,
		Skills:         req.Skills,
		Seniority:      req.Seniority,
		RemotePref:     req.RemotePref,
		EmploymentPref: req.EmploymentPref,
	}
	updated, err := s.store.Update(ctx, user)
	if err != nil {
		return nil, err
	}
	return s.decryptEmail(updated)
}

// CompleteOnboarding marks the user as onboarded (idempotent).
func (s *UserService) CompleteOnboarding(ctx context.Context, userID string) error {
	return s.store.SetOnboarded(ctx, userID)
}

// FindOrCreate looks up a user by email, creating a new record if not found.
// Called by auth handlers after magic link / OAuth verification.
// Returns user with decrypted email.
func (s *UserService) FindOrCreate(ctx context.Context, email string) (*domain.User, error) {
	emailHash := s.encryptor.Hash(email)

	user, err := s.store.FindByEmailHash(ctx, emailHash)
	if err == nil {
		return s.decryptEmail(user)
	}

	// Any error other than not-found is unexpected
	if !isNotFound(err) {
		return nil, fmt.Errorf("user service: find by email hash: %w", err)
	}

	// User doesn't exist — create with a new random ID
	id, err := generateID()
	if err != nil {
		return nil, fmt.Errorf("user service: generate id: %w", err)
	}

	encryptedEmail, err := s.encryptor.Encrypt(email)
	if err != nil {
		return nil, fmt.Errorf("user service: encrypt email: %w", err)
	}

	if err := s.store.Create(ctx, id, encryptedEmail, emailHash); err != nil {
		return nil, fmt.Errorf("user service: create user: %w", err)
	}

	// Re-fetch to get full record with DB defaults
	user, err = s.store.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("user service: find after create: %w", err)
	}
	return s.decryptEmail(user)
}

// IsOnboarded reports whether the user has completed onboarding.
// Satisfies the middleware.OnboardingChecker interface.
func (s *UserService) IsOnboarded(ctx context.Context, userID string) (bool, error) {
	user, err := s.store.FindByID(ctx, userID)
	if err != nil {
		return false, err
	}
	return user.Onboarded, nil
}

// DeleteUser removes the user and all associated data (GDPR Article 17).
func (s *UserService) DeleteUser(ctx context.Context, userID string) error {
	return s.store.Delete(ctx, userID)
}

func (s *UserService) decryptEmail(user *domain.User) (*domain.User, error) {
	plain, err := s.encryptor.Decrypt(user.Email)
	if err != nil {
		return nil, fmt.Errorf("user service: decrypt email: %w", err)
	}
	user.Email = plain
	return user, nil
}

func generateID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func isNotFound(err error) bool {
	return errors.Is(err, errs.ErrNotFound)
}
