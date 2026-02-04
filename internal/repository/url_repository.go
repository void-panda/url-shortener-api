package repository

import (
	"errors"
	"sync"

	"github.com/zannns/go-url-shortener/internal/model"
)

var (
	ErrURLNotFound = errors.New("url not found")
)

// URLRepository defines the interface for URL data operations
type URLRepository interface {
	Create(url *model.URL) error
	GetByID(id string) (*model.URL, error)
	GetByShortCode(shortCode string) (*model.URL, error)
	GetByUserID(userID string) ([]*model.URL, error)
	Delete(id string) error
	ShortCodeExists(shortCode string) bool
}

// InMemoryURLRepository is an in-memory implementation of URLRepository
type InMemoryURLRepository struct {
	mu          sync.RWMutex
	urls        map[string]*model.URL // by ID
	byShortCode map[string]string     // ShortCode -> ID
	byUserID    map[string][]string   // UserID -> []ID
}

// NewInMemoryURLRepository creates a new in-memory URL repository
func NewInMemoryURLRepository() *InMemoryURLRepository {
	return &InMemoryURLRepository{
		urls:        make(map[string]*model.URL),
		byShortCode: make(map[string]string),
		byUserID:    make(map[string][]string),
	}
}

// Create stores a new URL
func (r *InMemoryURLRepository) Create(url *model.URL) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.urls[url.ID] = url
	r.byShortCode[url.ShortCode] = url.ID
	r.byUserID[url.UserID] = append(r.byUserID[url.UserID], url.ID)

	return nil
}

// GetByID retrieves a URL by its ID
func (r *InMemoryURLRepository) GetByID(id string) (*model.URL, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	url, exists := r.urls[id]
	if !exists {
		return nil, ErrURLNotFound
	}
	return url, nil
}

// GetByShortCode retrieves a URL by its short code
func (r *InMemoryURLRepository) GetByShortCode(shortCode string) (*model.URL, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	id, exists := r.byShortCode[shortCode]
	if !exists {
		return nil, ErrURLNotFound
	}
	return r.urls[id], nil
}

// GetByUserID retrieves all URLs owned by a user
func (r *InMemoryURLRepository) GetByUserID(userID string) ([]*model.URL, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	ids, exists := r.byUserID[userID]
	if !exists {
		return []*model.URL{}, nil
	}

	urls := make([]*model.URL, 0, len(ids))
	for _, id := range ids {
		if url, ok := r.urls[id]; ok {
			urls = append(urls, url)
		}
	}

	return urls, nil
}

// Delete removes a URL by its ID
func (r *InMemoryURLRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	url, exists := r.urls[id]
	if !exists {
		return ErrURLNotFound
	}

	// Remove from byShortCode index
	delete(r.byShortCode, url.ShortCode)

	// Remove from byUserID index
	userURLs := r.byUserID[url.UserID]
	for i, urlID := range userURLs {
		if urlID == id {
			r.byUserID[url.UserID] = append(userURLs[:i], userURLs[i+1:]...)
			break
		}
	}

	// Remove from main storage
	delete(r.urls, id)

	return nil
}

// ShortCodeExists checks if a short code already exists
func (r *InMemoryURLRepository) ShortCodeExists(shortCode string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	_, exists := r.byShortCode[shortCode]
	return exists
}
