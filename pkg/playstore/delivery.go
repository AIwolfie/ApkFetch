package playstore

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// DeliveryFile represents a single APK artifact in a package delivery response.
type DeliveryFile struct {
	Name        string `json:"name"`         // e.g. base.apk, split_config.arm64_v8a.apk
	DownloadURL string `json:"download_url"` // Signed CDN / Play delivery endpoint
	SizeBytes   int64  `json:"size_bytes"`
	SHA256      string `json:"sha256,omitempty"`
	SHA1        string `json:"sha1,omitempty"`
	FileType    string `json:"file_type"`    // "base", "split_abi", "split_lang", "split_density", "universal"
}

// DeliveryPackage contains all downloadable artifacts for an app.
type DeliveryPackage struct {
	PackageName    string         `json:"package"`
	VersionName    string         `json:"version"`
	VersionCode    int64          `json:"version_code"`
	Source         string         `json:"source"`
	IsSplit        bool           `json:"is_split"`
	Files          []DeliveryFile `json:"files"`
	TargetABI      string         `json:"target_abi"`
	TotalSizeBytes int64          `json:"total_size_bytes"`
}

// SaveMetadataJSON writes the metadata descriptor file into the target directory.
func (d *DeliveryPackage) SaveMetadataJSON(dirPath string) error {
	metaPath := filepath.Join(dirPath, "metadata.json")
	
	type metaFile struct {
		Package string   `json:"package"`
		Version string   `json:"version"`
		Source  string   `json:"source"`
		Files   []string `json:"files"`
	}

	filesList := make([]string, 0, len(d.Files))
	for _, f := range d.Files {
		filesList = append(filesList, f.Name)
	}

	m := metaFile{
		Package: d.PackageName,
		Version: d.VersionName,
		Source:  "Google Play Store",
		Files:   filesList,
	}

	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to encode metadata.json: %w", err)
	}

	return os.WriteFile(metaPath, data, 0644)
}

