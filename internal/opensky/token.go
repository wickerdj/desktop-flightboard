package opensky

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// TokenManager handles OpenSky OAuth2 client-credentials tokens.
type TokenManager struct {
	clientID     string
	clientSecret string
	tokenURL     string

	mu        sync.Mutex
	token     string
	expiresAt time.Time

	httpClient *http.Client
}

// NewTokenManager creates a manager. If clientID/secret are empty, anonymous mode (no token).
// tokenURL overrides the default token endpoint (useful for tests).
func NewTokenManager(clientID, clientSecret, tokenURL string) *TokenManager {
	if tokenURL == "" {
		tokenURL = "https://auth.opensky-network.org/auth/realms/opensky-network/protocol/openid-connect/token"
	}
	return &TokenManager{
		clientID:     clientID,
		clientSecret: clientSecret,
		tokenURL:     tokenURL,
		httpClient:   &http.Client{Timeout: 10 * time.Second},
	}
}

type tokenResponse struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
}

// Token returns a valid access token, refreshing if needed. Empty in anonymous mode.
func (tm *TokenManager) Token(ctx context.Context) (string, error) {
	if tm.clientID == "" || tm.clientSecret == "" {
		return "", nil
	}

	tm.mu.Lock()
	defer tm.mu.Unlock()

	if tm.token != "" && time.Now().Add(30*time.Second).Before(tm.expiresAt) {
		return tm.token, nil
	}

	data := url.Values{}
	data.Set("grant_type", "client_credentials")
	data.Set("client_id", tm.clientID)
	data.Set("client_secret", tm.clientSecret)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, tm.tokenURL, strings.NewReader(data.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := tm.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("token request failed: %s", resp.Status)
	}

	var tr tokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tr); err != nil {
		return "", err
	}

	tm.token = tr.AccessToken
	expiresIn := tr.ExpiresIn
	if expiresIn == 0 {
		expiresIn = 1800
	}
	tm.expiresAt = time.Now().Add(time.Duration(expiresIn) * time.Second)

	return tm.token, nil
}

// ExpiresAt returns the cached expiry (for tests).
func (tm *TokenManager) ExpiresAt() time.Time {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	return tm.expiresAt
}