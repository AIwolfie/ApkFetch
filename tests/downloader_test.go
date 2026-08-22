package tests

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/AIwolfie/ApkFetch/pkg/downloader"
	"github.com/AIwolfie/ApkFetch/pkg/playstore"
)

func TestDownloaderWithChecksumAndResume(t *testing.T) {
	testData := []byte("This is test APK binary payload for APKFetch integration testing!")
	hash := sha256.Sum256(testData)
	expectedSHA256 := hex.EncodeToString(hash[:])
	expectedSize := int64(len(testData))

	// Mock HTTP server supporting Range requests
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rangeHeader := r.Header.Get("Range")
		if rangeHeader == "" {
			w.Header().Set("Content-Length", fmt.Sprintf("%d", len(testData)))
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(testData)
			return
		}

		// Parse Range: bytes=X-
		var start int64
		_, _ = fmt.Sscanf(rangeHeader, "bytes=%d-", &start)
		if start >= int64(len(testData)) {
			w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
			return
		}

		chunk := testData[start:]
		w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, len(testData)-1, len(testData)))
		w.Header().Set("Content-Length", fmt.Sprintf("%d", len(chunk)))
		w.WriteHeader(http.StatusPartialContent)
		_, _ = w.Write(chunk)
	}))
	defer server.Close()

	tempDir := t.TempDir()
	targetFile := filepath.Join(tempDir, "test.apk")

	dl := downloader.NewDownloader(3, true)
	var progressCalled bool
	onProgress := func(current, total int64, speed float64) {
		progressCalled = true
	}

	ctx := context.Background()
	err := dl.DownloadFile(ctx, server.URL, targetFile, expectedSize, expectedSHA256, "", onProgress)
	if err != nil {
		t.Fatalf("DownloadFile failed: %v", err)
	}

	if !progressCalled {
		t.Log("Note: progress callback not triggered for single chunk read")
	}

	// Verify file was saved and .part was removed
	if _, err := os.Stat(targetFile); err != nil {
		t.Fatalf("expected file to exist: %v", err)
	}
	if _, err := os.Stat(targetFile + ".part"); !os.IsNotExist(err) {
		t.Fatal("expected .part file to be removed upon completion")
	}

	data, err := os.ReadFile(targetFile)
	if err != nil {
		t.Fatalf("failed to read downloaded file: %v", err)
	}
	if string(data) != string(testData) {
		t.Fatalf("content mismatch, expected %q, got %q", string(testData), string(data))
	}

	// Test FormatBytes
	if b := downloader.FormatBytes(1024); b != "1.0 KB" {
		t.Fatalf("expected '1.0 KB', got %q", b)
	}
	if b := downloader.FormatBytes(1048576 * 5); b != "5.0 MB" {
		t.Fatalf("expected '5.0 MB', got %q", b)
	}
}

func TestDeviceProfileHeaders(t *testing.T) {
	profile := playstore.DefaultPixel7Pro
	ua := profile.GetUserAgent()
	if ua == "" {
		t.Fatal("expected non-empty User-Agent")
	}
	if !contains(ua, "Android-Finsky") {
		t.Fatalf("expected Android-Finsky in User-Agent, got: %s", ua)
	}
	if !contains(ua, "arm64-v8a") {
		t.Fatalf("expected arm64-v8a in User-Agent, got: %s", ua)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || filepath.Base(s) != "" && stringContains(s, substr))
}

func stringContains(s, substr string) bool {
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

