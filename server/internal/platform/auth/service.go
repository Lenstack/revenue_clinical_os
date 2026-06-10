package auth

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/google/uuid"

	"github.com/Lenstack/revenue_clinical_os/internal/platform/config"
)

var (
	ErrTokenExpired      = errors.New("token has expired")
	ErrTokenNotYetValid  = errors.New("token is not yet valid")
	ErrTokenInvalid      = errors.New("token is invalid")
	ErrTokenMissing      = errors.New("token is missing")
	ErrKeyLoadFailed     = errors.New("failed to load key")
	ErrKeyGenerationFail = errors.New("failed to generate key pair")
)

// JWEService handles JWE encryption/decryption and token management.
type JWEService struct {
	privateKey    *rsa.PrivateKey
	publicKey     *rsa.PublicKey
	signingKey    *ecdsa.PrivateKey
	verifyKey     *ecdsa.PublicKey
	accessTTL     time.Duration
	refreshTTL    time.Duration
	cookieDomain  string
	cookieSecure  bool
	issuer        string
}

// TokenPair represents an access and refresh token pair.
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"`
}

// NewJWEService creates a new JWE service, loading keys from the configured paths.
func NewJWEService(cfg *config.Config) (*JWEService, error) {
	svc := &JWEService{
		accessTTL:    cfg.Auth.AccessTokenTTL,
		refreshTTL:   cfg.Auth.RefreshTokenTTL,
		cookieDomain: cfg.Auth.CookieDomain,
		cookieSecure: cfg.Auth.CookieSecure,
		issuer:       "dentalos",
	}

	// Load or auto-generate keys
	if err := svc.loadOrGenerateKeys(cfg); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrKeyLoadFailed, err)
	}

	return svc, nil
}

func (s *JWEService) loadOrGenerateKeys(cfg *config.Config) error {
	// Try loading RSA keys for encryption
	if cfg.App.Env == "dev" || cfg.App.Env == "development" {
		// Auto-generate RSA key pair for dev
		privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			return fmt.Errorf("failed to generate RSA key: %w", err)
		}
		s.privateKey = privateKey
		s.publicKey = &privateKey.PublicKey

		// Auto-generate ECDSA key pair for signing
		ecdsaKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			return fmt.Errorf("failed to generate ECDSA key: %w", err)
		}
		s.signingKey = ecdsaKey
		s.verifyKey = &ecdsaKey.PublicKey

		// Save keys to files for dev
		if cfg.Auth.PrivateKeyPath != "" {
			_ = saveRSAPrivateKeyToPEM(privateKey, cfg.Auth.PrivateKeyPath)
		}
		if cfg.Auth.PublicKeyPath != "" {
			_ = saveRSAPublicKeyToPEM(&privateKey.PublicKey, cfg.Auth.PublicKeyPath)
		}
		return nil
	}

	// Load RSA private key
	privateKey, err := loadRSAPrivateKey(cfg.Auth.PrivateKeyPath)
	if err != nil {
		return fmt.Errorf("failed to load RSA private key: %w", err)
	}
	s.privateKey = privateKey
	s.publicKey = &privateKey.PublicKey

	// For signing, we use ECDSA. For now, derive from RSA key.
	// In production, separate signing keys would be used.
	ecdsaKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return fmt.Errorf("failed to generate ECDSA key: %w", err)
	}
	s.signingKey = ecdsaKey
	s.verifyKey = &ecdsaKey.PublicKey

	return nil
}

// GenerateAccessToken creates a new JWE access token.
func (s *JWEService) GenerateAccessToken(claims JWTClaims) (string, error) {
	now := time.Now()
	claims.Iss = s.issuer
	claims.Iat = now.Unix()
	claims.Exp = now.Add(s.accessTTL).Unix()
	claims.Jti = uuid.New().String()

	return s.encryptAndSign(claims)
}

// GenerateRefreshToken creates a new JWE refresh token.
func (s *JWEService) GenerateRefreshToken(claims JWTClaims) (string, error) {
	now := time.Now()
	claims.Iss = s.issuer
	claims.Iat = now.Unix()
	claims.Exp = now.Add(s.refreshTTL).Unix()
	claims.Jti = uuid.New().String()

	return s.encryptAndSign(claims)
}

// GenerateTokenPair creates both access and refresh tokens.
func (s *JWEService) GenerateTokenPair(baseClaims JWTClaims) (*TokenPair, error) {
	accessToken, err := s.GenerateAccessToken(baseClaims)
	if err != nil {
		return nil, fmt.Errorf("failed to generate access token: %w", err)
	}

	refreshToken, err := s.GenerateRefreshToken(baseClaims)
	if err != nil {
		return nil, fmt.Errorf("failed to generate refresh token: %w", err)
	}

	return &TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int64(s.accessTTL.Seconds()),
	}, nil
}

// ValidateToken decrypts a JWE token and validates the inner claims.
func (s *JWEService) ValidateToken(tokenString string) (*JWTClaims, error) {
	if tokenString == "" {
		return nil, ErrTokenMissing
	}

	// Parse the JWE
	jwe, err := jose.ParseEncrypted(tokenString, []jose.KeyAlgorithm{jose.RSA_OAEP}, []jose.ContentEncryption{jose.A256GCM})
	if err != nil {
		return nil, fmt.Errorf("%w: failed to parse JWE", ErrTokenInvalid)
	}

	// Decrypt
	decrypted, err := jwe.Decrypt(s.privateKey)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to decrypt JWE", ErrTokenInvalid)
	}

	// Parse the inner signed payload
	jws, err := jose.ParseSigned(string(decrypted), []jose.SignatureAlgorithm{jose.ES256})
	if err != nil {
		return nil, fmt.Errorf("%w: failed to parse inner JWS", ErrTokenInvalid)
	}

	// Verify signature
	payload, err := jws.Verify(s.verifyKey)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid signature", ErrTokenInvalid)
	}

	// Unmarshal claims
	var claims JWTClaims
	if err := claims.UnmarshalJSON(payload); err != nil {
		return nil, fmt.Errorf("%w: failed to unmarshal claims", ErrTokenInvalid)
	}

	// Validate claims
	if err := claims.Valid(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrTokenExpired, err)
	}

	return &claims, nil
}

// encryptAndSign creates a nested JWE/JWS: sign with ECDSA, then encrypt with RSA.
func (s *JWEService) encryptAndSign(claims JWTClaims) (string, error) {
	payload, err := claims.MarshalJSON()
	if err != nil {
		return "", fmt.Errorf("failed to marshal claims: %w", err)
	}

	// First: sign with ECDSA (inner JWS)
	signer, err := jose.NewSigner(
		jose.SigningKey{Algorithm: jose.ES256, Key: s.signingKey},
		(&jose.SignerOptions{}).WithType("JWT"),
	)
	if err != nil {
		return "", fmt.Errorf("failed to create signer: %w", err)
	}

	signed, err := signer.Sign(payload)
	if err != nil {
		return "", fmt.Errorf("failed to sign payload: %w", err)
	}

	signedSerialized, err := signed.CompactSerialize()
	if err != nil {
		return "", fmt.Errorf("failed to serialize signed payload: %w", err)
	}

	// Then: encrypt with RSA (outer JWE)
	encrypter, err := jose.NewEncrypter(
		jose.A256GCM,
		jose.Recipient{Algorithm: jose.RSA_OAEP, Key: s.publicKey},
		(&jose.EncrypterOptions{}).WithType("JWE"),
	)
	if err != nil {
		return "", fmt.Errorf("failed to create encrypter: %w", err)
	}

	encrypted, err := encrypter.Encrypt([]byte(signedSerialized))
	if err != nil {
		return "", fmt.Errorf("failed to encrypt payload: %w", err)
	}

	return encrypted.CompactSerialize()
}

// --- PEM key loading/saving ---

func loadRSAPrivateKey(path string) (*rsa.PrivateKey, error) {
	pemData, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read private key file: %w", err)
	}

	block, _ := pem.Decode(pemData)
	if block == nil {
		return nil, errors.New("no PEM data found")
	}

	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		// Try PKCS1
		key, err = x509.ParsePKCS1PrivateKey(block.Bytes)
		if err != nil {
			return nil, fmt.Errorf("failed to parse private key: %w", err)
		}
	}

	rsaKey, ok := key.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("key is not an RSA private key")
	}

	return rsaKey, nil
}

func saveRSAPrivateKeyToPEM(key *rsa.PrivateKey, path string) error {
	pemData := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(key),
	})
	return os.WriteFile(path, pemData, 0600)
}

func saveRSAPublicKeyToPEM(key *rsa.PublicKey, path string) error {
	pubBytes, err := x509.MarshalPKIXPublicKey(key)
	if err != nil {
		return err
	}
	pemData := pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: pubBytes,
	})
	return os.WriteFile(path, pemData, 0644)
}
