package playstore

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// CreateAPKSBundle archives split APKs and metadata descriptor into a standard .apks bundle.
func CreateAPKSBundle(sourceDir string, targetAPKSPath string) error {
	zipFile, err := os.Create(targetAPKSPath)
	if err != nil {
		return fmt.Errorf("failed to create APKS archive: %w", err)
	}
	defer zipFile.Close()

	archive := zip.NewWriter(zipFile)
	defer archive.Close()

	entries, err := os.ReadDir(sourceDir)
	if err != nil {
		return fmt.Errorf("failed to read source directory: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}

		filePath := filepath.Join(sourceDir, entry.Name())
		f, err := os.Open(filePath)
		if err != nil {
			return err
		}

		w, err := archive.Create(entry.Name())
		if err != nil {
			f.Close()
			return err
		}

		if _, err := io.Copy(w, f); err != nil {
			f.Close()
			return err
		}
		f.Close()
	}

	return nil
}

