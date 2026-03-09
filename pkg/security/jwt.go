package security

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

/*
================================================================================
JWT IMPLEMENTATION WITH RSA-256 (MED-SPEC COMPLIANT)
================================================================================

This module implements JWT authentication using RSASSA-PKCS1-v1_5 with SHA-256
(RS256) as required for medical applications.

SECURITY REQUIREMENTS:
----------------------
1. Private Key: Minimum 2048 bits (4096 recommended)
2. Key Storage: HSM or secure key management system
3. Token Expiry:
   - Access Token: 15 minutes (short-lived for security)
   - Refresh Token: 7 days (for session continuity)
4. Token Revocation: Supported via blacklist in Redis/PostgreSQL

JWT HEADER:
-----------
{
  "alg": "RS256",
  "typ": "JWT",
  "kid": "key-identifier"
}

JWT PAYLOAD (Claims):
---------------------
{
  "sub": "user-uuid",           // Subject (user ID)
  "name": "Full Name",          // Full name
  "email": "user@example.com",  // Email
  "role": "analyst",            // Role-based access control
  "iat": 1516239022,            // Issued At
  "exp": 1516242622,            // Expiration Time
  "iss": "nephro-detect",       // Issuer
  "aud": "medical-staff",       // Audience
  "jti": "unique-token-id"      // JWT ID (for revocation)
}

SIGNATURE:
----------
HMACSHA256(
  base64UrlEncode(header) + "." + base64UrlEncode(payload),
  private_key
)

================================================================================
*/

var (
	ErrInvalidToken     = errors.New("invalid token")
	ErrExpiredToken     = errors.New("token has expired")
	ErrInvalidSignature = errors.New("invalid signature")
	ErrInvalidClaims    = errors.New("invalid claims")
)

// TokenTypes defines standard token type constants
const (
	TokenTypeAccess  = "access"
	TokenTypeRefresh = "refresh"
)

// Standard token expiry durations
const (
	AccessTokenExpiry  = 15 * time.Minute
	RefreshTokenExpiry = 7 * 24 * time.Hour
)

// JWTIssuer is the standard issuer claim for nephro-detect
const JWTIssuer = "nephro-detect"

// JWTAudience is the standard audience claim
const JWTAudience = "medical-staff"

// Claims represents JWT claims
type Claims struct {
	Sub       string `json:"sub"`        // Subject (user ID)
	Name      string `json:"name"`       // Full name
	Email     string `json:"email"`      // Email address
	Role      string `json:"role"`       // User role
	IssuedAt  int64  `json:"iat"`        // Issued at (Unix timestamp)
	ExpiresAt int64  `json:"exp"`        // Expiration time (Unix timestamp)
	Issuer    string `json:"iss"`        // Issuer
	Audience  string `json:"aud"`        // Audience
	TokenID   string `json:"jti"`        // JWT ID (unique token identifier)
	TokenType string `json:"token_type"` // Token type (access/refresh)
}

// JWT represents a complete JWT token
type JWT struct {
	Header    Header
	Claims    Claims
	Signature string
}

// Header represents the JWT header
type Header struct {
	Algorithm string `json:"alg"`
	Type      string `json:"typ"`
	KeyID     string `json:"kid,omitempty"`
}

// JWTManager handles JWT creation and validation
type JWTManager struct {
	privateKey *rsa.PrivateKey
	publicKey  *rsa.PublicKey
	keyID      string
}

// NewJWTManager creates a new JWT manager with the given RSA private key
func NewJWTManager(privateKey *rsa.PrivateKey, keyID string) *JWTManager {
	return &JWTManager{
		privateKey: privateKey,
		publicKey:  &privateKey.PublicKey,
		keyID:      keyID,
	}
}

// NewJWTManagerWithKeys creates a JWT manager with both private and public keys
func NewJWTManagerWithKeys(privateKey *rsa.PrivateKey, publicKey *rsa.PublicKey, keyID string) *JWTManager {
	return &JWTManager{
		privateKey: privateKey,
		publicKey:  publicKey,
		keyID:      keyID,
	}
}

// GenerateAccessToken creates a new access token for a user
func (m *JWTManager) GenerateAccessToken(userID, name, email, role string) (string, error) {
	claims := Claims{
		Sub:       userID,
		Name:      name,
		Email:     email,
		Role:      role,
		IssuedAt:  time.Now().Unix(),
		ExpiresAt: time.Now().Add(AccessTokenExpiry).Unix(),
		Issuer:    JWTIssuer,
		Audience:  JWTAudience,
		TokenID:   uuid.New().String(),
		TokenType: TokenTypeAccess,
	}

	return m.createToken(claims)
}

// GenerateRefreshToken creates a new refresh token for a user
func (m *JWTManager) GenerateRefreshToken(userID string) (string, error) {
	claims := Claims{
		Sub:       userID,
		IssuedAt:  time.Now().Unix(),
		ExpiresAt: time.Now().Add(RefreshTokenExpiry).Unix(),
		Issuer:    JWTIssuer,
		Audience:  JWTAudience,
		TokenID:   uuid.New().String(),
		TokenType: TokenTypeRefresh,
	}

	return m.createToken(claims)
}

// createToken creates a signed JWT token from claims
func (m *JWTManager) createToken(claims Claims) (string, error) {
	// Create header
	header := Header{
		Algorithm: "RS256",
		Type:      "JWT",
		KeyID:     m.keyID,
	}

	// Encode header and claims
	headerEncoded, err := base64URLEncode(header)
	if err != nil {
		return "", fmt.Errorf("failed to encode header: %w", err)
	}

	claimsEncoded, err := base64URLEncode(claims)
	if err != nil {
		return "", fmt.Errorf("failed to encode claims: %w", err)
	}

	// Create signature input
	signatureInput := headerEncoded + "." + claimsEncoded

	// Sign with RSA private key
	signature, err := m.signRS256([]byte(signatureInput))
	if err != nil {
		return "", fmt.Errorf("failed to sign token: %w", err)
	}

	signatureEncoded := base64.RawURLEncoding.EncodeToString(signature)

	// Return complete JWT
	return signatureInput + "." + signatureEncoded, nil
}

// ValidateToken validates a JWT token and returns the claims
func (m *JWTManager) ValidateToken(tokenString string) (*Claims, error) {
	// Split token into parts
	parts := splitToken(tokenString)
	if len(parts) != 3 {
		return nil, ErrInvalidToken
	}

	headerEncoded := parts[0]
	claimsEncoded := parts[1]
	signatureEncoded := parts[2]

	// Verify signature
	signatureInput := headerEncoded + "." + claimsEncoded
	signature, err := base64.RawURLEncoding.DecodeString(signatureEncoded)
	if err != nil {
		return nil, ErrInvalidSignature
	}

	if err := m.verifyRS256([]byte(signatureInput), signature); err != nil {
		return nil, ErrInvalidSignature
	}

	// Decode and validate claims
	var claims Claims
	if err := base64URLDecode(claimsEncoded, &claims); err != nil {
		return nil, ErrInvalidClaims
	}

	// Check expiration
	if time.Now().Unix() > claims.ExpiresAt {
		return nil, ErrExpiredToken
	}

	// Validate issuer
	if claims.Issuer != JWTIssuer {
		return nil, ErrInvalidClaims
	}

	// Validate audience
	if claims.Audience != JWTAudience {
		return nil, ErrInvalidClaims
	}

	return &claims, nil
}

// signRS256 signs data using RSA private key with SHA-256
func (m *JWTManager) signRS256(data []byte) ([]byte, error) {
	hash := sha256.Sum256(data)

	signature, err := rsa.SignPKCS1v15(rand.Reader, m.privateKey, crypto.SHA256, hash[:])
	if err != nil {
		return nil, fmt.Errorf("signing failed: %w", err)
	}

	return signature, nil
}

// verifyRS256 verifies RSA signature using public key
func (m *JWTManager) verifyRS256(data, signature []byte) error {
	hash := sha256.Sum256(data)

	err := rsa.VerifyPKCS1v15(m.publicKey, crypto.SHA256, hash[:], signature)
	if err != nil {
		return ErrInvalidSignature
	}

	return nil
}

// GetPublicKey returns the public key (for distribution to clients)
func (m *JWTManager) GetPublicKey() *rsa.PublicKey {
	return m.publicKey
}

// GetPublicKeyPEM returns the public key in PEM format
func (m *JWTManager) GetPublicKeyPEM() (string, error) {
	pubBytes, err := x509.MarshalPKIXPublicKey(m.publicKey)
	if err != nil {
		return "", err
	}

	pemBlock := &pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: pubBytes,
	}

	pemBytes := pem.EncodeToMemory(pemBlock)
	return string(pemBytes), nil
}

// Helper functions

func base64URLEncode(obj interface{}) (string, error) {
	jsonBytes, err := json.Marshal(obj)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(jsonBytes), nil
}

func base64URLDecode(encoded string, obj interface{}) error {
	jsonBytes, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return err
	}
	return json.Unmarshal(jsonBytes, obj)
}

func splitToken(token string) []string {
	result := make([]string, 0, 3)
	start := 0
	for i := 0; i < len(token) && len(result) < 3; i++ {
		if token[i] == '.' {
			result = append(result, token[start:i])
			start = i + 1
		}
	}
	result = append(result, token[start:])
	return result
}

// Key Management Functions

// GenerateRSAKeyPair generates a new RSA key pair
func GenerateRSAKeyPair(keySize int) (*rsa.PrivateKey, *rsa.PublicKey, error) {
	if keySize < 2048 {
		return nil, nil, errors.New("key size must be at least 2048 bits for medical use")
	}

	privateKey, err := rsa.GenerateKey(rand.Reader, keySize)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to generate RSA key: %w", err)
	}

	return privateKey, &privateKey.PublicKey, nil
}

// PrivateKeyToPEM converts RSA private key to PEM format
func PrivateKeyToPEM(privateKey *rsa.PrivateKey) (string, error) {
	privBytes := x509.MarshalPKCS1PrivateKey(privateKey)

	pemBlock := &pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: privBytes,
	}

	pemBytes := pem.EncodeToMemory(pemBlock)
	return string(pemBytes), nil
}

// PEMToPrivateKey converts PEM format to RSA private key
func PEMToPrivateKey(pemStr string) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(pemStr))
	if block == nil {
		return nil, errors.New("failed to decode PEM block")
	}

	privateKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse private key: %w", err)
	}

	return privateKey, nil
}

// PEMToPublicKey converts PEM format to RSA public key
func PEMToPublicKey(pemStr string) (*rsa.PublicKey, error) {
	block, _ := pem.Decode([]byte(pemStr))
	if block == nil {
		return nil, errors.New("failed to decode PEM block")
	}

	pubInterface, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse public key: %w", err)
	}

	publicKey, ok := pubInterface.(*rsa.PublicKey)
	if !ok {
		return nil, errors.New("not an RSA public key")
	}

	return publicKey, nil
}

// TokenInfo holds decoded token information
type TokenInfo struct {
	UserID    string
	Name      string
	Email     string
	Role      string
	TokenType string
	ExpiresAt time.Time
	IsValid   bool
}

// ExtractTokenInfo extracts user information from a valid token
func ExtractTokenInfo(claims *Claims) *TokenInfo {
	return &TokenInfo{
		UserID:    claims.Sub,
		Name:      claims.Name,
		Email:     claims.Email,
		Role:      claims.Role,
		TokenType: claims.TokenType,
		ExpiresAt: time.Unix(claims.ExpiresAt, 0),
		IsValid:   true,
	}
}
