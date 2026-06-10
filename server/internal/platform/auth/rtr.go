package auth

import (
	"crypto/rand"
	"encoding/hex"
	"sync"
	"time"
)

// RefreshTokenStore is an in-memory store for refresh tokens.
// In production, this would be backed by PostgreSQL.
type RefreshTokenStore struct {
	mu      sync.RWMutex
	tokens  map[string]*StoredRefreshToken
}

// StoredRefreshToken represents a stored refresh token.
type StoredRefreshToken struct {
	Jti       string
	UserID    string
	ClinicID  string
	ExpiresAt time.Time
	RevokedAt *time.Time
	CreatedAt time.Time
}

// NewRefreshTokenStore creates a new refresh token store.
func NewRefreshTokenStore() *RefreshTokenStore {
	return &RefreshTokenStore{
		tokens: make(map[string]*StoredRefreshToken),
	}
}

// Store saves a refresh token.
func (s *RefreshTokenStore) Store(jti, userID, clinicID string, expiresAt time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tokens[jti] = &StoredRefreshToken{
		Jti:       jti,
		UserID:    userID,
		ClinicID:  clinicID,
		ExpiresAt: expiresAt,
		CreatedAt: time.Now(),
	}
}

// IsValid checks if a refresh token is valid (exists and not revoked).
func (s *RefreshTokenStore) IsValid(jti string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	token, ok := s.tokens[jti]
	if !ok {
		return false
	}
	if token.RevokedAt != nil {
		return false
	}
	if time.Now().After(token.ExpiresAt) {
		return false
	}
	return true
}

// Revoke marks a refresh token as revoked.
func (s *RefreshTokenStore) Revoke(jti string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if token, ok := s.tokens[jti]; ok {
		now := time.Now()
		token.RevokedAt = &now
	}
}

// RevokeAllForUser revokes all refresh tokens for a user.
func (s *RefreshTokenStore) RevokeAllForUser(userID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	for _, token := range s.tokens {
		if token.UserID == userID && token.RevokedAt == nil {
			token.RevokedAt = &now
		}
	}
}

// RefreshHandler implements the refresh token rotation (RTR) flow.
type RefreshHandler struct {
	svc    *JWEService
	store  *RefreshTokenStore
}

// NewRefreshHandler creates a new refresh handler.
func NewRefreshHandler(svc *JWEService, store *RefreshTokenStore) *RefreshHandler {
	return &RefreshHandler{
		svc:   svc,
		store: store,
	}
}

// Refresh rotates a refresh token: validates the old one, issues a new pair,
// and revokes the old refresh token.
func (h *RefreshHandler) Refresh(oldRefreshToken string) (*TokenPair, error) {
	// Validate the old refresh token
	claims, err := h.svc.ValidateToken(oldRefreshToken)
	if err != nil {
		return nil, err
	}

	// Check if the token was revoked
	if !h.store.IsValid(claims.Jti) {
		return nil, ErrTokenInvalid
	}

	// Revoke the old token (rotation)
	h.store.Revoke(claims.Jti)

	// Generate new token pair
	baseClaims := JWTClaims{
		Sub:              claims.Sub,
		ClinicID:         claims.ClinicID,
		BranchID:         claims.BranchID,
		Role:             claims.Role,
		Permissions:      claims.Permissions,
		TenantPlan:       claims.TenantPlan,
		SessionID:        claims.SessionID,
		AgentPermissions: claims.AgentPermissions,
	}

	pair, err := h.svc.GenerateTokenPair(baseClaims)
	if err != nil {
		return nil, err
	}

	// Store the new refresh token
	refreshClaims, err := h.svc.ValidateToken(pair.RefreshToken)
	if err == nil && refreshClaims != nil {
		h.store.Store(refreshClaims.Jti, claims.Sub, claims.ClinicID, time.Unix(refreshClaims.Exp, 0))
	}

	return pair, nil
}

// GenerateSessionID creates a cryptographically random session ID.
func GenerateSessionID() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
