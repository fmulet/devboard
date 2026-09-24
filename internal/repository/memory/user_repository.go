// Package memory provides an in-memory implementation of the UserRepository interface.
package memory

import (
	"context"
	"fmt"
	"sync"

	"github.com/fmulet/devboard/internal/domain"
)

// UserRepository is an in-memory implementation of the UserRepository interface.
type UserRepository struct {
	mu    sync.RWMutex
	users map[string]*domain.User
}

// NewUserRepository creates a new UserRepository.
func NewUserRepository() *UserRepository {
	return &UserRepository{
		users: make(map[string]*domain.User),
	}
}

// Create saves a new user to the repository.
func (r *UserRepository) Create(_ context.Context, user *domain.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	user.ID = fmt.Sprintf("user_%d", len(r.users)+1)
	r.users[user.ID] = user
	return nil
}

// GetByID retrieves a user by their ID.
func (r *UserRepository) GetByID(_ context.Context, id string) (*domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	user, ok := r.users[id]
	if !ok {
		return nil, fmt.Errorf("failed to get user by id: %w", domain.ErrNotFound)
	}
	return user, nil
}

// GetByEmail retrieves a user by their email.
func (r *UserRepository) GetByEmail(_ context.Context, email string) (*domain.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, user := range r.users {
		if user.Email == email {
			return user, nil
		}
	}
	// Cambiamos esto para envolver el error de dominio con %w
	return nil, fmt.Errorf("failed to get user by email: %w", domain.ErrNotFound)
}
