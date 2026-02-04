package repository

import (
	"errors"
	"sync"

	"github.com/zannns/go-url-shortener/internal/model"
)

var (
	ErrUserNotFound = errors.New("user not found")
)

// UserRepository defines the interface for user data operations
type UserRepository interface {
	Create(user *model.User) error
	GetByID(id string) (*model.User, error)
	GetByGoogleID(googleID string) (*model.User, error)
	GetByEmail(email string) (*model.User, error)
}

// InMemoryUserRepository is an in-memory implementation of UserRepository
type InMemoryUserRepository struct {
	mu       sync.RWMutex
	users    map[string]*model.User // by ID
	byGoogle map[string]string      // GoogleID -> ID
	byEmail  map[string]string      // Email -> ID
}

// NewInMemoryUserRepository creates a new in-memory user repository
func NewInMemoryUserRepository() *InMemoryUserRepository {
	return &InMemoryUserRepository{
		users:    make(map[string]*model.User),
		byGoogle: make(map[string]string),
		byEmail:  make(map[string]string),
	}
}

// Create stores a new user
func (r *InMemoryUserRepository) Create(user *model.User) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.users[user.ID] = user
	r.byGoogle[user.GoogleID] = user.ID
	r.byEmail[user.Email] = user.ID

	return nil
}

// GetByID retrieves a user by their ID
func (r *InMemoryUserRepository) GetByID(id string) (*model.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	user, exists := r.users[id]
	if !exists {
		return nil, ErrUserNotFound
	}
	return user, nil
}

// GetByGoogleID retrieves a user by their Google ID
func (r *InMemoryUserRepository) GetByGoogleID(googleID string) (*model.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	id, exists := r.byGoogle[googleID]
	if !exists {
		return nil, ErrUserNotFound
	}
	return r.users[id], nil
}

// GetByEmail retrieves a user by their email
func (r *InMemoryUserRepository) GetByEmail(email string) (*model.User, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	id, exists := r.byEmail[email]
	if !exists {
		return nil, ErrUserNotFound
	}
	return r.users[id], nil
}
