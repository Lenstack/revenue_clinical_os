package auth

import (
	"testing"
	"time"
)

func TestRefreshTokenStore_StoreAndValidate(t *testing.T) {
	store := NewRefreshTokenStore()

	store.Store("jti-1", "user-123", "clinic-456", time.Now().Add(24*time.Hour))

	if !store.IsValid("jti-1") {
		t.Error("Expected jti-1 to be valid")
	}
}

func TestRefreshTokenStore_InvalidJTI(t *testing.T) {
	store := NewRefreshTokenStore()

	if store.IsValid("nonexistent-jti") {
		t.Error("Expected nonexistent JTI to be invalid")
	}
}

func TestRefreshTokenStore_Revoked(t *testing.T) {
	store := NewRefreshTokenStore()

	store.Store("jti-1", "user-123", "clinic-456", time.Now().Add(24*time.Hour))
	store.Revoke("jti-1")

	if store.IsValid("jti-1") {
		t.Error("Expected revoked JTI to be invalid")
	}
}

func TestRefreshTokenStore_Expired(t *testing.T) {
	store := NewRefreshTokenStore()

	store.Store("jti-1", "user-123", "clinic-456", time.Now().Add(-1*time.Hour))

	if store.IsValid("jti-1") {
		t.Error("Expected expired JTI to be invalid")
	}
}

func TestRefreshTokenStore_RevokeAllForUser(t *testing.T) {
	store := NewRefreshTokenStore()

	store.Store("jti-1", "user-123", "clinic-456", time.Now().Add(24*time.Hour))
	store.Store("jti-2", "user-123", "clinic-456", time.Now().Add(24*time.Hour))
	store.Store("jti-3", "user-789", "clinic-456", time.Now().Add(24*time.Hour))

	store.RevokeAllForUser("user-123")

	if store.IsValid("jti-1") {
		t.Error("jti-1 should be revoked")
	}
	if store.IsValid("jti-2") {
		t.Error("jti-2 should be revoked")
	}
	if !store.IsValid("jti-3") {
		t.Error("jti-3 should still be valid (different user)")
	}
}

func TestRefreshHandler_Rotation(t *testing.T) {
	svc, err := NewJWEService(testConfig())
	if err != nil {
		t.Fatalf("NewJWEService() error = %v", err)
	}

	store := NewRefreshTokenStore()
	handler := NewRefreshHandler(svc, store)

	// Generate initial token pair
	baseClaims := testClaims()
	pair, err := svc.GenerateTokenPair(baseClaims)
	if err != nil {
		t.Fatalf("GenerateTokenPair() error = %v", err)
	}

	// Store the refresh token
	refreshClaims, err := svc.ValidateToken(pair.RefreshToken)
	if err != nil {
		t.Fatalf("ValidateToken(refresh) error = %v", err)
	}
	store.Store(refreshClaims.Jti, baseClaims.Sub, baseClaims.ClinicID, time.Unix(refreshClaims.Exp, 0))

	// Rotate the refresh token
	newPair, err := handler.Refresh(pair.RefreshToken)
	if err != nil {
		t.Fatalf("Refresh() error = %v", err)
	}

	if newPair.AccessToken == "" {
		t.Error("New access token is empty")
	}
	if newPair.RefreshToken == "" {
		t.Error("New refresh token is empty")
	}

	// Old refresh token should be revoked
	if store.IsValid(refreshClaims.Jti) {
		t.Error("Old refresh token should be revoked after rotation")
	}

	// New refresh token should be valid
	newRefreshClaims, err := svc.ValidateToken(newPair.RefreshToken)
	if err != nil {
		t.Fatalf("ValidateToken(new refresh) error = %v", err)
	}
	if !store.IsValid(newRefreshClaims.Jti) {
		t.Error("New refresh token should be valid")
	}
}

func TestRefreshHandler_InvalidToken(t *testing.T) {
	svc, err := NewJWEService(testConfig())
	if err != nil {
		t.Fatalf("NewJWEService() error = %v", err)
	}

	store := NewRefreshTokenStore()
	handler := NewRefreshHandler(svc, store)

	_, err = handler.Refresh("invalid-token")
	if err == nil {
		t.Error("Expected error for invalid refresh token")
	}
}

func TestRefreshHandler_RevokedToken(t *testing.T) {
	svc, err := NewJWEService(testConfig())
	if err != nil {
		t.Fatalf("NewJWEService() error = %v", err)
	}

	store := NewRefreshTokenStore()
	handler := NewRefreshHandler(svc, store)

	// Generate and store a token
	pair, err := svc.GenerateTokenPair(testClaims())
	if err != nil {
		t.Fatalf("GenerateTokenPair() error = %v", err)
	}

	refreshClaims, err := svc.ValidateToken(pair.RefreshToken)
	if err != nil {
		t.Fatalf("ValidateToken() error = %v", err)
	}
	store.Store(refreshClaims.Jti, "user-123", "clinic-456", time.Unix(refreshClaims.Exp, 0))

	// Revoke before refresh
	store.Revoke(refreshClaims.Jti)

	_, err = handler.Refresh(pair.RefreshToken)
	if err == nil {
		t.Error("Expected error for revoked token")
	}
}
