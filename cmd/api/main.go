// @title URL Shortener API
// @version 1.0
// @description A URL shortening service with Google OAuth authentication
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.email support@example.com

// @license.name MIT
// @license.url https://opensource.org/licenses/MIT

// @host localhost:8080
// @BasePath /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter your bearer token in the format: Bearer <token>

package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/zannns/go-url-shortener/internal/config"
	"github.com/zannns/go-url-shortener/internal/handler"
	"github.com/zannns/go-url-shortener/internal/middleware"
	"github.com/zannns/go-url-shortener/internal/oauth"
	"github.com/zannns/go-url-shortener/internal/repository"
	"github.com/zannns/go-url-shortener/internal/router"
	"github.com/zannns/go-url-shortener/internal/service"
	"github.com/zannns/go-url-shortener/pkg/logger"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize repositories
	userRepo := repository.NewInMemoryUserRepository()
	urlRepo := repository.NewInMemoryURLRepository()

	// Initialize OAuth
	googleOAuth := oauth.NewGoogleOAuth(
		cfg.GoogleClientID,
		cfg.GoogleSecret,
		cfg.GoogleRedirect,
	)

	// Initialize services
	authService := service.NewAuthService(userRepo, googleOAuth, cfg.JWTSecret, cfg.TokenExpiry)
	urlService := service.NewURLService(urlRepo, cfg.BaseURL)

	// Initialize middleware
	authMiddleware := middleware.NewAuthMiddleware(authService)

	// Initialize handlers
	authHandler := handler.NewAuthHandler(authService)
	urlHandler := handler.NewURLHandler(urlService)

	// Initialize router
	r := router.NewRouter(authHandler, urlHandler, authMiddleware)

	// Create server
	server := &http.Server{
		Addr:         ":" + cfg.ServerPort,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		logger.Info("starting server", "port", cfg.ServerPort, "base_url", cfg.BaseURL)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Error("server forced to shutdown", "error", err)
	}

	logger.Info("server stopped")
}
