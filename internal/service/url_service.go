package service

import (
	"errors"
	"fmt"
	"time"

	"github.com/zannns/go-url-shortener/internal/model"
	"github.com/zannns/go-url-shortener/internal/repository"
	"github.com/zannns/go-url-shortener/internal/shortener"
)

var (
	ErrURLNotOwned  = errors.New("url not owned by user")
	ErrInvalidURL   = errors.New("invalid url")
	ErrEmptyLongURL = errors.New("long_url is required")
)

// URLService handles URL operations
type URLService struct {
	urlRepo repository.URLRepository
	baseURL string
}

// NewURLService creates a new URL service
func NewURLService(urlRepo repository.URLRepository, baseURL string) *URLService {
	return &URLService{
		urlRepo: urlRepo,
		baseURL: baseURL,
	}
}

// CreateURL creates a new short URL
func (s *URLService) CreateURL(userID, longURL string) (*model.URL, error) {
	if longURL == "" {
		return nil, ErrEmptyLongURL
	}

	// Generate unique short code
	var shortCode string
	var err error

	for attempts := 0; attempts < 5; attempts++ {
		shortCode, err = shortener.GenerateShortCode(7)
		if err != nil {
			return nil, fmt.Errorf("failed to generate short code: %w", err)
		}

		if !s.urlRepo.ShortCodeExists(shortCode) {
			break
		}
	}

	// Generate ID
	id, err := shortener.GenerateID()
	if err != nil {
		return nil, fmt.Errorf("failed to generate URL ID: %w", err)
	}

	url := &model.URL{
		ID:        id,
		UserID:    userID,
		ShortCode: shortCode,
		LongURL:   longURL,
		ShortURL:  fmt.Sprintf("%s/r/%s", s.baseURL, shortCode),
		CreatedAt: time.Now(),
	}

	if err := s.urlRepo.Create(url); err != nil {
		return nil, fmt.Errorf("failed to create URL: %w", err)
	}

	return url, nil
}

// GetUserURLs returns all URLs owned by a user
func (s *URLService) GetUserURLs(userID string) ([]*model.URL, error) {
	urls, err := s.urlRepo.GetByUserID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get URLs: %w", err)
	}

	// Add short URL to each
	for _, url := range urls {
		url.ShortURL = fmt.Sprintf("%s/r/%s", s.baseURL, url.ShortCode)
	}

	return urls, nil
}

// GetURLByID retrieves a URL by ID with ownership check
func (s *URLService) GetURLByID(userID, urlID string) (*model.URL, error) {
	url, err := s.urlRepo.GetByID(urlID)
	if err != nil {
		if errors.Is(err, repository.ErrURLNotFound) {
			return nil, repository.ErrURLNotFound
		}
		return nil, fmt.Errorf("failed to get URL: %w", err)
	}

	if url.UserID != userID {
		return nil, ErrURLNotOwned
	}

	url.ShortURL = fmt.Sprintf("%s/r/%s", s.baseURL, url.ShortCode)
	return url, nil
}

// DeleteURL removes a URL with ownership check
func (s *URLService) DeleteURL(userID, urlID string) error {
	url, err := s.urlRepo.GetByID(urlID)
	if err != nil {
		if errors.Is(err, repository.ErrURLNotFound) {
			return repository.ErrURLNotFound
		}
		return fmt.Errorf("failed to get URL: %w", err)
	}

	if url.UserID != userID {
		return ErrURLNotOwned
	}

	if err := s.urlRepo.Delete(urlID); err != nil {
		return fmt.Errorf("failed to delete URL: %w", err)
	}

	return nil
}

// ResolveShortCode returns the long URL for a short code (for redirect)
func (s *URLService) ResolveShortCode(shortCode string) (string, error) {
	url, err := s.urlRepo.GetByShortCode(shortCode)
	if err != nil {
		if errors.Is(err, repository.ErrURLNotFound) {
			return "", repository.ErrURLNotFound
		}
		return "", fmt.Errorf("failed to resolve short code: %w", err)
	}

	return url.LongURL, nil
}
