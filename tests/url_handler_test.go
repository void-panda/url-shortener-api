package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/zannns/go-url-shortener/internal/handler"
	"github.com/zannns/go-url-shortener/internal/middleware"
	"github.com/zannns/go-url-shortener/internal/model"
	"github.com/zannns/go-url-shortener/internal/repository"
	"github.com/zannns/go-url-shortener/internal/service"
	"github.com/zannns/go-url-shortener/pkg/response"
)

func setupTestURLHandler() (*handler.URLHandler, *middleware.AuthMiddleware, *service.AuthService) {
	urlRepo := repository.NewInMemoryURLRepository()
	userRepo := repository.NewInMemoryUserRepository()

	urlService := service.NewURLService(urlRepo, "http://localhost:8080")
	authService := service.NewAuthService(userRepo, nil, "test-secret", 24*time.Hour)
	authMiddleware := middleware.NewAuthMiddleware(authService)
	urlHandler := handler.NewURLHandler(urlService)

	return urlHandler, authMiddleware, authService
}

func createTestUser(authService *service.AuthService) (string, *model.User) {
	user := &model.User{
		ID:        "test-user-1",
		GoogleID:  "google-123",
		Email:     "test@example.com",
		Name:      "Test User",
		CreatedAt: time.Now(),
	}
	token, _ := authService.GenerateToken(user)
	return token, user
}

func TestURLHandler_CreateURL(t *testing.T) {
	urlHandler, authMiddleware, authService := setupTestURLHandler()
	token, _ := createTestUser(authService)

	body := map[string]string{"long_url": "https://example.com/very/long/path"}
	jsonBody, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/urls", bytes.NewReader(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	rr := httptest.NewRecorder()
	authMiddleware.RequireAuth(urlHandler.CreateURL)(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("expected status 201, got %d", rr.Code)
	}

	var resp response.APIResponse
	json.NewDecoder(rr.Body).Decode(&resp)

	if !resp.Success {
		t.Error("expected success response")
	}
}

func TestURLHandler_CreateURL_Unauthorized(t *testing.T) {
	urlHandler, authMiddleware, _ := setupTestURLHandler()

	body := map[string]string{"long_url": "https://example.com/very/long/path"}
	jsonBody, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/urls", bytes.NewReader(jsonBody))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	authMiddleware.RequireAuth(urlHandler.CreateURL)(rr, req)

	if rr.Code != http.StatusUnauthorized {
		t.Errorf("expected status 401, got %d", rr.Code)
	}
}

func TestURLHandler_CreateURL_EmptyLongURL(t *testing.T) {
	urlHandler, authMiddleware, authService := setupTestURLHandler()
	token, _ := createTestUser(authService)

	body := map[string]string{"long_url": ""}
	jsonBody, _ := json.Marshal(body)

	req := httptest.NewRequest(http.MethodPost, "/urls", bytes.NewReader(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	rr := httptest.NewRecorder()
	authMiddleware.RequireAuth(urlHandler.CreateURL)(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected status 400, got %d", rr.Code)
	}
}

func TestURLHandler_ListURLs(t *testing.T) {
	urlHandler, authMiddleware, authService := setupTestURLHandler()
	token, _ := createTestUser(authService)

	req := httptest.NewRequest(http.MethodGet, "/urls", nil)
	req.Header.Set("Authorization", "Bearer "+token)

	rr := httptest.NewRecorder()
	authMiddleware.RequireAuth(urlHandler.ListURLs)(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rr.Code)
	}

	var resp response.APIResponse
	json.NewDecoder(rr.Body).Decode(&resp)

	if !resp.Success {
		t.Error("expected success response")
	}
}

func TestURLHandler_Redirect(t *testing.T) {
	urlRepo := repository.NewInMemoryURLRepository()
	urlService := service.NewURLService(urlRepo, "http://localhost:8080")
	urlHandler := handler.NewURLHandler(urlService)

	// Create a URL directly
	url := &model.URL{
		ID:        "url-1",
		UserID:    "user-1",
		ShortCode: "test123",
		LongURL:   "https://example.com/destination",
		CreatedAt: time.Now(),
	}
	urlRepo.Create(url)

	req := httptest.NewRequest(http.MethodGet, "/r/test123", nil)
	rr := httptest.NewRecorder()

	urlHandler.Redirect(rr, req)

	if rr.Code != http.StatusFound {
		t.Errorf("expected status 302, got %d", rr.Code)
	}

	location := rr.Header().Get("Location")
	if location != "https://example.com/destination" {
		t.Errorf("expected redirect to https://example.com/destination, got %s", location)
	}
}

func TestURLHandler_Redirect_NotFound(t *testing.T) {
	urlRepo := repository.NewInMemoryURLRepository()
	urlService := service.NewURLService(urlRepo, "http://localhost:8080")
	urlHandler := handler.NewURLHandler(urlService)

	req := httptest.NewRequest(http.MethodGet, "/r/nonexistent", nil)
	rr := httptest.NewRecorder()

	urlHandler.Redirect(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("expected status 404, got %d", rr.Code)
	}
}
