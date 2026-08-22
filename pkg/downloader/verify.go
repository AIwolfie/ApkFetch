package downloader

import (
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
)

var (
	ErrChecksumMismatch = errors.New("file checksum verification failed")
	ErrSizeMismatch     = errors.New("file size verification failed")
)

// VerifyFileIntegrity checks SHA-256 / SHA-1 checksum and file size.
func VerifyFileIntegrity(filePath string, expectedSize int64, expectedSHA256 string, expectedSHA1 string) error {
	info, err := os.Stat(filePath)
	if err != nil {
		return fmt.Errorf("cannot stat file for verification: %w", err)
	}

	if expectedSize > 0 && info.Size() != expectedSize {
		return fmt.Errorf("%w: expected %d bytes, got %d bytes", ErrSizeMismatch, expectedSize, info.Size())
	}

	if expectedSHA256 == "" && expectedSHA1 == "" {
		return nil // No checksum specified
	}

	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("cannot open file for checksum calculation: %w", err)
	}
	defer file.Close()

	if expectedSHA256 != "" {
		h := sha256.New()
		if _, err := io.Copy(h, file); err != nil {
			return fmt.Errorf("error hashing file: %w", err)
		}
		actual := hex.EncodeToString(h.Sum(nil))
		if actual != expectedSHA256 {
			return fmt.Errorf("%w: expected SHA-256 %s, got %s", ErrChecksumMismatch, expectedSHA256, actual)
		}
	}

	if expectedSHA1 != "" {
		if _, err := file.Seek(0, io.SeekStart); err != nil {
			return err
		}
		h := sha1.New()
		if _, err := io.Copy(h, file); err != nil {
			return fmt.Errorf("error hashing file (SHA-1): %w", err)
		}
		actual := hex.EncodeToString(h.Sum(nil))
		if actual != expectedSHA1 {
			return fmt.Errorf("%w: expected SHA-1 %s, got %s", ErrChecksumMismatch, expectedSHA1, actual)
		}
	}

	return nil
}

// ComputeSHA256 computes the SHA256 hex string for a local file.
func ComputeSHA256(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	h := sha256.New()
	if _, err := io.Copy(h, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

