package auth

import (
	"testing"
	"time"

	"github.com/Lenstack/revenue_clinical_os/internal/platform/config"
)

func testConfig() *config.Config {
	return &config.Config{
		App: config.AppConfig{Env: "dev", Name: "DentalOS", Port: 3000},
		Auth: config.AuthConfig{
			AccessTokenTTL:  15 * time.Minute,
			RefreshTokenTTL: 720 * time.Hour,
			CookieDomain:    "localhost",
			CookieSecure:    false,
		},
	}
}

func testClaims() JWTClaims {
	return JWTClaims{
		Sub:         "user-123",
		ClinicID:    "clinic-456",
		Role:        "CLINIC_ADMIN",
		Permissions: []string{"appointment:*", "patient:*"},
		TenantPlan:  "PRO",
		SessionID:   "session-789",
	}
}

func TestJWEService_GenerateAndValidateAccessToken(t *testing.T) {
	svc, err := NewJWEService(testConfig())
	if err != nil {
		t.Fatalf("NewJWEService() error = %v", err)
	}

	claims := testClaims()
	token, err := svc.GenerateAccessToken(claims)
	if err != nil {
		t.Fatalf("GenerateAccessToken() error = %v", err)
	}

	if token == "" {
		t.Fatal("GenerateAccessToken() returned empty token")
	}

	// Validate the token
	parsed, err := svc.ValidateToken(token)
	if err != nil {
		t.Fatalf("ValidateToken() error = %v", err)
	}

	if parsed.Sub != claims.Sub {
		t.Errorf("Sub = %q, want %q", parsed.Sub, claims.Sub)
	}
	if parsed.ClinicID != claims.ClinicID {
		t.Errorf("ClinicID = %q, want %q", parsed.ClinicID, claims.ClinicID)
	}
	if parsed.Role != claims.Role {
		t.Errorf("Role = %q, want %q", parsed.Role, claims.Role)
	}
	if len(parsed.Permissions) != len(claims.Permissions) {
		t.Errorf("Permissions length = %d, want %d", len(parsed.Permissions), len(claims.Permissions))
	}
	if parsed.TenantPlan != claims.TenantPlan {
		t.Errorf("TenantPlan = %q, want %q", parsed.TenantPlan, claims.TenantPlan)
	}
}

func TestJWEService_GenerateAndValidateRefreshToken(t *testing.T) {
	svc, err := NewJWEService(testConfig())
	if err != nil {
		t.Fatalf("NewJWEService() error = %v", err)
	}

	claims := testClaims()
	token, err := svc.GenerateRefreshToken(claims)
	if err != nil {
		t.Fatalf("GenerateRefreshToken() error = %v", err)
	}

	parsed, err := svc.ValidateToken(token)
	if err != nil {
		t.Fatalf("ValidateToken() error = %v", err)
	}

	if parsed.Sub != claims.Sub {
		t.Errorf("Sub = %q, want %q", parsed.Sub, claims.Sub)
	}
}

func TestJWEService_TokenPair(t *testing.T) {
	svc, err := NewJWEService(testConfig())
	if err != nil {
		t.Fatalf("NewJWEService() error = %v", err)
	}

	pair, err := svc.GenerateTokenPair(testClaims())
	if err != nil {
		t.Fatalf("GenerateTokenPair() error = %v", err)
	}

	if pair.AccessToken == "" {
		t.Error("AccessToken is empty")
	}
	if pair.RefreshToken == "" {
		t.Error("RefreshToken is empty")
	}
	if pair.ExpiresIn <= 0 {
		t.Errorf("ExpiresIn = %d, want > 0", pair.ExpiresIn)
	}

	// Both tokens should be validatable
	accessClaims, err := svc.ValidateToken(pair.AccessToken)
	if err != nil {
		t.Errorf("ValidateToken(access) error = %v", err)
	}
	if accessClaims == nil {
		t.Error("accessClaims is nil")
	}

	refreshClaims, err := svc.ValidateToken(pair.RefreshToken)
	if err != nil {
		t.Errorf("ValidateToken(refresh) error = %v", err)
	}
	if refreshClaims == nil {
		t.Error("refreshClaims is nil")
	}
}

func TestJWEService_ExpiredToken(t *testing.T) {
	cfg := testConfig()
	cfg.Auth.AccessTokenTTL = -1 * time.Minute // Already expired

	svc, err := NewJWEService(cfg)
	if err != nil {
		t.Fatalf("NewJWEService() error = %v", err)
	}

	token, err := svc.GenerateAccessToken(testClaims())
	if err != nil {
		t.Fatalf("GenerateAccessToken() error = %v", err)
	}

	_, err = svc.ValidateToken(token)
	if err == nil {
		t.Error("Expected error for expired token, got nil")
	}
}

func TestJWEService_InvalidToken(t *testing.T) {
	svc, err := NewJWEService(testConfig())
	if err != nil {
		t.Fatalf("NewJWEService() error = %v", err)
	}

	_, err = svc.ValidateToken("invalid-token-here")
	if err == nil {
		t.Error("Expected error for invalid token, got nil")
	}
}

func TestJWEService_EmptyToken(t *testing.T) {
	svc, err := NewJWEService(testConfig())
	if err != nil {
		t.Fatalf("NewJWEService() error = %v", err)
	}

	_, err = svc.ValidateToken("")
	if err == nil {
		t.Error("Expected error for empty token, got nil")
	}
}

func TestJWEService_MultipleAccessTokens(t *testing.T) {
	svc, err := NewJWEService(testConfig())
	if err != nil {
		t.Fatalf("NewJWEService() error = %v", err)
	}

	// Generate two tokens and verify they have different JTIs
	claims1 := testClaims()
	claims2 := testClaims()
	claims2.Sub = "user-456"

	token1, err := svc.GenerateAccessToken(claims1)
	if err != nil {
		t.Fatalf("GenerateAccessToken() error = %v", err)
	}
	token2, err := svc.GenerateAccessToken(claims2)
	if err != nil {
		t.Fatalf("GenerateAccessToken() error = %v", err)
	}

	parsed1, _ := svc.ValidateToken(token1)
	parsed2, _ := svc.ValidateToken(token2)

	if parsed1.Jti == parsed2.Jti {
		t.Error("Two tokens should have different JTIs")
	}
}

func TestJWTClaims_IsExpired(t *testing.T) {
	claims := JWTClaims{
		Exp: time.Now().Add(-1 * time.Hour).Unix(),
	}
	if !claims.IsExpired() {
		t.Error("Expected claims to be expired")
	}

	claims.Exp = time.Now().Add(1 * time.Hour).Unix()
	if claims.IsExpired() {
		t.Error("Expected claims to not be expired")
	}
}

func TestJWTClaims_HasPermission(t *testing.T) {
	claims := JWTClaims{
		Permissions: []string{"appointment:*", "patient:read"},
	}

	if !claims.HasPermission("appointment:*") {
		t.Error("Should have appointment:* permission")
	}
	if !claims.HasPermission("patient:read") {
		t.Error("Should have patient:read permission")
	}
	if claims.HasPermission("patient:write") {
		t.Error("Should not have patient:write permission")
	}
}

func TestJWTClaims_HasPermissionWildcard(t *testing.T) {
	claims := JWTClaims{
		Permissions: []string{"*:*"},
	}

	if !claims.HasPermission("anything:allowed") {
		t.Error("Wildcard *:* should allow all permissions")
	}
}

func TestJWTClaims_HasAgentPermission(t *testing.T) {
	claims := JWTClaims{
		AgentPermissions: []string{"appointment:read", "patient:*"},
	}

	if !claims.HasAgentPermission("appointment:read") {
		t.Error("Should have appointment:read permission")
	}
	if !claims.HasAgentPermission("patient:*") {
		t.Error("Should have patient:* permission (exact match)")
	}
	if claims.HasAgentPermission("billing:write") {
		t.Error("Should not have billing:write permission")
	}
}

func TestJWTClaims_HasAgentPermissionWildcard(t *testing.T) {
	claims := JWTClaims{
		AgentPermissions: []string{"*:*"},
	}

	if !claims.HasAgentPermission("any:perm") {
		t.Error("Wildcard *:* should allow all agent permissions")
	}
}

func TestJWTClaims_NotYetValid(t *testing.T) {
	claims := JWTClaims{
		Iat: time.Now().Add(1 * time.Hour).Unix(),
		Exp: time.Now().Add(2 * time.Hour).Unix(),
	}
	err := claims.Valid()
	if err == nil {
		t.Error("Expected error for token not yet valid")
	}
}

func TestGenerateAccessToken_NilSigningKey(t *testing.T) {
	svc, err := NewJWEService(testConfig())
	if err != nil {
		t.Fatalf("NewJWEService() error = %v", err)
	}

	// Nil the signing key to test error path
	svc.signingKey = nil

	_, err = svc.GenerateAccessToken(testClaims())
	if err == nil {
		t.Error("Expected error when signing key is nil")
	}
}

func TestGenerateRefreshToken_NilSigningKey(t *testing.T) {
	svc, err := NewJWEService(testConfig())
	if err != nil {
		t.Fatalf("NewJWEService() error = %v", err)
	}

	svc.signingKey = nil

	_, err = svc.GenerateRefreshToken(testClaims())
	if err == nil {
		t.Error("Expected error when signing key is nil")
	}
}

func TestGenerateTokenPair_NilKeys(t *testing.T) {
	svc, err := NewJWEService(testConfig())
	if err != nil {
		t.Fatalf("NewJWEService() error = %v", err)
	}

	// Nil both keys
	svc.signingKey = nil
	svc.publicKey = nil

	_, err = svc.GenerateTokenPair(testClaims())
	if err == nil {
		t.Error("Expected error when keys are nil")
	}
}

func TestGenerateSessionID(t *testing.T) {
	id1 := GenerateSessionID()
	id2 := GenerateSessionID()

	if id1 == "" {
		t.Error("GenerateSessionID() returned empty string")
	}
	if len(id1) != 64 { // 32 bytes = 64 hex chars
		t.Errorf("GenerateSessionID() length = %d, want 64", len(id1))
	}
	if id1 == id2 {
		t.Error("Two session IDs should be different")
	}
}

func TestValidateToken_EmptyString(t *testing.T) {
	svc, err := NewJWEService(testConfig())
	if err != nil {
		t.Fatalf("NewJWEService() error = %v", err)
	}

	_, err = svc.ValidateToken("")
	if err == nil {
		t.Error("Expected error for empty token")
	}
	if err != ErrTokenMissing {
		t.Errorf("Expected ErrTokenMissing, got %v", err)
	}
}

func TestNewJWEService_DevModeWithKeyPaths(t *testing.T) {
	cfg := testConfig()
	cfg.App.Env = "dev"
	cfg.Auth.PrivateKeyPath = ""
	cfg.Auth.PublicKeyPath = ""

	svc, err := NewJWEService(cfg)
	if err != nil {
		t.Fatalf("NewJWEService() with dev mode and no key paths error = %v", err)
	}
	if svc.privateKey == nil {
		t.Error("privateKey should not be nil")
	}
	if svc.signingKey == nil {
		t.Error("signingKey should not be nil")
	}
}

func TestNewJWEService_NonDevLoadFailsWithBadPath(t *testing.T) {
	cfg := testConfig()
	cfg.App.Env = "staging"
	cfg.Auth.PrivateKeyPath = "/nonexistent/path/private.pem"

	_, err := NewJWEService(cfg)
	if err == nil {
		t.Error("Expected error for non-dev mode with bad key path")
	}
}

func TestValidateToken_NonJWEString(t *testing.T) {
	svc, err := NewJWEService(testConfig())
	if err != nil {
		t.Fatalf("NewJWEService() error = %v", err)
	}

	_, err = svc.ValidateToken("not-a-jwe-token")
	if err == nil {
		t.Error("Expected error for non-JWE string")
	}
}

func TestJWEService_NonDevSuccessPath(t *testing.T) {
	// Test the non-dev key loading path: generate keys in dev, then load them in staging
	tmpPriv := t.TempDir() + "/private.pem"
	tmpPub := t.TempDir() + "/public.pem"

	// First, generate keys in dev mode with paths set so they get saved
	devCfg := testConfig()
	devCfg.App.Env = "dev"
	devCfg.Auth.PrivateKeyPath = tmpPriv
	devCfg.Auth.PublicKeyPath = tmpPub

	devSvc, err := NewJWEService(devCfg)
	if err != nil {
		t.Fatalf("NewJWEService() dev error = %v", err)
	}
	if devSvc == nil {
		t.Fatal("devSvc is nil")
	}

	// Now try loading those keys in staging mode
	stagingCfg := testConfig()
	stagingCfg.App.Env = "staging"
	stagingCfg.Auth.PrivateKeyPath = tmpPriv
	stagingCfg.Auth.PublicKeyPath = tmpPub

	stagingSvc, err := NewJWEService(stagingCfg)
	if err != nil {
		t.Fatalf("NewJWEService() staging error = %v", err)
	}
	if stagingSvc.privateKey == nil {
		t.Error("privateKey should be loaded from file")
	}
	if stagingSvc.signingKey == nil {
		t.Error("signingKey should be generated")
	}

	// Verify the staging service can generate and validate tokens
	token, err := stagingSvc.GenerateAccessToken(testClaims())
	if err != nil {
		t.Fatalf("GenerateAccessToken() error = %v", err)
	}
	parsed, err := stagingSvc.ValidateToken(token)
	if err != nil {
		t.Fatalf("ValidateToken() error = %v", err)
	}
	if parsed.Sub != "user-123" {
		t.Errorf("Sub = %q, want 'user-123'", parsed.Sub)
	}
}

func TestJWEService_NonDevWithPKCS1Key(t *testing.T) {
	// Generate a key in dev, save as PKCS1, then load in staging
	tmpPriv := t.TempDir() + "/private.pem"
	tmpPub := t.TempDir() + "/public.pem"

	devCfg := testConfig()
	devCfg.App.Env = "dev"
	devCfg.Auth.PrivateKeyPath = tmpPriv
	devCfg.Auth.PublicKeyPath = tmpPub

	_, err := NewJWEService(devCfg)
	if err != nil {
		t.Fatalf("NewJWEService() dev error = %v", err)
	}

	// Load in staging
	stagingCfg := testConfig()
	stagingCfg.App.Env = "staging"
	stagingCfg.Auth.PrivateKeyPath = tmpPriv
	stagingCfg.Auth.PublicKeyPath = tmpPub

	stagingSvc, err := NewJWEService(stagingCfg)
	if err != nil {
		t.Fatalf("NewJWEService() staging error = %v", err)
	}

	// Generate and validate tokens
	claims := testClaims()
	token, err := stagingSvc.GenerateAccessToken(claims)
	if err != nil {
		t.Fatalf("GenerateAccessToken() error = %v", err)
	}
	parsed, err := stagingSvc.ValidateToken(token)
	if err != nil {
		t.Fatalf("ValidateToken() error = %v", err)
	}
	if parsed.Sub != claims.Sub {
		t.Errorf("Sub = %q, want %q", parsed.Sub, claims.Sub)
	}
}
