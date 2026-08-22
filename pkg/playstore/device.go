package playstore

import (
	"fmt"
	"net/url"
)

// DeviceProfile represents an Android device configuration for Google Play delivery negotiation.
type DeviceProfile struct {
	Name            string   `json:"name"`
	Device          string   `json:"device"`
	Manufacturer    string   `json:"manufacturer"`
	Model           string   `json:"model"`
	BuildProduct    string   `json:"build_product"`
	BuildID         string   `json:"build_id"`
	SDKVersion      int      `json:"sdk_version"`
	PlatformVersion string   `json:"platform_version"`
	ScreenDensity   int      `json:"screen_density"`
	ScreenWidth     int      `json:"screen_width"`
	ScreenHeight    int      `json:"screen_height"`
	SupportedABIs   []string `json:"supported_abis"`
	NativePlatforms []string `json:"native_platforms"`
	GLVersion       int      `json:"gl_version"`
	ClientVersion   string   `json:"client_version"`
}

var (
	// DefaultPixel7Pro provides a modern 64-bit Android 13/14 device profile
	DefaultPixel7Pro = DeviceProfile{
		Name:            "Pixel 7 Pro",
		Device:          "cheetah",
		Manufacturer:    "Google",
		Model:           "Pixel 7 Pro",
		BuildProduct:    "cheetah",
		BuildID:         "TD1A.220804.031",
		SDKVersion:      33,
		PlatformVersion: "13",
		ScreenDensity:   560,
		ScreenWidth:     1440,
		ScreenHeight:    3120,
		SupportedABIs:   []string{"arm64-v8a", "armeabi-v7a", "armeabi"},
		NativePlatforms: []string{"arm64-v8a", "armeabi-v7a"},
		GLVersion:       0x00030002, // OpenGL ES 3.2
		ClientVersion:   "83752400",
	}

	// DeviceProfiles registry
	DeviceProfiles = map[string]DeviceProfile{
		"Pixel 7 Pro": DefaultPixel7Pro,
		"Galaxy S23": {
			Name:            "Samsung Galaxy S23",
			Device:          "kalama",
			Manufacturer:    "Samsung",
			Model:           "SM-S911B",
			BuildProduct:    "dm1q",
			BuildID:         "TP1A.220624.014",
			SDKVersion:      33,
			PlatformVersion: "13",
			ScreenDensity:   480,
			ScreenWidth:     1080,
			ScreenHeight:    2340,
			SupportedABIs:   []string{"arm64-v8a", "armeabi-v7a"},
			NativePlatforms: []string{"arm64-v8a", "armeabi-v7a"},
			GLVersion:       0x00030002,
			ClientVersion:   "83752400",
		},
		"Generic x86_64": {
			Name:            "Generic x86_64 Emulator",
			Device:          "generic_x86_64",
			Manufacturer:    "Google",
			Model:           "Android SDK built for x86_64",
			BuildProduct:    "sdk_gphone64_x86_64",
			BuildID:         "TE1A.220922.010",
			SDKVersion:      33,
			PlatformVersion: "13",
			ScreenDensity:   420,
			ScreenWidth:     1080,
			ScreenHeight:    2400,
			SupportedABIs:   []string{"x86_64", "x86", "arm64-v8a", "armeabi-v7a"},
			NativePlatforms: []string{"x86_64", "x86"},
			GLVersion:       0x00030002,
			ClientVersion:   "83752400",
		},
	}
)

// GetUserAgent returns the Google Play FDFE User-Agent header.
func (p *DeviceProfile) GetUserAgent() string {
	abis := ""
	for i, abi := range p.SupportedABIs {
		if i > 0 {
			abis += ";"
		}
		abis += abi
	}
	return fmt.Sprintf("Android-Finsky/37.5.24-29 [0] [PR] 567890123 (api=3,versionCode=%s,sdk=%d,device=%s,hardware=%s,product=%s,platformVersionRelease=%s,model=%s,buildId=%s,isWideScreen=0,supportedAbis=%s)",
		p.ClientVersion,
		p.SDKVersion,
		p.Device,
		p.Device,
		p.BuildProduct,
		p.PlatformVersion,
		url.QueryEscape(p.Model),
		p.BuildID,
		abis,
	)
}

// GetDeviceConfig returns the DFE Device Configuration header value.
func (p *DeviceProfile) GetDeviceConfig() string {
	return fmt.Sprintf("touchScreen=3&keyboard=1&navigation=1&screenLayout=2&hasHardKeyboard=0&hasFiveWayNavigation=0&density=%d&screenWidth=%d&screenHeight=%d&glEsVersion=%d",
		p.ScreenDensity, p.ScreenWidth, p.ScreenHeight, p.GLVersion)
}

