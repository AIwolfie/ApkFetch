package playstore

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

var (
	pkgRegex = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]*(\.[a-zA-Z][a-zA-Z0-9_]*)+$`)
)

// ParsePackageInput extracts and validates Android package name from URL or direct input.
func ParsePackageInput(input string) (string, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return "", errors.New("empty package name or URL provided")
	}

	// Check if it's a URL
	if strings.HasPrefix(trimmed, "http://") || strings.HasPrefix(trimmed, "https://") || strings.HasPrefix(trimmed, "market://") {
		u, err := url.Parse(trimmed)
		if err != nil {
			return "", fmt.Errorf("invalid URL syntax: %w", err)
		}

		if strings.HasPrefix(trimmed, "market://") {
			pkg := u.Query().Get("id")
			if pkg != "" {
				return pkg, nil
			}
			return strings.TrimPrefix(trimmed, "market://details?id="), nil
		}

		// Validate Google Play hostname
		host := strings.ToLower(u.Host)
		if !strings.Contains(host, "play.google.com") {
			return "", fmt.Errorf("URL host %q is not a Google Play Store URL (expected play.google.com)", host)
		}

		pkg := u.Query().Get("id")
		if pkg == "" {
			return "", errors.New("Google Play URL missing '?id=package.name' parameter")
		}

		trimmed = pkg
	}

	// Validate package name characters and segments
	if !pkgRegex.MatchString(trimmed) {
		return "", fmt.Errorf("invalid Android package name %q (must be dot-separated segments, e.g. com.example.app)", trimmed)
	}

	return trimmed, nil
}

// AppMetadata contains rich application details from the Google Play Store.
type AppMetadata struct {
	Name         string   `json:"name"`
	Package      string   `json:"package"`
	Version      string   `json:"version"`
	VersionCode  int64    `json:"version_code"`
	Developer    string   `json:"developer"`
	Category     string   `json:"category"`
	Size         string   `json:"size,omitempty"`
	SizeBytes    int64    `json:"size_bytes,omitempty"`
	Price        string   `json:"price"`
	Rating       string   `json:"rating,omitempty"`
	IconURL      string   `json:"icon_url,omitempty"`
	Source       string   `json:"source"`
	MinSDK       int      `json:"min_sdk,omitempty"`
	TargetSDK    int      `json:"target_sdk,omitempty"`
	Splits       []string `json:"splits,omitempty"`
	Files        []string `json:"files,omitempty"`
	SHA256       string   `json:"sha256,omitempty"`
	RequiresAuth bool     `json:"requires_auth,omitempty"`
}

// MetadataClient retrieves metadata from Google Play Store.
type MetadataClient struct {
	httpClient *http.Client
}

func NewMetadataClient() *MetadataClient {
	return &MetadataClient{
		httpClient: &http.Client{
			Timeout: 20 * time.Second,
		},
	}
}

// FetchMetadata retrieves metadata from Google Play Store web interface & schema.
func (m *MetadataClient) FetchMetadata(ctx context.Context, pkgName string) (*AppMetadata, error) {
	playURL := fmt.Sprintf("https://play.google.com/store/apps/details?id=%s&hl=en&gl=US", url.QueryEscape(pkgName))

	req, err := http.NewRequestWithContext(ctx, "GET", playURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/122.0.0.0 Safari/537.36")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")

	resp, err := m.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to reach Google Play Store: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("package %q not found on Google Play Store (HTTP 404)", pkgName)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Google Play returned HTTP %d for package %q", resp.StatusCode, pkgName)
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}
	html := string(bodyBytes)

	meta := &AppMetadata{
		Package:   pkgName,
		Source:    "Google Play Store",
		Price:     "Free",
		Version:   "Varies with device",
		Developer: "Google Play Developer",
		Category:  "Applications",
	}

	// 1. Title extraction (JSON-LD, meta tag, h1, title tag)
	titleMetaRegex := regexp.MustCompile(`<meta property="og:title" content="([^"]+)"`)
	if match := titleMetaRegex.FindStringSubmatch(html); len(match) > 1 {
		meta.Name = cleanHTML(match[1])
	} else {
		h1Regex := regexp.MustCompile(`<h1[^>]*><span>([^<]+)</span></h1>`)
		if match := h1Regex.FindStringSubmatch(html); len(match) > 1 {
			meta.Name = cleanHTML(match[1])
		} else {
			pageTitleRegex := regexp.MustCompile(`<title>([^<]+) - Apps on Google Play</title>`)
			if match := pageTitleRegex.FindStringSubmatch(html); len(match) > 1 {
				meta.Name = cleanHTML(match[1])
			} else {
				meta.Name = pkgName
			}
		}
	}

	// 2. Developer extraction
	devRegex := regexp.MustCompile(`href="/store/apps/dev\?id=[^"]*"[^>]*><span>([^<]+)</span>`)
	if match := devRegex.FindStringSubmatch(html); len(match) > 1 {
		meta.Developer = cleanHTML(match[1])
	} else {
		devLinkRegex := regexp.MustCompile(`href="/store/apps/developer\?id=[^"]*"[^>]*><span>([^<]+)</span>`)
		if match := devLinkRegex.FindStringSubmatch(html); len(match) > 1 {
			meta.Developer = cleanHTML(match[1])
		} else {
			authorRegex := regexp.MustCompile(`"author":\{"@type":"Person","name":"([^"]+)"\}`)
			if match := authorRegex.FindStringSubmatch(html); len(match) > 1 {
				meta.Developer = cleanHTML(match[1])
			}
		}
	}

	// 3. Category & Rating from JSON-LD
	jsonLDRegex := regexp.MustCompile(`<script type="application/ld\+json">([^<]+)</script>`)
	if matches := jsonLDRegex.FindAllStringSubmatch(html, -1); len(matches) > 0 {
		for _, m := range matches {
			if len(m) > 1 {
				var schema map[string]interface{}
				if err := json.Unmarshal([]byte(m[1]), &schema); err == nil {
					if name, ok := schema["name"].(string); ok && meta.Name == pkgName {
						meta.Name = name
					}
					if cat, ok := schema["applicationCategory"].(string); ok && cat != "" {
						meta.Category = strings.ReplaceAll(cat, "_", " ")
					}
					if agg, ok := schema["aggregateRating"].(map[string]interface{}); ok {
						if ratingVal, ok := agg["ratingValue"].(string); ok {
							meta.Rating = ratingVal + " ?"
						} else if ratingFloat, ok := agg["ratingValue"].(float64); ok {
							meta.Rating = fmt.Sprintf("%.1f ?", ratingFloat)
						}
					}
					if offers, ok := schema["offers"].([]interface{}); ok && len(offers) > 0 {
						if offerMap, ok := offers[0].(map[string]interface{}); ok {
							if price, ok := offerMap["price"].(string); ok {
								if price == "0" || price == "0.00" {
									meta.Price = "Free"
								} else {
									meta.Price = price
								}
							}
						}
					}
				}
			}
		}
	}

	// 4. Icon extraction
	iconMetaRegex := regexp.MustCompile(`<meta property="og:image" content="([^"]+)"`)
	if match := iconMetaRegex.FindStringSubmatch(html); len(match) > 1 {
		meta.IconURL = match[1]
	}

	return meta, nil
}

func cleanHTML(s string) string {
	s = strings.ReplaceAll(s, "&amp;", "&")
	s = strings.ReplaceAll(s, "&quot;", "\"")
	s = strings.ReplaceAll(s, "&#39;", "'")
	s = strings.ReplaceAll(s, "&lt;", "<")
	s = strings.ReplaceAll(s, "&gt;", ">")
	return strings.TrimSpace(s)
}

