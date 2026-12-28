package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/hkdf"
)

const (
	encPrefix = "enc:v1:"
	keySize   = 32
)

var (
	ErrInvalidCiphertext = errors.New("invalid encrypted payload")
	ErrMasterKey         = errors.New("invalid master key")
)

// LoadOrCreateMasterKey reads a 32-byte master key from keyPath or generates one atomically with 0600 permissions.
func LoadOrCreateMasterKey(keyPath string) ([]byte, error) {
	if keyPath == "" {
		return nil, errors.New("master key path is empty")
	}
	if data, err := os.ReadFile(keyPath); err == nil {
		raw, decErr := base64.StdEncoding.DecodeString(string(trimSpaceBytes(data)))
		if decErr == nil && len(raw) == keySize {
			return raw, nil
		}
		if len(data) == keySize {
			return data, nil
		}
		return nil, fmt.Errorf("%w: corrupted key file %s", ErrMasterKey, keyPath)
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}

	if err := os.MkdirAll(filepath.Dir(keyPath), 0o700); err != nil {
		return nil, err
	}
	key := make([]byte, keySize)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, err
	}
	encoded := []byte(base64.StdEncoding.EncodeToString(key) + "\n")
	tmpPath := keyPath + ".tmp"
	if err := os.WriteFile(tmpPath, encoded, 0o600); err != nil {
		return nil, err
	}
	if err := os.Rename(tmpPath, keyPath); err != nil {
		_ = os.Remove(tmpPath)
		return nil, err
	}
	return key, nil
}

// DeriveUserKey derives a deterministic 32-byte AES-256 key scoped to a specific fnOS user ID.
func DeriveUserKey(masterKey []byte, userID string) ([]byte, error) {
	if len(masterKey) != keySize {
		return nil, ErrMasterKey
	}
	r := hkdf.New(sha256.New, masterKey, []byte("fn-ssh-user-vault-v1"), []byte(userID))
	out := make([]byte, keySize)
	if _, err := io.ReadFull(r, out); err != nil {
		return nil, err
	}
	return out, nil
}

// DerivePassphraseKey derives a 32-byte key from a user-supplied vault passphrase and salt using Argon2id.
func DerivePassphraseKey(passphrase string, salt []byte) []byte {
	return argon2.IDKey([]byte(passphrase), salt, 2, 32*1024, 2, keySize)
}

// RandomBytes returns n cryptographically random bytes.
func RandomBytes(n int) ([]byte, error) {
	b := make([]byte, n)
	_, err := io.ReadFull(rand.Reader, b)
	return b, err
}

// EncryptString encrypts plaintext with AES-256-GCM and returns a prefixed base64 string.
// Empty strings are returned as empty strings.
func EncryptString(key []byte, plaintext string) (string, error) {
	if plaintext == "" {
		return "", nil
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
	return encPrefix + base64.StdEncoding.EncodeToString(sealed), nil
}

// DecryptString decrypts a value produced by EncryptString. Empty strings return empty strings.
func DecryptString(key []byte, value string) (string, error) {
	if value == "" {
		return "", nil
	}
	if len(value) <= len(encPrefix) || value[:len(encPrefix)] != encPrefix {
		return "", ErrInvalidCiphertext
	}
	raw, err := base64.StdEncoding.DecodeString(value[len(encPrefix):])
	if err != nil {
		return "", ErrInvalidCiphertext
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
		return "", ErrInvalidCiphertext
	}
	nonce := raw[:gcm.NonceSize()]
	ciphertext := raw[gcm.NonceSize():]
	plain, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

func trimSpaceBytes(b []byte) []byte {
	start := 0
	for start < len(b) && (b[start] == ' ' || b[start] == '\t' || b[start] == '\n' || b[start] == '\r') {
		start++
	}
	end := len(b)
	for end > start && (b[end-1] == ' ' || b[end-1] == '\t' || b[end-1] == '\n' || b[end-1] == '\r') {
		end--
	}
	return b[start:end]
}
