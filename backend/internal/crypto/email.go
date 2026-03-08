// Package crypto provides AES-256-GCM encryption and HMAC-SHA256 hashing for emails.
package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"strings"

	"golang.org/x/crypto/hkdf"
)

// EmailEncryptor handles AES-256-GCM encryption and HMAC-SHA256 hashing for emails.
type EmailEncryptor struct {
	encryptionKey []byte // 32 bytes for AES-256
	hmacKey       []byte // Derived from encryption key via HKDF
}

// NewEmailEncryptor creates an encryptor from a hex-encoded 32-byte key.
func NewEmailEncryptor(hexKey string) (*EmailEncryptor, error) {
	key, err := hex.DecodeString(hexKey)
	if err != nil {
		return nil, fmt.Errorf("crypto: decode encryption key: %w", err)
	}
	if len(key) != 32 {
		return nil, fmt.Errorf("crypto: encryption key must be 32 bytes, got %d", len(key))
	}

	// Derive HMAC key from encryption key via HKDF to avoid key reuse.
	h := hkdf.New(sha256.New, key, nil, []byte("apply-email-hmac-v1"))
	hmacKey := make([]byte, 32)
	if _, err := io.ReadFull(h, hmacKey); err != nil {
		return nil, fmt.Errorf("crypto: derive hmac key: %w", err)
	}

	return &EmailEncryptor{encryptionKey: key, hmacKey: hmacKey}, nil
}

// Encrypt encrypts an email address with AES-256-GCM.
// Returns base64-encoded ciphertext (nonce + ciphertext + tag).
// Email is normalized (lowercased, trimmed) before encryption.
func (e *EmailEncryptor) Encrypt(email string) (string, error) {
	email = normalize(email)

	block, err := aes.NewCipher(e.encryptionKey)
	if err != nil {
		return "", fmt.Errorf("crypto: create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("crypto: create gcm: %w", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("crypto: generate nonce: %w", err)
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(email), nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// Decrypt decrypts a base64-encoded AES-256-GCM ciphertext.
// Returns the plaintext email.
func (e *EmailEncryptor) Decrypt(encoded string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", fmt.Errorf("crypto: decode ciphertext: %w", err)
	}

	block, err := aes.NewCipher(e.encryptionKey)
	if err != nil {
		return "", fmt.Errorf("crypto: create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", fmt.Errorf("crypto: create gcm: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", fmt.Errorf("crypto: ciphertext too short")
	}

	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("crypto: decrypt: %w", err)
	}

	return string(plaintext), nil
}

// Hash returns the deterministic HMAC-SHA256 hash of an email (hex-encoded).
// Email is normalized before hashing. Used for WHERE clause lookups.
func (e *EmailEncryptor) Hash(email string) string {
	email = normalize(email)
	mac := hmac.New(sha256.New, e.hmacKey)
	mac.Write([]byte(email))
	return hex.EncodeToString(mac.Sum(nil))
}

func normalize(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
