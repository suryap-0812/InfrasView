package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
)

// GenerateExternalID creates a cryptographically random ExternalId for STS AssumeRole.
func GenerateExternalID() (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "iv-" + base64.RawURLEncoding.EncodeToString(b), nil
}

// HashExternalID returns a SHA-256 hex digest of an ExternalId.
func HashExternalID(externalID string) string {
	sum := sha256.Sum256([]byte(externalID))
	return hex.EncodeToString(sum[:])
}

func masterKey() ([]byte, error) {
	raw := os.Getenv("INFRAVIEW_MASTER_KEY")
	if len(raw) < 32 {
		return nil, errors.New("INFRAVIEW_MASTER_KEY must be set and at least 32 characters")
	}
	sum := sha256.Sum256([]byte(raw))
	return sum[:], nil
}

// EncryptSecret encrypts plaintext using AES-256-GCM and returns base64 ciphertext.
func EncryptSecret(plaintext string) (string, error) {
	key, err := masterKey()
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.StdEncoding.EncodeToString(sealed), nil
}

// DecryptSecret decrypts base64 AES-256-GCM ciphertext.
func DecryptSecret(encoded string) (string, error) {
	key, err := masterKey()
	if err != nil {
		return "", err
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(raw) < gcm.NonceSize() {
		return "", fmt.Errorf("ciphertext too short")
	}
	nonce, ciphertext := raw[:gcm.NonceSize()], raw[gcm.NonceSize():]
	pt, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}
	return string(pt), nil
}
