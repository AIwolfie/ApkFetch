package tests

import (
	"testing"

	"github.com/AIwolfie/ApkFetch/pkg/playstore"
)

func TestParsePackageInput(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		expectedPkg string
		expectErr   bool
	}{
		{
			name:        "Standard Play Store URL",
			input:       "https://play.google.com/store/apps/details?id=com.spotify.music",
			expectedPkg: "com.spotify.music",
			expectErr:   false,
		},
		{
			name:        "Play Store URL with extra parameters",
			input:       "https://play.google.com/store/apps/details?id=com.example.app&hl=en&gl=US",
			expectedPkg: "com.example.app",
			expectErr:   false,
		},
		{
			name:        "Market protocol URL",
			input:       "market://details?id=org.videolan.vlc",
			expectedPkg: "org.videolan.vlc",
			expectErr:   false,
		},
		{
			name:        "Direct package name",
			input:       "com.google.android.youtube",
			expectedPkg: "com.google.android.youtube",
			expectErr:   false,
		},
		{
			name:        "Package name with underscores and digits",
			input:       "com.example_123.app_test",
			expectedPkg: "com.example_123.app_test",
			expectErr:   false,
		},
		{
			name:        "Empty input",
			input:       "   ",
			expectedPkg: "",
			expectErr:   true,
		},
		{
			name:        "Invalid domain URL",
			input:       "https://malicious-site.com/apps?id=com.example.app",
			expectedPkg: "",
			expectErr:   true,
		},
		{
			name:        "Invalid package name syntax",
			input:       "invalid-package-no-dots",
			expectedPkg: "",
			expectErr:   true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			pkg, err := playstore.ParsePackageInput(tc.input)
			if tc.expectErr {
				if err == nil {
					t.Fatalf("expected error for input %q, got nil", tc.input)
				}
			} else {
				if err != nil {
					t.Fatalf("unexpected error for input %q: %v", tc.input, err)
				}
				if pkg != tc.expectedPkg {
					t.Fatalf("expected package %q, got %q", tc.expectedPkg, pkg)
				}
			}
		})
	}
}

