package service

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/zannns/go-url-shortener/internal/model"
	"github.com/zannns/go-url-shortener/internal/oauth"
	"github.com/zannns/go-url-shortener/internal/repository"
	"github.com/zannns/go-url-shortener/internal/shortener"
)

var (
	ErrInvalidToken     = errors.New("invalid token")
	ErrTokenExpired     = errors.New("token expired")
	ErrInvalidSignature = errors.New("invalid signature")
)

// TokenClaims represents JWT claims
type TokenClaims struct {
	UserID    string `json:"user_id"`
	Email     string `json:"email"`
	ExpiresAt int64  `json:"exp"`
	IssuedAt  int64  `json:"iat"`
}

// AuthService handles authentication operations
type AuthService struct {
	userRepo    repository.UserRepository
	googleOAuth *oauth.GoogleOAuth
	jwtSecret   []byte
	tokenExpiry time.Duration
}

// NewAuthService creates a new auth service
func NewAuthService(
	userRepo repository.UserRepository,
	googleOAuth *oauth.GoogleOAuth,
	jwtSecret string,
	tokenExpiry time.Duration,
) *AuthService {
	return &AuthService{
		userRepo:    userRepo,
		googleOAuth: googleOAuth,
		jwtSecret:   []byte(jwtSecret),
		tokenExpiry: tokenExpiry,
	}
}

// GetGoogleLoginURL returns the Google OAuth login URL
func (s *AuthService) GetGoogleLoginURL() (string, string) {
	state := generateState()
	url := s.googleOAuth.GetLoginURL(state)
	return url, state
}

// HandleGoogleCallback processes the OAuth callback and returns a token
func (s *AuthService) HandleGoogleCallback(ctx context.Context, code string) (string, *model.User, error) {
	// Exchange code for token
	oauthToken, err := s.googleOAuth.ExchangeCode(ctx, code)
	if err != nil {
		return "", nil, fmt.Errorf("failed to exchange code: %w", err)
	}

	// Get user info from Google
	userInfo, err := s.googleOAuth.GetUserInfo(ctx, oauthToken)
	if err != nil {
		return "", nil, fmt.Errorf("failed to get user info: %w", err)
	}

	// Find or create user
	user, err := s.userRepo.GetByGoogleID(userInfo.ID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			// Create new user
			userID, err := shortener.GenerateID()
			if err != nil {
				return "", nil, fmt.Errorf("failed to generate user ID: %w", err)
			}

			user = &model.User{
				ID:        userID,
				GoogleID:  userInfo.ID,
				Email:     userInfo.Email,
				Name:      userInfo.Name,
				Picture:   userInfo.Picture,
				CreatedAt: time.Now(),
			}

			if err := s.userRepo.Create(user); err != nil {
				return "", nil, fmt.Errorf("failed to create user: %w", err)
			}
		} else {
			return "", nil, fmt.Errorf("failed to get user: %w", err)
		}
	}

	// Generate JWT token
	token, err := s.GenerateToken(user)
	if err != nil {
		return "", nil, fmt.Errorf("failed to generate token: %w", err)
	}

	return token, user, nil
}

// GenerateToken creates a JWT token for the user
func (s *AuthService) GenerateToken(user *model.User) (string, error) {
	claims := TokenClaims{
		UserID:    user.ID,
		Email:     user.Email,
		ExpiresAt: time.Now().Add(s.tokenExpiry).Unix(),
		IssuedAt:  time.Now().Unix(),
	}

	// Create header
	header := map[string]string{
		"alg": "HS256",
		"typ": "JWT",
	}

	headerJSON, err := json.Marshal(header)
	if err != nil {
		return "", err
	}

	claimsJSON, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}

	// Encode header and claims
	headerB64 := base64.RawURLEncoding.EncodeToString(headerJSON)
	claimsB64 := base64.RawURLEncoding.EncodeToString(claimsJSON)

	// Create signature
	message := headerB64 + "." + claimsB64
	signature := s.sign([]byte(message))
	signatureB64 := base64.RawURLEncoding.EncodeToString(signature)

	return message + "." + signatureB64, nil
}

// ValidateToken validates a JWT token and returns the claims
func (s *AuthService) ValidateToken(tokenString string) (*TokenClaims, error) {
	parts := strings.Split(tokenString, ".")
	if len(parts) != 3 {
		return nil, ErrInvalidToken
	}

	// Verify signature
	message := parts[0] + "." + parts[1]
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return nil, ErrInvalidToken
	}

	expectedSig := s.sign([]byte(message))
	if !hmac.Equal(signature, expectedSig) {
		return nil, ErrInvalidSignature
	}

	// Decode claims
	claimsJSON, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, ErrInvalidToken
	}

	var claims TokenClaims
	if err := json.Unmarshal(claimsJSON, &claims); err != nil {
		return nil, ErrInvalidToken
	}

	// Check expiration
	if time.Now().Unix() > claims.ExpiresAt {
		return nil, ErrTokenExpired
	}

	return &claims, nil
}

// GetUserByID retrieves a user by ID
func (s *AuthService) GetUserByID(id string) (*model.User, error) {
	return s.userRepo.GetByID(id)
}

// sign creates an HMAC-SHA256 signature
func (s *AuthService) sign(message []byte) []byte {
	h := hmac.New(sha256.New, s.jwtSecret)
	h.Write(message)
	return h.Sum(nil)
}

// generateState generates a random state for OAuth
func generateState() string {
	b := make([]byte, 16)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}
