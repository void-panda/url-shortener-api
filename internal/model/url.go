package model

import "time"

// URL represents a shortened URL owned by a user
type URL struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	ShortCode string    `json:"short_code"`
	LongURL   string    `json:"long_url"`
	ShortURL  string    `json:"short_url,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateURLRequest represents the request body for creating a short URL
type CreateURLRequest struct {
	LongURL string `json:"long_url"`
}

// CreateURLResponse represents the response after creating a short URL
type CreateURLResponse struct {
	ID        string    `json:"id"`
	ShortCode string    `json:"short_code"`
	ShortURL  string    `json:"short_url"`
	LongURL   string    `json:"long_url"`
	CreatedAt time.Time `json:"created_at"`
}
