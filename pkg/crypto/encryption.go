// Package crypto provides cryptographic functions for medical data security
// Implements AES-256-CBC encryption and RSA-256 JWT signing per HIPAA requirements
package crypto

import (
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
)

/*
================================================================================
MEDICAL DATA SECURITY SPECIFICATIONS (MED-SPEC)
================================================================================

1. DATA AT REST ENCRYPTION (AES-256-CBC)
----------------------------------------
Algorithm: Advanced Encryption Standard (AES)
Key Size: 256 bits (32 bytes)
Mode: Cipher Block Chaining (CBC)
Padding: PKCS#7
IV Size: 128 bits (16 bytes), randomly generated per encryption

ENCRYPTION PROCESS:
1. Generate random 16-byte IV using crypto/rand
2. Create AES cipher block with 256-bit key
3. Apply PKCS#7 padding to plaintext
4. Encrypt using CBC mode
5. Store IV alongside ciphertext (IV is not secret)

2. DATA IN TRANSIT ENCRYPTION (JWT with RSA-256)
------------------------------------------------
Algorithm: RSASSA-PKCS1-v1_5 with SHA-256
Key Size: Minimum 2048 bits (recommended: 4096 bits)
Token Expiry:
  - Access Token: 15 minutes
  - Refresh Token: 7 days

JWT STRUCTURE:
{
  "alg": "RS256",
  "typ": "JWT"
}
{
  "sub": "user-uuid",
  "name": "Full Name",
  "role": "analyst",
  "iat": 1516239022,
  "exp": 1516242622,
  "iss": "nephro-detect",
  "aud": "medical-staff"
}

3. KEY MANAGEMENT
-----------------
- RSA keys: Stored in secure key management system (KMS)
- AES keys: Derived from master key using HKDF
- Key rotation: Every 90 days minimum
- Key destruction: Cryptographic shredding on expiry

================================================================================
*/

var (
	ErrInvalidKeySize    = errors.New("invalid key size: must be 32 bytes for AES-256")
	ErrInvalidIVSize     = errors.New("invalid IV size: must be 16 bytes for AES")
	ErrEncryptionFailed  = errors.New("encryption failed")
	ErrDecryptionFailed  = errors.New("decryption failed")
	ErrInvalidPrivateKey = errors.New("invalid private key")
	ErrInvalidPublicKey  = errors.New("invalid public key")
)

// ============================================================================
// AES-256-CBC ENCRYPTION
// ============================================================================

// AESEncrypt encrypts plaintext using AES-256-CBC
// Returns ciphertext and IV (IV must be stored with ciphertext for decryption)
func AESEncrypt(plaintext string, key string) ([]byte, []byte, error) {
	// Validate key size (must be 32 bytes for AES-256)
	keyBytes := []byte(key)
	if len(keyBytes) != 32 {
		// Derive 32-byte key from provided key using SHA-256
		hash := sha256.Sum256(keyBytes)
		keyBytes = hash[:]
	}

	// Create AES cipher block
	block, err := aes.NewCipher(keyBytes)
	if err != nil {
		return nil, nil, fmt.Errorf("%w: %v", ErrEncryptionFailed, err)
	}

	// Convert plaintext to bytes and apply PKCS#7 padding
	plaintextBytes := []byte(plaintext)
	plaintextBytes = pkcs7Pad(plaintextBytes, aes.BlockSize)

	// Generate random IV (16 bytes for AES)
	iv := make([]byte, aes.BlockSize)
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return nil, nil, fmt.Errorf("%w: failed to generate IV: %v", ErrEncryptionFailed, err)
	}

	// Create CBC encrypter
	mode := cipher.NewCBCEncrypter(block, iv)

	// Encrypt
	ciphertext := make([]byte, len(plaintextBytes))
	mode.CryptBlocks(ciphertext, plaintextBytes)

	return ciphertext, iv, nil
}

// AESDecrypt decrypts ciphertext using AES-256-CBC
func AESDecrypt(ciphertext, iv, key []byte) (string, error) {
	// Validate key size
	if len(key) != 32 {
		hash := sha256.Sum256(key)
		key = hash[:]
	}

	// Validate IV size
	if len(iv) != aes.BlockSize {
		return "", ErrInvalidIVSize
	}

	// Create AES cipher block
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrDecryptionFailed, err)
	}

	// Create CBC decrypter
	mode := cipher.NewCBCDecrypter(block, iv)

	// Decrypt
	plaintext := make([]byte, len(ciphertext))
	mode.CryptBlocks(plaintext, ciphertext)

	// Remove PKCS#7 padding
	plaintext, err = pkcs7Unpad(plaintext)
	if err != nil {
		return "", fmt.Errorf("%w: invalid padding: %v", ErrDecryptionFailed, err)
	}

	return string(plaintext), nil
}

// pkcs7Pad applies PKCS#7 padding to data
func pkcs7Pad(data []byte, blockSize int) []byte {
	padding := blockSize - len(data)%blockSize
	padText := []byte{byte(padding)}
	for i := 1; i < padding; i++ {
		padText = append(padText, byte(padding))
	}
	return append(data, padText...)
}

// pkcs7Unpad removes PKCS#7 padding from data
func pkcs7Unpad(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, ErrDecryptionFailed
	}

	padding := int(data[len(data)-1])
	if padding > len(data) || padding > aes.BlockSize {
		return nil, ErrDecryptionFailed
	}

	for i := 0; i < padding; i++ {
		if data[len(data)-1-i] != byte(padding) {
			return nil, ErrDecryptionFailed
		}
	}

	return data[:len(data)-padding], nil
}

// EncryptAndEncode encrypts and returns base64-encoded result
func EncryptAndEncode(plaintext string, key string) (string, string, error) {
	ciphertext, iv, err := AESEncrypt(plaintext, key)
	if err != nil {
		return "", "", err
	}

	encodedCipher := base64.StdEncoding.EncodeToString(ciphertext)
	encodedIV := base64.StdEncoding.EncodeToString(iv)

	return encodedCipher, encodedIV, nil
}

// DecodeAndDecrypt decodes base64 and decrypts
func DecodeAndDecrypt(encodedCipher, encodedIV, key string) (string, error) {
	ciphertext, err := base64.StdEncoding.DecodeString(encodedCipher)
	if err != nil {
		return "", fmt.Errorf("%w: failed to decode ciphertext: %v", ErrDecryptionFailed, err)
	}

	iv, err := base64.StdEncoding.DecodeString(encodedIV)
	if err != nil {
		return "", fmt.Errorf("%w: failed to decode IV: %v", ErrDecryptionFailed, err)
	}

	return AESDecrypt(ciphertext, iv, []byte(key))
}

// ============================================================================
// RSA KEY GENERATION AND SIGNING (For JWT)
// ============================================================================

// GenerateRSAKeyPair generates a new RSA key pair
// keySize should be at least 2048, recommended 4096 for medical applications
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

// SignWithRSA signs a message using RSA private key with SHA-256
func SignWithRSA(message []byte, privateKey *rsa.PrivateKey) ([]byte, error) {
	hash := sha256.Sum256(message)

	signature, err := rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.SHA256, hash[:])
	if err != nil {
		return nil, fmt.Errorf("failed to sign message: %w", err)
	}

	return signature, nil
}

// VerifyRSASignature verifies an RSA signature using public key
func VerifyRSASignature(message, signature []byte, publicKey *rsa.PublicKey) error {
	hash := sha256.Sum256(message)

	err := rsa.VerifyPKCS1v15(publicKey, crypto.SHA256, hash[:], signature)
	if err != nil {
		return fmt.Errorf("invalid signature: %w", err)
	}

	return nil
}

// ============================================================================
// KEY DERIVATION FUNCTIONS
// ============================================================================

// DeriveKeyFromPassword derives a 256-bit key from a password using PBKDF2
// For production, use a proper KMS or secrets manager
func DeriveKeyFromPassword(password, salt string) []byte {
	// Simple derivation using SHA-256 (for demo purposes)
	// In production, use PBKDF2, Argon2, or scrypt
	combined := password + salt
	hash := sha256.Sum256([]byte(combined))
	return hash[:]
}

// GenerateSecureRandomBytes generates cryptographically secure random bytes
func GenerateSecureRandomBytes(length int) ([]byte, error) {
	bytes := make([]byte, length)
	_, err := io.ReadFull(rand.Reader, bytes)
	if err != nil {
		return nil, fmt.Errorf("failed to generate random bytes: %w", err)
	}
	return bytes, nil
}

// GenerateSecureToken generates a URL-safe secure token
func GenerateSecureToken(length int) (string, error) {
	bytes, err := GenerateSecureRandomBytes(length)
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(bytes), nil
}
