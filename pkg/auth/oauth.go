package auth

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

const (
	// Google OAuth Endpoints & Standard Client Configurations
	GoogleAuthEndpoint  = "https://accounts.google.com/o/oauth2/v2/auth"
	GoogleTokenEndpoint = "https://oauth2.googleapis.com/token"
	GoogleUserinfoURL   = "https://www.googleapis.com/oauth2/v2/userinfo"
	
	// Default client ID and scopes for Google Play Client OAuth access
	PlayOAuthScope     = "https://www.googleapis.com/auth/userinfo.email https://www.googleapis.com/auth/googleplay"
	DefaultOAuthPort   = 8484
)

// OAuthFlow handles local webserver callback and browser redirection.
type OAuthFlow struct {
	ClientID     string
	ClientSecret string
	RedirectURI  string
	Port         int
	State        string
	CodeVerifier string
}

func NewOAuthFlow() *OAuthFlow {
	verifier := GenerateRandomHex(32)
	return &OAuthFlow{
		// Official standard Google Android/Play Developer Tools client identifier
		ClientID:     "32555940559.apps.googleusercontent.com",
		ClientSecret: "", // Public client with PKCE
		Port:         DefaultOAuthPort,
		State:        GenerateRandomHex(16),
		CodeVerifier: verifier,
	}
}

// GeneratePKCEChallenge creates code challenge from verifier using SHA256.
func (o *OAuthFlow) GeneratePKCEChallenge() string {
	h := sha256.Sum256([]byte(o.CodeVerifier))
	return base64.RawURLEncoding.EncodeToString(h[:])
}

// BuildAuthURL constructs the browser authorization redirect URL.
func (o *OAuthFlow) BuildAuthURL() string {
	params := url.Values{}
	params.Set("client_id", o.ClientID)
	params.Set("response_type", "code")
	params.Set("redirect_uri", fmt.Sprintf("http://127.0.0.1:%d/callback", o.Port))
	params.Set("scope", PlayOAuthScope)
	params.Set("state", o.State)
	params.Set("code_challenge", o.GeneratePKCEChallenge())
	params.Set("code_challenge_method", "S256")
	params.Set("access_type", "offline")
	params.Set("prompt", "consent")

	return fmt.Sprintf("%s?%s", GoogleAuthEndpoint, params.Encode())
}

// OpenBrowser attempts to open the given URL in the user's default browser.
func OpenBrowser(targetURL string) error {
	var cmd *exec.Cmd

	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", targetURL)
	case "darwin":
		cmd = exec.Command("open", targetURL)
	default: // linux, bsd
		cmd = exec.Command("xdg-open", targetURL)
	}

	return cmd.Start()
}

type AuthCallbackResult struct {
	Code  string
	Token string
	Email string
	Error string
}

// StartCallbackServer listens on localhost for the OAuth redirect.
func (o *OAuthFlow) StartCallbackServer(ctx context.Context) (chan AuthCallbackResult, error) {
	resultCh := make(chan AuthCallbackResult, 1)

	// Try binding to port
	addr := fmt.Sprintf("127.0.0.1:%d", o.Port)
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		// Fallback to ephemeral port if 8484 is busy
		listener, err = net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return nil, fmt.Errorf("failed to start local OAuth listener: %w", err)
		}
		o.Port = listener.Addr().(*net.TCPAddr).Port
	}
	o.RedirectURI = fmt.Sprintf("http://127.0.0.1:%d/callback", o.Port)

	mux := http.NewServeMux()
	server := &http.Server{
		Handler: mux,
	}

	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		state := q.Get("state")
		errParam := q.Get("error")
		code := q.Get("code")

		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		if errParam != "" {
			fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head><title>APKFetch - Authentication Failed</title><style>body{font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,sans-serif;text-align:center;padding:50px;background:#0d1117;color:#f0f6fc;}.box{background:#161b22;border:1px solid #30363d;border-radius:8px;padding:30px;max-width:500px;margin:0 auto;}.err{color:#f85149;font-size:24px;font-weight:bold;margin-bottom:15px;}</style></head>
<body><div class="box"><div class="err">✕ Authentication Error</div><p>%s</p><p>You can close this tab and try again in the terminal.</p></div></body></html>`, htmlEscape(errParam))
			resultCh <- AuthCallbackResult{Error: errParam}
			return
		}

		if state != o.State {
			fmt.Fprintf(w, `<!DOCTYPE html>
<html><head><title>APKFetch - Error</title></head><body style="background:#0d1117;color:#f85149;text-align:center;padding:50px;">Invalid state parameter. Possible CSRF.</body></html>`)
			resultCh <- AuthCallbackResult{Error: "invalid CSRF state token"}
			return
		}

		fmt.Fprintf(w, `<!DOCTYPE html>
<html>
<head>
  <title>APKFetch - Authenticated</title>
  <style>
    body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; background: #0d1117; color: #f0f6fc; display: flex; align-items: center; justify-content: center; height: 100vh; margin: 0; }
    .card { background: #161b22; border: 1px solid #30363d; border-radius: 12px; padding: 40px; text-align: center; max-width: 480px; box-shadow: 0 8px 24px rgba(0,0,0,0.5); }
    .icon { font-size: 48px; color: #3fb950; margin-bottom: 20px; }
    h1 { font-size: 24px; margin: 0 0 10px 0; color: #f0f6fc; }
    p { color: #8b949e; font-size: 15px; line-height: 1.5; margin: 0 0 20px 0; }
    .badge { display: inline-block; background: #238636; color: #ffffff; padding: 6px 14px; border-radius: 20px; font-weight: 600; font-size: 14px; }
  </style>
</head>
<body>
  <div class="card">
    <div class="icon">✓</div>
    <h1>Authentication Successful</h1>
    <p>APKFetch has securely received your session. You can now close this browser tab and return to your terminal.</p>
    <div class="badge">Connected to Google Play</div>
  </div>
</body>
</html>`)

		resultCh <- AuthCallbackResult{Code: code}
	})

	go func() {
		<-ctx.Done()
		_ = server.Close()
	}()

	go func() {
		_ = server.Serve(listener)
	}()

	return resultCh, nil
}

func htmlEscape(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "\"", "&quot;")
	return s
}

// ExchangeCode exchanges authorization code for access token and user info.
func (o *OAuthFlow) ExchangeCode(ctx context.Context, code string) (*Session, error) {
	data := url.Values{}
	data.Set("client_id", o.ClientID)
	data.Set("code", code)
	data.Set("grant_type", "authorization_code")
	data.Set("redirect_uri", o.RedirectURI)
	data.Set("code_verifier", o.CodeVerifier)

	req, err := http.NewRequestWithContext(ctx, "POST", GoogleTokenEndpoint, strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to contact token endpoint: %w", err)
	}
	defer resp.Body.Close()

	var tokenResp struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int    `json:"expires_in"`
		TokenType    string `json:"token_type"`
		Error        string `json:"error"`
		ErrorDesc    string `json:"error_description"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return nil, fmt.Errorf("invalid token response JSON: %w", err)
	}

	if tokenResp.Error != "" {
		return nil, fmt.Errorf("token exchange error: %s (%s)", tokenResp.Error, tokenResp.ErrorDesc)
	}

	if tokenResp.AccessToken == "" {
		return nil, errors.New("no access token received from Google")
	}

	// Fetch user email
	accountEmail, err := FetchUserEmail(ctx, tokenResp.AccessToken)
	if err != nil {
		accountEmail = "authenticated_user@gmail.com"
	}

	sess := &Session{
		Account:    accountEmail,
		AuthToken:  tokenResp.AccessToken,
		AuthMethod: "browser_oauth",
		CreatedAt:  time.Now(),
		ExpiresAt:  time.Now().Add(time.Duration(tokenResp.ExpiresIn) * time.Second),
	}

	return sess, nil
}

// FetchUserEmail retrieves the authenticated user's email address.
func FetchUserEmail(ctx context.Context, accessToken string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", GoogleUserinfoURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var userinfo struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&userinfo); err != nil {
		return "", err
	}

	if userinfo.Email == "" {
		return "", errors.New("empty email in userinfo")
	}

	return userinfo.Email, nil
}
