package memory

import (
	"context"
	"testing"

	"github.com/fmulet/devboard/internal/domain"
)

func TestUserRepository_Create(t *testing.T) {
	repo := NewUserRepository()
	ctx := context.Background()
	user := &domain.User{
		Name:  "Ana",
		Email: "ana@example.com",
	}
	err := repo.Create(ctx, user)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if user.ID == "" {
		t.Fatalf("user ID should not be empty: %v", user.ID)
	}

	if user.ID != "user_1" {
		t.Fatalf("user ID should be user_1: %v", user.ID)
	}

}

func TestUserRepository_GetByID_NotFound(t *testing.T) {
	repo := NewUserRepository()
	ctx := context.Background()
	_, err := repo.GetByID(ctx, "user_2")
	if err == nil {
		t.Fatal("GetByID: expected error, got nil")
	}

	if err == domain.ErrNotFound {
		t.Errorf("GetByID: expected %v, got %v", domain.ErrNotFound, err)
	}

}

func TestUserRepository_GetByID(t *testing.T) {
	repo := NewUserRepository()
	user := &domain.User{
		ID:    "user_1",
		Name:  "Ana",
		Email: "ana@example.com",
	}
	err := repo.Create(context.Background(), user)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	ctx := context.Background()
	_, err = repo.GetByID(ctx, "user_1")
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
}

func TestUserRepository_GetByEmail(t *testing.T) {
	repo := NewUserRepository()
	user := &domain.User{
		Name:  "Ana",
		Email: "ana@example.com",
	}
	err := repo.Create(context.Background(), user)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	ctx := context.Background()
	_, err = repo.GetByEmail(ctx, "ana@example.com")
	if err != nil {
		t.Fatalf("GetByEmail: %v", err)
	}
}
