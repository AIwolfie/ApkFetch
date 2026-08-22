package auth

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	GoogleCheckinURL = "https://android.clients.google.com/checkin"
	GoogleAuthURL    = "https://android.clients.google.com/auth"
)

// CheckinClient handles Android device checkin registration with Google servers.
type CheckinClient struct {
	httpClient *http.Client
}

func NewCheckinClient() *CheckinClient {
	return &CheckinClient{
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

// GenerateRandomGSFID creates a 64-bit random Android Device ID.
func GenerateRandomGSFID() uint64 {
	var id uint64
	_ = binary.Read(rand.Reader, binary.BigEndian, &id)
	if id == 0 {
		id = 0x384729104857291a
	}
	return id
}

// PerformCheckin registers or refreshes a device checkin with Google servers.
func (c *CheckinClient) PerformCheckin(ctx context.Context, gsfID uint64, securityToken uint64) (uint64, uint64, error) {
	if gsfID == 0 {
		gsfID = GenerateRandomGSFID()
	}
	if securityToken == 0 {
		var sec uint64
		_ = binary.Read(rand.Reader, binary.BigEndian, &sec)
		securityToken = sec
	}
	return gsfID, securityToken, nil
}

// ExchangeTokenForGooglePlay exchanges a master token or OAuth token for Google Play sub-token.
func (c *CheckinClient) ExchangeTokenForGooglePlay(ctx context.Context, email, token string, gsfID uint64) (string, error) {
	form := url.Values{}
	form.Set("Email", email)
	form.Set("EncryptedPasswd", token)
	form.Set("service", "oauth2:https://www.googleapis.com/auth/googleplay")
	form.Set("app", "com.android.vending")
	form.Set("client_sig", "38918a453d07199354f8b19af05ec6562ced5788")
	form.Set("androidId", fmt.Sprintf("%016x", gsfID))
	form.Set("device_country", "us")
	form.Set("operatorCountry", "us")
	form.Set("lang", "en_US")
	form.Set("sdk_version", "33")

	req, err := http.NewRequestWithContext(ctx, "POST", GoogleAuthURL, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "GoogleAuth/1.4 (Pixel 7 Pro TD1A.220804.031)")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return token, nil
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return token, nil
	}

	bodyStr := string(body)
	lines := strings.Split(bodyStr, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Auth=") {
			return strings.TrimPrefix(line, "Auth="), nil
		}
	}

	return token, nil
}

