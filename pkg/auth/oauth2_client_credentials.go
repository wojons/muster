package auth

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// ClientCredentialsFlow implements the OAuth2 client-credentials grant
// (RFC 6749 §4.4): a confidential client exchanges its own credentials
// directly for a token at the token endpoint, with no user interaction.
// It mirrors AuthorizationCodeFlow's request shape (form POST, 30s
// default HTTP client, TokenResponse parsing) so the two grants behave
// consistently, and it applies the same token-endpoint rate limiting the
// other flows in this package use.
type ClientCredentialsFlow struct {
	ClientID     string
	ClientSecret string
	TokenURL     string
	Scopes       []string

	// RateLimiter guards the token endpoint. When nil, a fresh limiter
	// is created lazily, so every flow instance is rate limited without
	// sharing state across credentials.
	RateLimiter *OAuthRateLimiter

	client *http.Client
}

// NewClientCredentialsFlow builds and validates a ClientCredentialsFlow.
// The token URL and client ID are required by RFC 6749 §4.4.2; the client
// secret may be empty for public-client deployments that omit it. The
// returned flow is the one credential resolution drives for `auth add
// --type oauth2` credentials, and the constructor doubles as the stored
// config's validation at `auth add` time — a config that fails here would
// fail again in every generated command that resolves the credential.
func NewClientCredentialsFlow(clientID, clientSecret, tokenURL string, scopes []string) (*ClientCredentialsFlow, error) {
	if strings.TrimSpace(clientID) == "" {
		return nil, fmt.Errorf("client ID is required for the client-credentials grant")
	}
	if strings.TrimSpace(tokenURL) == "" {
		return nil, fmt.Errorf("token URL is required for the client-credentials grant")
	}
	if _, err := url.Parse(tokenURL); err != nil {
		return nil, fmt.Errorf("parse token URL: %w", err)
	}
	return &ClientCredentialsFlow{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		TokenURL:     tokenURL,
		Scopes:       scopes,
	}, nil
}

// limiter returns the flow's rate limiter, creating one lazily so a
// zero-value flow is still guarded.
func (f *ClientCredentialsFlow) limiter() *OAuthRateLimiter {
	if f.RateLimiter == nil {
		f.RateLimiter = NewOAuthRateLimiter()
	}
	return f.RateLimiter
}

// httpClient returns the flow's HTTP client, mirroring the 30s default
// AuthorizationCodeFlow uses when no client is configured.
func (f *ClientCredentialsFlow) httpClient() *http.Client {
	if f.client == nil {
		f.client = &http.Client{Timeout: 30 * time.Second}
	}
	return f.client
}

// Token mints a new access token via the client-credentials grant and
// returns it with ExpiresAt derived from the response's expires_in.
// A zero or missing expires_in yields an immediately expired token (the
// caller's expiry check then re-mints on the next use) — a token whose
// lifetime the server did not state is never assumed live.
func (f *ClientCredentialsFlow) Token() (*Token, error) {
	// The token endpoint is rate limited per client ID, matching the
	// policy applied to the other token-request paths in this package.
	if err := f.limiter().AllowTokenRequest(f.ClientID); err != nil {
		return nil, err
	}

	form := url.Values{}
	form.Set("grant_type", "client_credentials")
	form.Set("client_id", f.ClientID)
	if f.ClientSecret != "" {
		form.Set("client_secret", f.ClientSecret)
	}
	if len(f.Scopes) > 0 {
		form.Set("scope", strings.Join(f.Scopes, " "))
	}

	req, err := http.NewRequest("POST", f.TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, fmt.Errorf("create token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := f.httpClient().Do(req)
	if err != nil {
		f.limiter().RecordFailedAttempt(f.ClientID)
		return nil, fmt.Errorf("token request failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read token response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		f.limiter().RecordFailedAttempt(f.ClientID)
		return nil, fmt.Errorf("token endpoint returned status %d: %s", resp.StatusCode, string(body))
	}
	f.limiter().RecordSuccessfulAttempt(f.ClientID)

	var tr TokenResponse
	if err := json.Unmarshal(body, &tr); err != nil {
		return nil, fmt.Errorf("parse token response: %w", err)
	}
	if tr.AccessToken == "" {
		return nil, fmt.Errorf("token endpoint returned no access_token")
	}

	return &Token{
		AccessToken:  tr.AccessToken,
		RefreshToken: tr.RefreshToken,
		TokenType:    tr.TokenType,
		ExpiresAt:    time.Now().Add(time.Duration(tr.ExpiresIn) * time.Second),
	}, nil
}
