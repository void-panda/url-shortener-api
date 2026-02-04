package tests

import (
	"testing"
	"time"

	"github.com/zannns/go-url-shortener/internal/model"
	"github.com/zannns/go-url-shortener/internal/repository"
)

func TestInMemoryURLRepository_Create(t *testing.T) {
	repo := repository.NewInMemoryURLRepository()

	url := &model.URL{
		ID:        "url-1",
		UserID:    "user-1",
		ShortCode: "abc123",
		LongURL:   "https://example.com/long/path",
		CreatedAt: time.Now(),
	}

	err := repo.Create(url)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	retrieved, err := repo.GetByID("url-1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if retrieved.ShortCode != "abc123" {
		t.Errorf("expected short code abc123, got %s", retrieved.ShortCode)
	}
}

func TestInMemoryURLRepository_GetByShortCode(t *testing.T) {
	repo := repository.NewInMemoryURLRepository()

	url := &model.URL{
		ID:        "url-1",
		UserID:    "user-1",
		ShortCode: "abc123",
		LongURL:   "https://example.com/long/path",
		CreatedAt: time.Now(),
	}

	repo.Create(url)

	retrieved, err := repo.GetByShortCode("abc123")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if retrieved.LongURL != "https://example.com/long/path" {
		t.Errorf("expected long URL https://example.com/long/path, got %s", retrieved.LongURL)
	}
}

func TestInMemoryURLRepository_GetByUserID(t *testing.T) {
	repo := repository.NewInMemoryURLRepository()

	url1 := &model.URL{
		ID:        "url-1",
		UserID:    "user-1",
		ShortCode: "abc123",
		LongURL:   "https://example.com/1",
		CreatedAt: time.Now(),
	}
	url2 := &model.URL{
		ID:        "url-2",
		UserID:    "user-1",
		ShortCode: "def456",
		LongURL:   "https://example.com/2",
		CreatedAt: time.Now(),
	}
	url3 := &model.URL{
		ID:        "url-3",
		UserID:    "user-2",
		ShortCode: "ghi789",
		LongURL:   "https://example.com/3",
		CreatedAt: time.Now(),
	}

	repo.Create(url1)
	repo.Create(url2)
	repo.Create(url3)

	urls, err := repo.GetByUserID("user-1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if len(urls) != 2 {
		t.Errorf("expected 2 URLs, got %d", len(urls))
	}
}

func TestInMemoryURLRepository_Delete(t *testing.T) {
	repo := repository.NewInMemoryURLRepository()

	url := &model.URL{
		ID:        "url-1",
		UserID:    "user-1",
		ShortCode: "abc123",
		LongURL:   "https://example.com/long/path",
		CreatedAt: time.Now(),
	}

	repo.Create(url)

	err := repo.Delete("url-1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	_, err = repo.GetByID("url-1")
	if err != repository.ErrURLNotFound {
		t.Errorf("expected ErrURLNotFound, got %v", err)
	}

	// Verify short code is also removed
	_, err = repo.GetByShortCode("abc123")
	if err != repository.ErrURLNotFound {
		t.Errorf("expected ErrURLNotFound for short code, got %v", err)
	}
}

func TestInMemoryURLRepository_ShortCodeExists(t *testing.T) {
	repo := repository.NewInMemoryURLRepository()

	url := &model.URL{
		ID:        "url-1",
		UserID:    "user-1",
		ShortCode: "abc123",
		LongURL:   "https://example.com/long/path",
		CreatedAt: time.Now(),
	}

	repo.Create(url)

	if !repo.ShortCodeExists("abc123") {
		t.Error("expected short code to exist")
	}

	if repo.ShortCodeExists("nonexistent") {
		t.Error("expected short code to not exist")
	}
}

func TestInMemoryURLRepository_GetByID_NotFound(t *testing.T) {
	repo := repository.NewInMemoryURLRepository()

	_, err := repo.GetByID("nonexistent")
	if err != repository.ErrURLNotFound {
		t.Errorf("expected ErrURLNotFound, got %v", err)
	}
}

func TestInMemoryURLRepository_Delete_NotFound(t *testing.T) {
	repo := repository.NewInMemoryURLRepository()

	err := repo.Delete("nonexistent")
	if err != repository.ErrURLNotFound {
		t.Errorf("expected ErrURLNotFound, got %v", err)
	}
}
