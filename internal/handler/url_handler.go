package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/zannns/go-url-shortener/internal/middleware"
	"github.com/zannns/go-url-shortener/internal/model"
	"github.com/zannns/go-url-shortener/internal/repository"
	"github.com/zannns/go-url-shortener/internal/service"
	"github.com/zannns/go-url-shortener/pkg/logger"
	"github.com/zannns/go-url-shortener/pkg/response"
)

// URLHandler handles URL endpoints
type URLHandler struct {
	urlService *service.URLService
}

// NewURLHandler creates a new URL handler
func NewURLHandler(urlService *service.URLService) *URLHandler {
	return &URLHandler{
		urlService: urlService,
	}
}

// CreateURL godoc
// @Summary Create a short URL
// @Description Creates a new short URL for the authenticated user
// @Tags urls
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body model.CreateURLRequest true "URL to shorten"
// @Success 201 {object} response.APIResponse{data=model.CreateURLResponse} "Created URL"
// @Failure 400 {object} response.APIResponse "Bad request"
// @Failure 401 {object} response.APIResponse "Unauthorized"
// @Failure 500 {object} response.APIResponse "Internal server error"
// @Router /urls [post]
func (h *URLHandler) CreateURL(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	if userID == "" {
		response.Unauthorized(w, "not authenticated")
		return
	}

	var req model.CreateURLRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.BadRequest(w, "invalid request body")
		return
	}

	url, err := h.urlService.CreateURL(userID, req.LongURL)
	if err != nil {
		if errors.Is(err, service.ErrEmptyLongURL) {
			response.BadRequest(w, err.Error())
			return
		}
		logger.Error("failed to create URL", "error", err)
		response.InternalError(w, "failed to create short URL")
		return
	}

	response.Created(w, model.CreateURLResponse{
		ID:        url.ID,
		ShortCode: url.ShortCode,
		ShortURL:  url.ShortURL,
		LongURL:   url.LongURL,
		CreatedAt: url.CreatedAt,
	})
}

// ListURLs godoc
// @Summary List user's URLs
// @Description Returns all URLs owned by the authenticated user
// @Tags urls
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.APIResponse{data=[]model.URL} "List of URLs"
// @Failure 401 {object} response.APIResponse "Unauthorized"
// @Failure 500 {object} response.APIResponse "Internal server error"
// @Router /urls [get]
func (h *URLHandler) ListURLs(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	if userID == "" {
		response.Unauthorized(w, "not authenticated")
		return
	}

	urls, err := h.urlService.GetUserURLs(userID)
	if err != nil {
		logger.Error("failed to list URLs", "error", err)
		response.InternalError(w, "failed to list URLs")
		return
	}

	response.Success(w, urls)
}

// GetURL godoc
// @Summary Get URL details
// @Description Returns details of a specific URL owned by the user
// @Tags urls
// @Produce json
// @Security BearerAuth
// @Param id path string true "URL ID"
// @Success 200 {object} response.APIResponse{data=model.URL} "URL details"
// @Failure 401 {object} response.APIResponse "Unauthorized"
// @Failure 403 {object} response.APIResponse "Forbidden - URL not owned by user"
// @Failure 404 {object} response.APIResponse "URL not found"
// @Router /urls/{id} [get]
func (h *URLHandler) GetURL(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	if userID == "" {
		response.Unauthorized(w, "not authenticated")
		return
	}

	urlID := extractPathParam(r.URL.Path, "/urls/")
	if urlID == "" {
		response.BadRequest(w, "missing URL ID")
		return
	}

	url, err := h.urlService.GetURLByID(userID, urlID)
	if err != nil {
		if errors.Is(err, repository.ErrURLNotFound) {
			response.NotFound(w, "URL not found")
			return
		}
		if errors.Is(err, service.ErrURLNotOwned) {
			response.Forbidden(w, "you don't have access to this URL")
			return
		}
		logger.Error("failed to get URL", "error", err)
		response.InternalError(w, "failed to get URL")
		return
	}

	response.Success(w, url)
}

// DeleteURL godoc
// @Summary Delete a URL
// @Description Deletes a URL owned by the authenticated user
// @Tags urls
// @Produce json
// @Security BearerAuth
// @Param id path string true "URL ID"
// @Success 200 {object} response.APIResponse "Successfully deleted"
// @Failure 401 {object} response.APIResponse "Unauthorized"
// @Failure 403 {object} response.APIResponse "Forbidden - URL not owned by user"
// @Failure 404 {object} response.APIResponse "URL not found"
// @Router /urls/{id} [delete]
func (h *URLHandler) DeleteURL(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	if userID == "" {
		response.Unauthorized(w, "not authenticated")
		return
	}

	urlID := extractPathParam(r.URL.Path, "/urls/")
	if urlID == "" {
		response.BadRequest(w, "missing URL ID")
		return
	}

	err := h.urlService.DeleteURL(userID, urlID)
	if err != nil {
		if errors.Is(err, repository.ErrURLNotFound) {
			response.NotFound(w, "URL not found")
			return
		}
		if errors.Is(err, service.ErrURLNotOwned) {
			response.Forbidden(w, "you don't have access to this URL")
			return
		}
		logger.Error("failed to delete URL", "error", err)
		response.InternalError(w, "failed to delete URL")
		return
	}

	response.Success(w, map[string]string{"message": "URL deleted successfully"})
}

// Redirect godoc
// @Summary Redirect to long URL
// @Description Redirects from short URL to the original long URL
// @Tags redirect
// @Param short_code path string true "Short code"
// @Success 302 {string} string "Redirect to long URL"
// @Failure 404 {object} response.APIResponse "Short URL not found"
// @Router /r/{short_code} [get]
func (h *URLHandler) Redirect(w http.ResponseWriter, r *http.Request) {
	shortCode := extractPathParam(r.URL.Path, "/r/")
	if shortCode == "" {
		response.NotFound(w, "short code required")
		return
	}

	logger.Info("redirect request", "short_code", shortCode, "ip", r.RemoteAddr, "user_agent", r.UserAgent())

	longURL, err := h.urlService.ResolveShortCode(shortCode)
	if err != nil {
		if errors.Is(err, repository.ErrURLNotFound) {
			response.NotFound(w, "short URL not found")
			return
		}
		logger.Error("failed to resolve short code", "error", err)
		response.InternalError(w, "failed to redirect")
		return
	}

	http.Redirect(w, r, longURL, http.StatusFound)
}

// extractPathParam extracts a parameter from a URL path after a prefix
func extractPathParam(path, prefix string) string {
	if !strings.HasPrefix(path, prefix) {
		return ""
	}
	param := strings.TrimPrefix(path, prefix)
	// Remove any trailing slashes or additional path segments
	if idx := strings.Index(param, "/"); idx != -1 {
		param = param[:idx]
	}
	return param
}
