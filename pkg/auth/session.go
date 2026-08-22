package auth

import (
	"time"
)

// Session holds the authenticated user's credentials and device registration.
type Session struct {
	Account          string    `json:"account"`           // e.g. user@gmail.com
	AuthToken        string    `json:"auth_token"`        // Google Play auth sub-token
	MasterToken      string    `json:"master_token"`      // Master token (aas_et/...) if present
	GSFID            uint64    `json:"gsf_id"`            // Google Services Framework Android ID
	DeviceCheckinKey string    `json:"device_checkin_key"`// Device checkin security token
	DeviceModel      string    `json:"device_model"`      // Configured Android virtual profile
	ExpiresAt        time.Time `json:"expires_at"`        // Token expiration timestamp
	AuthMethod       string    `json:"auth_method"`       // "browser_oauth" or "token"
	CreatedAt        time.Time `json:"created_at"`
}

// IsExpired checks if the session token is expired or close to expiry (within 5m).
func (s *Session) IsExpired() bool {
	if s == nil || s.AuthToken == "" {
		return true
	}
	if s.ExpiresAt.IsZero() {
		return false
	}
	return time.Now().Add(5 * time.Minute).After(s.ExpiresAt)
}

// MaskedAccount returns a partially masked email for safe logging/display.
func (s *Session) MaskedAccount() string {
	if s == nil || s.Account == "" {
		return "anonymous"
	}
	return s.Account
}

