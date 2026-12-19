// Package usecase provides the use case layer for the application.
package usecase

import (
	"context"
	"errors"
	"fmt"

	"github.com/fmulet/devboard/services/identity/internal/domain"
)

// UserRepository defines the interface for user repository operations.
type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	GetByID(ctx context.Context, id string) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
}

// UserUseCase defines the use case for user operations.
type UserUseCase struct {
	repo UserRepository
}

// NewUserUseCase creates a new instance of UserUseCase.
func NewUserUseCase(repo UserRepository) *UserUseCase {
	return &UserUseCase{repo: repo}
}

// Create creates a new user.
func (uc *UserUseCase) Create(ctx context.Context, email, name, passwordHash string) (*domain.User, error) {
	existing, err := uc.repo.GetByEmail(ctx, email)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}
	if existing != nil {
		return nil, fmt.Errorf("user already exists: %w", domain.ErrAlreadyExists)
	}

	user := domain.User{Email: email, Name: name, PasswordHash: passwordHash}
	if !user.IsValid() {
		return nil, fmt.Errorf("invalid user: %w", domain.ErrInvalidInput)
	}
	if err := uc.repo.Create(ctx, &user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}
	return &user, nil
}

// GetByID retrieves a user by ID.
func (uc *UserUseCase) GetByID(ctx context.Context, id string) (*domain.User, error) {
	user, err := uc.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}
	return user, nil
}

// GetByEmail retrieves a user by email.
func (uc *UserUseCase) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	user, err := uc.repo.GetByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}
	return user, nil
}
