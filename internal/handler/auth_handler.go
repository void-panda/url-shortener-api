package handler

import (
	"net/http"

	"github.com/zannns/go-url-shortener/internal/middleware"
	"github.com/zannns/go-url-shortener/internal/service"
	"github.com/zannns/go-url-shortener/pkg/logger"
	"github.com/zannns/go-url-shortener/pkg/response"
)

// AuthHandler handles authentication endpoints
type AuthHandler struct {
	authService *service.AuthService
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

// GoogleLogin godoc
// @Summary Redirect to Google OAuth
// @Description Initiates Google OAuth flow by redirecting user to Google
// @Tags auth
// @Produce json
// @Success 302 {string} string "Redirect to Google"
// @Router /auth/google/login [get]
func (h *AuthHandler) GoogleLogin(w http.ResponseWriter, r *http.Request) {
	url, state := h.authService.GetGoogleLoginURL()

	// Set state cookie for CSRF protection
	http.SetCookie(w, &http.Cookie{
		Name:     "oauth_state",
		Value:    state,
		Path:     "/",
		HttpOnly: true,
		Secure:   false, // Set to true in production with HTTPS
		MaxAge:   300,   // 5 minutes
	})

	http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}

// GoogleCallback godoc
// @Summary Handle Google OAuth callback
// @Description Processes Google OAuth callback and returns JWT token
// @Tags auth
// @Produce json
// @Param code query string true "Authorization code from Google"
// @Param state query string true "State parameter for CSRF protection"
// @Success 200 {object} map[string]interface{} "Returns JWT token and user info"
// @Failure 400 {object} response.APIResponse "Bad request"
// @Failure 500 {object} response.APIResponse "Internal server error"
// @Router /auth/google/callback [get]
func (h *AuthHandler) GoogleCallback(w http.ResponseWriter, r *http.Request) {
	// Get code from query params
	code := r.URL.Query().Get("code")
	if code == "" {
		response.BadRequest(w, "missing authorization code")
		return
	}

	// Verify state for CSRF protection
	state := r.URL.Query().Get("state")
	cookie, err := r.Cookie("oauth_state")
	if err != nil || cookie.Value != state {
		response.BadRequest(w, "invalid state parameter")
		return
	}

	// Clear state cookie
	http.SetCookie(w, &http.Cookie{
		Name:   "oauth_state",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
	})

	// Handle callback
	token, user, err := h.authService.HandleGoogleCallback(r.Context(), code)
	if err != nil {
		logger.Error("failed to handle google callback", "error", err)
		response.InternalError(w, "authentication failed")
		return
	}

	response.Success(w, map[string]interface{}{
		"token": token,
		"user":  user,
	})
}

// Me godoc
// @Summary Get current user info
// @Description Returns the authenticated user's information
// @Tags auth
// @Produce json
// @Security BearerAuth
// @Success 200 {object} response.APIResponse{data=model.User} "User information"
// @Failure 401 {object} response.APIResponse "Unauthorized"
// @Failure 404 {object} response.APIResponse "User not found"
// @Router /auth/me [get]
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	if userID == "" {
		response.Unauthorized(w, "not authenticated")
		return
	}

	user, err := h.authService.GetUserByID(userID)
	if err != nil {
		response.NotFound(w, "user not found")
		return
	}

	response.Success(w, user)
}
