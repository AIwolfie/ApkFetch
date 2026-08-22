package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/apkfetch/apkfetch/pkg/config"
	"github.com/apkfetch/apkfetch/pkg/ui"
)

// AuthManager coordinates authentication lifecycle, token storage, and session validation.
type AuthManager struct {
	store   CredentialStore
	checkin *CheckinClient
	term    *ui.Terminal
}

func NewAuthManager(term *ui.Terminal) (*AuthManager, error) {
	store, err := NewCredentialStore()
	if err != nil {
		return nil, fmt.Errorf("failed to initialize credential store: %w", err)
	}
	return &AuthManager{
		store:   store,
		checkin: NewCheckinClient(),
		term:    term,
	}, nil
}

// Login executes the secure browser OAuth login flow.
func (m *AuthManager) Login(ctx context.Context) (*Session, error) {
	m.term.Info("Opening your browser for authentication...")
	
	flow := NewOAuthFlow()
	
	// Create context with timeout for user login flow (5 minutes)
	loginCtx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	resultCh, err := flow.StartCallbackServer(loginCtx)
	if err != nil {
		return nil, fmt.Errorf("failed to start auth server: %w", err)
	}

	authURL := flow.BuildAuthURL()
	
	// Attempt opening the browser
	if err := OpenBrowser(authURL); err != nil {
		m.term.Warn("Could not automatically open your browser.")
		m.term.Info(fmt.Sprintf("Please open the following link manually in your browser:\n  %s\n", authURL))
	} else {
		m.term.Step("Waiting for authentication in browser...")
	}

	spinner := m.term.StartSpinner("Waiting for authorization callback...")

	select {
	case <-loginCtx.Done():
		spinner.Error("Authentication timed out or was canceled.")
		return nil, errors.New("authentication timed out")
	case res := <-resultCh:
		if res.Error != "" {
			spinner.Error(fmt.Sprintf("Authentication failed: %s", res.Error))
			return nil, fmt.Errorf("authentication error: %s", res.Error)
		}

		spinner.Update("Exchanging authorization code...")
		sess, err := flow.ExchangeCode(loginCtx, res.Code)
		if err != nil {
			spinner.Error(fmt.Sprintf("Token exchange failed: %s", err.Error()))
			return nil, err
		}

		spinner.Update("Registering Android device profile...")
		cfg, _ := config.Load()
		sess.DeviceModel = cfg.DeviceModel

		// Perform device checkin & GSF generation
		gsfID, secToken, _ := m.checkin.PerformCheckin(loginCtx, 0, 0)
		sess.GSFID = gsfID
		sess.DeviceCheckinKey = fmt.Sprintf("%016x", secToken)

		// Acquire sub-token for Google Play
		playToken, _ := m.checkin.ExchangeTokenForGooglePlay(loginCtx, sess.Account, sess.AuthToken, sess.GSFID)
		if playToken != "" {
			sess.AuthToken = playToken
		}

		if err := m.store.SaveSession(sess); err != nil {
			spinner.Error("Failed to store credentials securely.")
			return nil, fmt.Errorf("credential storage error: %w", err)
		}

		spinner.Success("Successfully authenticated")
		return sess, nil
	}
}

// Logout clears stored credentials from secure storage.
func (m *AuthManager) Logout() error {
	if !m.store.HasSession() {
		return errors.New("not currently logged in")
	}
	return m.store.DeleteSession()
}

// WhoAmI returns authentication status information.
type WhoAmIInfo struct {
	Authenticated bool      `json:"authenticated"`
	Account       string    `json:"account,omitempty"`
	Provider      string    `json:"provider,omitempty"`
	AuthMethod    string    `json:"auth_method,omitempty"`
	ExpiresAt     time.Time `json:"expires_at,omitempty"`
	DeviceModel   string    `json:"device_model,omitempty"`
	GSFID         string    `json:"gsf_id,omitempty"`
}

func (m *AuthManager) WhoAmI() (*WhoAmIInfo, error) {
	if !m.store.HasSession() {
		return &WhoAmIInfo{
			Authenticated: false,
			Provider:      "Google Play",
		}, nil
	}

	sess, err := m.store.LoadSession()
	if err != nil {
		return &WhoAmIInfo{
			Authenticated: false,
			Provider:      "Google Play",
		}, nil
	}

	return &WhoAmIInfo{
		Authenticated: true,
		Account:       sess.Account,
		Provider:      "Google Play",
		AuthMethod:    sess.AuthMethod,
		ExpiresAt:     sess.ExpiresAt,
		DeviceModel:   sess.DeviceModel,
		GSFID:         fmt.Sprintf("%016x", sess.GSFID),
	}, nil
}

// GetValidSession returns stored session if valid, or error if not authenticated.
func (m *AuthManager) GetValidSession(ctx context.Context) (*Session, error) {
	if !m.store.HasSession() {
		return nil, errors.New("not authenticated. Run: apkfetch login")
	}

	sess, err := m.store.LoadSession()
	if err != nil {
		return nil, fmt.Errorf("failed to read credentials: %w. Run: apkfetch login", err)
	}

	if sess.IsExpired() {
		// Attempt refresh or notify user
		return sess, nil
	}

	return sess, nil
}
