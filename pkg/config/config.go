package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
)

// Config represents user-customizable settings for APKFetch.
type Config struct {
	DownloadDirectory string `json:"download_directory"`
	VerifyDownloads   bool   `json:"verify_downloads"`
	DefaultABI        string `json:"default_abi"`
	AutoResume        bool   `json:"auto_resume"`
	MaxRetries        int    `json:"max_retries"`
	TimeoutSeconds    int    `json:"timeout_seconds"`
	Locale            string `json:"locale"`
	DeviceModel       string `json:"device_model"`
}

var (
	defaultConfig = Config{
		DownloadDirectory: "./downloads",
		VerifyDownloads:   true,
		DefaultABI:        "arm64-v8a",
		AutoResume:        true,
		MaxRetries:        3,
		TimeoutSeconds:    60,
		Locale:            "en_US",
		DeviceModel:       "Pixel 7 Pro",
	}
	cfgInstance *Config
	cfgMu       sync.RWMutex
)

// GetConfigDir returns the OS-specific configuration directory for APKFetch.
func GetConfigDir() (string, error) {
	var baseDir string
	switch runtime.GOOS {
	case "windows":
		baseDir = os.Getenv("APPDATA")
		if baseDir == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			baseDir = filepath.Join(home, "AppData", "Roaming")
		}
	case "darwin":
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		baseDir = filepath.Join(home, "Library", "Application Support")
	default: // Linux / BSD / Unix
		baseDir = os.Getenv("XDG_CONFIG_HOME")
		if baseDir == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			baseDir = filepath.Join(home, ".config")
		}
	}

	appDir := filepath.Join(baseDir, "apkfetch")
	if err := os.MkdirAll(appDir, 0700); err != nil {
		return "", fmt.Errorf("failed to create config directory: %w", err)
	}
	return appDir, nil
}

// GetConfigFilePath returns the path to config.json.
func GetConfigFilePath() (string, error) {
	dir, err := GetConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.json"), nil
}

// Load reads the configuration from disk, creating default if not exists.
func Load() (*Config, error) {
	cfgMu.Lock()
	defer cfgMu.Unlock()

	cfgPath, err := GetConfigFilePath()
	if err != nil {
		cfg := defaultConfig
		cfgInstance = &cfg
		return cfgInstance, nil
	}

	if _, err := os.Stat(cfgPath); os.IsNotExist(err) {
		cfg := defaultConfig
		cfgInstance = &cfg
		_ = SaveLocked(cfgInstance)
		return cfgInstance, nil
	}

	data, err := os.ReadFile(cfgPath)
	if err != nil {
		cfg := defaultConfig
		cfgInstance = &cfg
		return cfgInstance, fmt.Errorf("failed to read config file: %w", err)
	}

	cfg := defaultConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		cfgInstance = &defaultConfig
		return cfgInstance, fmt.Errorf("malformed config JSON: %w", err)
	}

	cfgInstance = &cfg
	return cfgInstance, nil
}

// Save saves configuration to disk.
func Save(cfg *Config) error {
	cfgMu.Lock()
	defer cfgMu.Unlock()
	return SaveLocked(cfg)
}

// SaveLocked writes config to disk while caller holds lock.
func SaveLocked(cfg *Config) error {
	cfgPath, err := GetConfigFilePath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to encode config: %w", err)
	}

	return os.WriteFile(cfgPath, data, 0600)
}

// Get retrieves a configuration value by key string.
func (c *Config) Get(key string) (string, error) {
	switch key {
	case "download_directory":
		return c.DownloadDirectory, nil
	case "verify_downloads":
		return fmt.Sprintf("%t", c.VerifyDownloads), nil
	case "default_abi", "android.abi":
		return c.DefaultABI, nil
	case "auto_resume":
		return fmt.Sprintf("%t", c.AutoResume), nil
	case "max_retries":
		return fmt.Sprintf("%d", c.MaxRetries), nil
	case "timeout_seconds":
		return fmt.Sprintf("%d", c.TimeoutSeconds), nil
	case "locale":
		return c.Locale, nil
	case "device_model":
		return c.DeviceModel, nil
	default:
		return "", fmt.Errorf("unknown configuration key: %q", key)
	}
}

// Set sets a configuration value by key string.
func (c *Config) Set(key, value string) error {
	switch key {
	case "download_directory":
		c.DownloadDirectory = value
	case "verify_downloads":
		if value == "true" || value == "1" || value == "yes" {
			c.VerifyDownloads = true
		} else if value == "false" || value == "0" || value == "no" {
			c.VerifyDownloads = false
		} else {
			return fmt.Errorf("invalid boolean value %q for verify_downloads (expected true/false)", value)
		}
	case "default_abi", "android.abi":
		validABIs := map[string]bool{
			"arm64-v8a":   true,
			"armeabi-v7a": true,
			"x86":         true,
			"x86_64":      true,
			"universal":   true,
		}
		if !validABIs[value] {
			return fmt.Errorf("invalid ABI %q; supported ABIs: arm64-v8a, armeabi-v7a, x86, x86_64, universal", value)
		}
		c.DefaultABI = value
	case "auto_resume":
		if value == "true" || value == "1" || value == "yes" {
			c.AutoResume = true
		} else if value == "false" || value == "0" || value == "no" {
			c.AutoResume = false
		} else {
			return fmt.Errorf("invalid boolean value %q for auto_resume", value)
		}
	case "max_retries":
		var r int
		if _, err := fmt.Sscanf(value, "%d", &r); err != nil || r < 0 {
			return fmt.Errorf("invalid integer value for max_retries: %q", value)
		}
		c.MaxRetries = r
	case "timeout_seconds":
		var t int
		if _, err := fmt.Sscanf(value, "%d", &t); err != nil || t <= 0 {
			return fmt.Errorf("invalid integer value for timeout_seconds: %q", value)
		}
		c.TimeoutSeconds = t
	case "locale":
		c.Locale = value
	case "device_model":
		c.DeviceModel = value
	default:
		return fmt.Errorf("unknown configuration key: %q", key)
	}

	return Save(c)
}

