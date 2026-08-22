package downloader

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Downloader manages resilient file downloading with resume and retry support.
type Downloader struct {
	httpClient *http.Client
	maxRetries int
	autoResume bool
}

func NewDownloader(maxRetries int, autoResume bool) *Downloader {
	if maxRetries <= 0 {
		maxRetries = 3
	}
	return &Downloader{
		httpClient: &http.Client{
			Timeout: 10 * time.Minute, // For large downloads
		},
		maxRetries: maxRetries,
		autoResume: autoResume,
	}
}

// ProgressFunc receives current downloaded bytes, total expected bytes, and current speed.
type ProgressFunc func(current, total int64, speed float64)

// DownloadFile downloads a remote URL to targetPath with resume, retry, verification, and atomic commit.
func (d *Downloader) DownloadFile(
	ctx context.Context,
	downloadURL string,
	targetPath string,
	expectedSize int64,
	expectedSHA256 string,
	expectedSHA1 string,
	onProgress ProgressFunc,
) error {
	// Sanitize and validate destination directory
	cleanTarget := filepath.Clean(targetPath)
	dir := filepath.Dir(cleanTarget)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create target directory: %w", err)
	}

	partPath := cleanTarget + ".part"

	var lastErr error
	for attempt := 1; attempt <= d.maxRetries; attempt++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		err := d.downloadAttempt(ctx, downloadURL, partPath, expectedSize, onProgress)
		if err == nil {
			// Download completed, run verification
			if err := VerifyFileIntegrity(partPath, expectedSize, expectedSHA256, expectedSHA1); err != nil {
				_ = os.Remove(partPath) // Discard corrupted part file
				return fmt.Errorf("download verification failed: %w", err)
			}

			// Atomic move: .part -> target file
			if err := os.Rename(partPath, cleanTarget); err != nil {
				// Windows fallback if rename across filesystem issues
				if copyErr := copyAndRemove(partPath, cleanTarget); copyErr != nil {
					return fmt.Errorf("failed to finalize downloaded file: %w", copyErr)
				}
			}

			return nil
		}

		lastErr = err
		// Exponential backoff before next attempt
		backoff := time.Duration(attempt*attempt) * 500 * time.Millisecond
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(backoff):
		}
	}

	return fmt.Errorf("download failed after %d attempts: %w", d.maxRetries, lastErr)
}

func (d *Downloader) downloadAttempt(
	ctx context.Context,
	downloadURL string,
	partPath string,
	expectedSize int64,
	onProgress ProgressFunc,
) error {
	var startOffset int64 = 0
	if d.autoResume {
		if fi, err := os.Stat(partPath); err == nil && fi.Size() > 0 {
			startOffset = fi.Size()
			// If part file is already equal to or exceeds expected size, truncate
			if expectedSize > 0 && startOffset >= expectedSize {
				_ = os.Remove(partPath)
				startOffset = 0
			}
		}
	} else {
		_ = os.Remove(partPath)
	}

	req, err := http.NewRequestWithContext(ctx, "GET", downloadURL, nil)
	if err != nil {
		return err
	}

	if startOffset > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", startOffset))
	}

	resp, err := d.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
		if resp.StatusCode == http.StatusRequestedRangeNotSatisfiable {
			// Range invalid, restart from zero
			_ = os.Remove(partPath)
			return errors.New("range not satisfiable, restarting")
		}
		return fmt.Errorf("server returned HTTP %d", resp.StatusCode)
	}

	var totalSize int64
	if resp.StatusCode == http.StatusPartialContent {
		totalSize = startOffset + resp.ContentLength
	} else {
		totalSize = resp.ContentLength
		startOffset = 0 // Server did not accept range, wrote fresh
	}
	if expectedSize > 0 {
		totalSize = expectedSize
	}

	var out *os.File
	if startOffset > 0 && resp.StatusCode == http.StatusPartialContent {
		out, err = os.OpenFile(partPath, os.O_APPEND|os.O_WRONLY, 0644)
	} else {
		out, err = os.OpenFile(partPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	}
	if err != nil {
		return fmt.Errorf("failed to open file for writing: %w", err)
	}
	defer out.Close()

	buf := make([]byte, 64*1024) // 64 KB buffer
	current := startOffset
	lastProgressTime := time.Now()
	var lastBytes int64 = current

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		n, readErr := resp.Body.Read(buf)
		if n > 0 {
			if _, writeErr := out.Write(buf[:n]); writeErr != nil {
				return writeErr
			}
			current += int64(n)

			if onProgress != nil {
				now := time.Now()
				elapsed := now.Sub(lastProgressTime).Seconds()
				if elapsed >= 0.1 || current == totalSize {
					speed := float64(current-lastBytes) / elapsed
					if elapsed == 0 {
						speed = 0
					}
					onProgress(current, totalSize, speed)
					lastProgressTime = now
					lastBytes = current
				}
			}
		}

		if readErr != nil {
			if errors.Is(readErr, io.EOF) {
				break
			}
			return readErr
		}
	}

	return nil
}

func copyAndRemove(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	_ = in.Close()
	return os.Remove(src)
}

// SanitizeFilename ensures a safe cross-platform file name.
func SanitizeFilename(name string) string {
	replacer := strings.NewReplacer(
		"/", "_",
		"\\", "_",
		":", "_",
		"*", "_",
		"?", "_",
		"\"", "_",
		"<", "_",
		">", "_",
		"|", "_",
		" ", "-",
	)
	return replacer.Replace(name)
}

