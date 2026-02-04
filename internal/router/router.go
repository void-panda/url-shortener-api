package router

import (
	"net/http"

	"github.com/zannns/go-url-shortener/internal/handler"
	"github.com/zannns/go-url-shortener/internal/middleware"

	httpSwagger "github.com/swaggo/http-swagger"
	_ "github.com/zannns/go-url-shortener/docs"
)

// Router handles HTTP routing
type Router struct {
	mux            *http.ServeMux
	authHandler    *handler.AuthHandler
	urlHandler     *handler.URLHandler
	authMiddleware *middleware.AuthMiddleware
}

// NewRouter creates a new router with all routes configured
func NewRouter(
	authHandler *handler.AuthHandler,
	urlHandler *handler.URLHandler,
	authMiddleware *middleware.AuthMiddleware,
) *Router {
	r := &Router{
		mux:            http.NewServeMux(),
		authHandler:    authHandler,
		urlHandler:     urlHandler,
		authMiddleware: authMiddleware,
	}

	r.setupRoutes()
	return r
}

func (r *Router) setupRoutes() {
	// Health check
	r.mux.HandleFunc("GET /health", func(w http.ResponseWriter, req *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	// Swagger UI
	r.mux.Handle("GET /docs/", httpSwagger.WrapHandler)

	// Auth routes (public)
	r.mux.HandleFunc("GET /auth/google/login", r.authHandler.GoogleLogin)
	r.mux.HandleFunc("GET /auth/google/callback", r.authHandler.GoogleCallback)

	// Auth routes (protected)
	r.mux.HandleFunc("GET /auth/me", r.authMiddleware.RequireAuth(r.authHandler.Me))

	// URL routes (protected)
	r.mux.HandleFunc("POST /urls", r.authMiddleware.RequireAuth(r.urlHandler.CreateURL))
	r.mux.HandleFunc("GET /urls", r.authMiddleware.RequireAuth(r.urlHandler.ListURLs))
	r.mux.HandleFunc("GET /urls/{id}", r.authMiddleware.RequireAuth(r.urlHandler.GetURL))
	r.mux.HandleFunc("DELETE /urls/{id}", r.authMiddleware.RequireAuth(r.urlHandler.DeleteURL))

	// Public redirect route
	r.mux.HandleFunc("GET /r/{short_code}", r.urlHandler.Redirect)
}

// ServeHTTP implements the http.Handler interface
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	// Add CORS headers for development
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

	if req.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	r.mux.ServeHTTP(w, req)
}
