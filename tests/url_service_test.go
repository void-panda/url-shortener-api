package tests

import (
	"testing"
	"time"

	"github.com/zannns/go-url-shortener/internal/model"
	"github.com/zannns/go-url-shortener/internal/repository"
	"github.com/zannns/go-url-shortener/internal/service"
)

func TestURLService_CreateURL(t *testing.T) {
	repo := repository.NewInMemoryURLRepository()
	svc := service.NewURLService(repo, "http://localhost:8080")

	url, err := svc.CreateURL("user-1", "https://example.com/very/long/path")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if url.ShortCode == "" {
		t.Error("expected short code to be generated")
	}
	if url.ShortURL == "" {
		t.Error("expected short URL to be set")
	}
	if url.UserID != "user-1" {
		t.Errorf("expected user ID user-1, got %s", url.UserID)
	}
}

func TestURLService_CreateURL_EmptyLongURL(t *testing.T) {
	repo := repository.NewInMemoryURLRepository()
	svc := service.NewURLService(repo, "http://localhost:8080")

	_, err := svc.CreateURL("user-1", "")
	if err != service.ErrEmptyLongURL {
		t.Errorf("expected ErrEmptyLongURL, got %v", err)
	}
}

func TestURLService_GetUserURLs(t *testing.T) {
	repo := repository.NewInMemoryURLRepository()
	svc := service.NewURLService(repo, "http://localhost:8080")

	// Create some URLs
	svc.CreateURL("user-1", "https://example.com/1")
	svc.CreateURL("user-1", "https://example.com/2")
	svc.CreateURL("user-2", "https://example.com/3")

	urls, err := svc.GetUserURLs("user-1")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(urls) != 2 {
		t.Errorf("expected 2 URLs, got %d", len(urls))
	}

	// Verify short URLs are populated
	for _, url := range urls {
		if url.ShortURL == "" {
			t.Error("expected short URL to be populated")
		}
	}
}

func TestURLService_GetURLByID(t *testing.T) {
	repo := repository.NewInMemoryURLRepository()
	svc := service.NewURLService(repo, "http://localhost:8080")

	created, _ := svc.CreateURL("user-1", "https://example.com/test")

	retrieved, err := svc.GetURLByID("user-1", created.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if retrieved.ID != created.ID {
		t.Errorf("expected ID %s, got %s", created.ID, retrieved.ID)
	}
}

func TestURLService_GetURLByID_NotOwned(t *testing.T) {
	repo := repository.NewInMemoryURLRepository()
	svc := service.NewURLService(repo, "http://localhost:8080")

	created, _ := svc.CreateURL("user-1", "https://example.com/test")

	_, err := svc.GetURLByID("user-2", created.ID)
	if err != service.ErrURLNotOwned {
		t.Errorf("expected ErrURLNotOwned, got %v", err)
	}
}

func TestURLService_GetURLByID_NotFound(t *testing.T) {
	repo := repository.NewInMemoryURLRepository()
	svc := service.NewURLService(repo, "http://localhost:8080")

	_, err := svc.GetURLByID("user-1", "nonexistent")
	if err != repository.ErrURLNotFound {
		t.Errorf("expected ErrURLNotFound, got %v", err)
	}
}

func TestURLService_DeleteURL(t *testing.T) {
	repo := repository.NewInMemoryURLRepository()
	svc := service.NewURLService(repo, "http://localhost:8080")

	created, _ := svc.CreateURL("user-1", "https://example.com/test")

	err := svc.DeleteURL("user-1", created.ID)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	// Verify it's deleted
	_, err = svc.GetURLByID("user-1", created.ID)
	if err != repository.ErrURLNotFound {
		t.Errorf("expected ErrURLNotFound, got %v", err)
	}
}

func TestURLService_DeleteURL_NotOwned(t *testing.T) {
	repo := repository.NewInMemoryURLRepository()
	svc := service.NewURLService(repo, "http://localhost:8080")

	created, _ := svc.CreateURL("user-1", "https://example.com/test")

	err := svc.DeleteURL("user-2", created.ID)
	if err != service.ErrURLNotOwned {
		t.Errorf("expected ErrURLNotOwned, got %v", err)
	}
}

func TestURLService_ResolveShortCode(t *testing.T) {
	repo := repository.NewInMemoryURLRepository()
	svc := service.NewURLService(repo, "http://localhost:8080")

	// Create a URL directly in repo to control the short code
	url := &model.URL{
		ID:        "url-1",
		UserID:    "user-1",
		ShortCode: "test123",
		LongURL:   "https://example.com/destination",
		CreatedAt: time.Now(),
	}
	repo.Create(url)

	longURL, err := svc.ResolveShortCode("test123")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if longURL != "https://example.com/destination" {
		t.Errorf("expected long URL https://example.com/destination, got %s", longURL)
	}
}

func TestURLService_ResolveShortCode_NotFound(t *testing.T) {
	repo := repository.NewInMemoryURLRepository()
	svc := service.NewURLService(repo, "http://localhost:8080")

	_, err := svc.ResolveShortCode("nonexistent")
	if err != repository.ErrURLNotFound {
		t.Errorf("expected ErrURLNotFound, got %v", err)
	}
}
