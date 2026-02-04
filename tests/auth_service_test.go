package tests

import (
	"testing"
	"time"

	"github.com/zannns/go-url-shortener/internal/model"
	"github.com/zannns/go-url-shortener/internal/repository"
	"github.com/zannns/go-url-shortener/internal/service"
)

func TestAuthService_GenerateToken(t *testing.T) {
	userRepo := repository.NewInMemoryUserRepository()
	authSvc := service.NewAuthService(userRepo, nil, "test-secret-key", 24*time.Hour)

	user := &model.User{
		ID:        "user-1",
		GoogleID:  "google-123",
		Email:     "test@example.com",
		Name:      "Test User",
		CreatedAt: time.Now(),
	}

	token, err := authSvc.GenerateToken(user)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if token == "" {
		t.Error("expected token to be generated")
	}

	// Token should have 3 parts
	parts := 0
	for _, c := range token {
		if c == '.' {
			parts++
		}
	}
	if parts != 2 {
		t.Errorf("expected token to have 3 parts (2 dots), got %d dots", parts)
	}
}

func TestAuthService_ValidateToken(t *testing.T) {
	userRepo := repository.NewInMemoryUserRepository()
	authSvc := service.NewAuthService(userRepo, nil, "test-secret-key", 24*time.Hour)

	user := &model.User{
		ID:        "user-1",
		GoogleID:  "google-123",
		Email:     "test@example.com",
		Name:      "Test User",
		CreatedAt: time.Now(),
	}

	token, _ := authSvc.GenerateToken(user)

	claims, err := authSvc.ValidateToken(token)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if claims.UserID != "user-1" {
		t.Errorf("expected user ID user-1, got %s", claims.UserID)
	}
	if claims.Email != "test@example.com" {
		t.Errorf("expected email test@example.com, got %s", claims.Email)
	}
}

func TestAuthService_ValidateToken_Invalid(t *testing.T) {
	userRepo := repository.NewInMemoryUserRepository()
	authSvc := service.NewAuthService(userRepo, nil, "test-secret-key", 24*time.Hour)

	_, err := authSvc.ValidateToken("invalid-token")
	if err != service.ErrInvalidToken {
		t.Errorf("expected ErrInvalidToken, got %v", err)
	}
}

func TestAuthService_ValidateToken_WrongSignature(t *testing.T) {
	userRepo := repository.NewInMemoryUserRepository()
	authSvc1 := service.NewAuthService(userRepo, nil, "secret-1", 24*time.Hour)
	authSvc2 := service.NewAuthService(userRepo, nil, "secret-2", 24*time.Hour)

	user := &model.User{
		ID:        "user-1",
		GoogleID:  "google-123",
		Email:     "test@example.com",
		Name:      "Test User",
		CreatedAt: time.Now(),
	}

	token, _ := authSvc1.GenerateToken(user)

	_, err := authSvc2.ValidateToken(token)
	if err != service.ErrInvalidSignature {
		t.Errorf("expected ErrInvalidSignature, got %v", err)
	}
}

func TestAuthService_ValidateToken_Expired(t *testing.T) {
	userRepo := repository.NewInMemoryUserRepository()
	// Very short expiry for testing
	authSvc := service.NewAuthService(userRepo, nil, "test-secret-key", -1*time.Hour)

	user := &model.User{
		ID:        "user-1",
		GoogleID:  "google-123",
		Email:     "test@example.com",
		Name:      "Test User",
		CreatedAt: time.Now(),
	}

	token, _ := authSvc.GenerateToken(user)

	_, err := authSvc.ValidateToken(token)
	if err != service.ErrTokenExpired {
		t.Errorf("expected ErrTokenExpired, got %v", err)
	}
}

func TestAuthService_GetUserByID(t *testing.T) {
	userRepo := repository.NewInMemoryUserRepository()
	authSvc := service.NewAuthService(userRepo, nil, "test-secret-key", 24*time.Hour)

	user := &model.User{
		ID:        "user-1",
		GoogleID:  "google-123",
		Email:     "test@example.com",
		Name:      "Test User",
		CreatedAt: time.Now(),
	}
	userRepo.Create(user)

	retrieved, err := authSvc.GetUserByID("user-1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if retrieved.Email != "test@example.com" {
		t.Errorf("expected email test@example.com, got %s", retrieved.Email)
	}
}

func TestAuthService_GetUserByID_NotFound(t *testing.T) {
	userRepo := repository.NewInMemoryUserRepository()
	authSvc := service.NewAuthService(userRepo, nil, "test-secret-key", 24*time.Hour)

	_, err := authSvc.GetUserByID("nonexistent")
	if err != repository.ErrUserNotFound {
		t.Errorf("expected ErrUserNotFound, got %v", err)
	}
}
