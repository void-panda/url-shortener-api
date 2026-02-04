package tests

import (
	"testing"
	"time"

	"github.com/zannns/go-url-shortener/internal/model"
	"github.com/zannns/go-url-shortener/internal/repository"
)

func TestInMemoryUserRepository_Create(t *testing.T) {
	repo := repository.NewInMemoryUserRepository()

	user := &model.User{
		ID:        "user-1",
		GoogleID:  "google-123",
		Email:     "test@example.com",
		Name:      "Test User",
		Picture:   "https://example.com/pic.jpg",
		CreatedAt: time.Now(),
	}

	err := repo.Create(user)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Verify user can be retrieved
	retrieved, err := repo.GetByID("user-1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if retrieved.Email != "test@example.com" {
		t.Errorf("expected email test@example.com, got %s", retrieved.Email)
	}
}

func TestInMemoryUserRepository_GetByGoogleID(t *testing.T) {
	repo := repository.NewInMemoryUserRepository()

	user := &model.User{
		ID:        "user-1",
		GoogleID:  "google-123",
		Email:     "test@example.com",
		Name:      "Test User",
		CreatedAt: time.Now(),
	}

	repo.Create(user)

	retrieved, err := repo.GetByGoogleID("google-123")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if retrieved.ID != "user-1" {
		t.Errorf("expected ID user-1, got %s", retrieved.ID)
	}
}

func TestInMemoryUserRepository_GetByEmail(t *testing.T) {
	repo := repository.NewInMemoryUserRepository()

	user := &model.User{
		ID:        "user-1",
		GoogleID:  "google-123",
		Email:     "test@example.com",
		Name:      "Test User",
		CreatedAt: time.Now(),
	}

	repo.Create(user)

	retrieved, err := repo.GetByEmail("test@example.com")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if retrieved.ID != "user-1" {
		t.Errorf("expected ID user-1, got %s", retrieved.ID)
	}
}

func TestInMemoryUserRepository_GetByID_NotFound(t *testing.T) {
	repo := repository.NewInMemoryUserRepository()

	_, err := repo.GetByID("nonexistent")
	if err != repository.ErrUserNotFound {
		t.Errorf("expected ErrUserNotFound, got %v", err)
	}
}

func TestInMemoryUserRepository_GetByGoogleID_NotFound(t *testing.T) {
	repo := repository.NewInMemoryUserRepository()

	_, err := repo.GetByGoogleID("nonexistent")
	if err != repository.ErrUserNotFound {
		t.Errorf("expected ErrUserNotFound, got %v", err)
	}
}

func TestInMemoryUserRepository_GetByEmail_NotFound(t *testing.T) {
	repo := repository.NewInMemoryUserRepository()

	_, err := repo.GetByEmail("nonexistent@example.com")
	if err != repository.ErrUserNotFound {
		t.Errorf("expected ErrUserNotFound, got %v", err)
	}
}
