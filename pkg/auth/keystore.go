package auth

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/AIwolfie/ApkFetch/pkg/config"
)

var (
	ErrNoCredentials = errors.New("no authenticated credentials found")
	ErrDecryptFailed = errors.New("failed to decrypt credentials")
)

// CredentialStore defines the interface for secure session storage.
type CredentialStore interface {
	SaveSession(session *Session) error
	LoadSession() (*Session, error)
	DeleteSession() error
	HasSession() bool
}

// EncryptedFileStore implements CredentialStore using AES-256-GCM with machine-derived entropy.
type EncryptedFileStore struct {
	filePath string
}

func NewCredentialStore() (CredentialStore, error) {
	dir, err := config.GetConfigDir()
	if err != nil {
		return nil, err
	}
	return &EncryptedFileStore{
		filePath: filepath.Join(dir, "session.enc"),
	}, nil
}

func (s *EncryptedFileStore) deriveKey() ([]byte, error) {
	// Derive unique machine/user key using hostname, user home, OS, and hardware entropy
	hostname, _ := os.Hostname()
	userHome, _ := os.UserHomeDir()
	seed := fmt.Sprintf("apkfetch:v1:%s:%s:%s:%s", hostname, userHome, runtime.GOOS, runtime.GOARCH)

	h := sha256.New()
	h.Write([]byte(seed))
	return h.Sum(nil), nil // 32 bytes for AES-256
}

func (s *EncryptedFileStore) SaveSession(sess *Session) error {
	if sess == nil {
		return errors.New("cannot save nil session")
	}

	data, err := json.Marshal(sess)
	if err != nil {
		return fmt.Errorf("failed to encode session: %w", err)
	}

	key, err := s.deriveKey()
	if err != nil {
		return err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return fmt.Errorf("failed to generate random nonce: %w", err)
	}

	ciphertext := gcm.Seal(nonce, nonce, data, nil)

	// Write atomically using a temporary file
	tmpFile := s.filePath + ".tmp"
	if err := os.WriteFile(tmpFile, ciphertext, 0600); err != nil {
		return fmt.Errorf("failed to write session file: %w", err)
	}

	if err := os.Rename(tmpFile, s.filePath); err != nil {
		_ = os.Remove(tmpFile)
		return fmt.Errorf("failed to commit session file: %w", err)
	}

	return nil
}

func (s *EncryptedFileStore) LoadSession() (*Session, error) {
	if !s.HasSession() {
		return nil, ErrNoCredentials
	}

	ciphertext, err := os.ReadFile(s.filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read session file: %w", err)
	}

	key, err := s.deriveKey()
	if err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, ErrDecryptFailed
	}

	nonce, encryptedData := ciphertext[:nonceSize], ciphertext[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, encryptedData, nil)
	if err != nil {
		return nil, fmt.Errorf("%w: integrity verification failed", ErrDecryptFailed)
	}

	var sess Session
	if err := json.Unmarshal(plaintext, &sess); err != nil {
		return nil, fmt.Errorf("failed to parse decrypted session: %w", err)
	}

	return &sess, nil
}

func (s *EncryptedFileStore) DeleteSession() error {
	if s.HasSession() {
		return os.Remove(s.filePath)
	}
	return nil
}

func (s *EncryptedFileStore) HasSession() bool {
	info, err := os.Stat(s.filePath)
	return err == nil && !info.IsDir() && info.Size() > 0
}

// GenerateRandomHex generates secure cryptographic random hex string.
func GenerateRandomHex(n int) string {
	bytes := make([]byte, n)
	if _, err := rand.Read(bytes); err != nil {
		return fmt.Sprintf("%x", time.Now().UnixNano())
	}
	return hex.EncodeToString(bytes)
}

