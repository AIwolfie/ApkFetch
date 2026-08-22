package tests

import (
	"testing"

	"github.com/AIwolfie/ApkFetch/pkg/config"
)

func TestConfigDefaultsAndSet(t *testing.T) {
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	// Test default ABI
	val, err := cfg.Get("default_abi")
	if err != nil {
		t.Fatalf("unexpected error getting default_abi: %v", err)
	}
	if val == "" {
		t.Fatal("expected default_abi to be non-empty")
	}

	// Test setting valid ABI
	if err := cfg.Set("default_abi", "arm64-v8a"); err != nil {
		t.Fatalf("failed to set valid ABI: %v", err)
	}

	// Test setting invalid ABI
	if err := cfg.Set("default_abi", "invalid-cpu"); err == nil {
		t.Fatal("expected error when setting invalid ABI, got nil")
	}

	// Test setting invalid boolean
	if err := cfg.Set("verify_downloads", "maybe"); err == nil {
		t.Fatal("expected error setting invalid boolean value, got nil")
	}
}

