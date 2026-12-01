package auth

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// newTokenServer builds a token-endpoint mock that records the requests it
// receives. mint returns the JSON token response to serve; hits counts
// requests handled so far.
type tokenServer struct {
	*httptest.Server
	mint func(reqNo int, r *http.Request) TokenResponse
	hits int
}

func newTokenServer(t *testing.T, mint func(reqNo int, r *http.Request) TokenResponse) *tokenServer {
	t.Helper()
	ts := &tokenServer{mint: mint}
	ts.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ts.hits++
		if r.Method != http.MethodPost {
			t.Errorf("token endpoint: expected POST, got %s", r.Method)
		}
		if ct := r.Header.Get("Content-Type"); ct != "application/x-www-form-urlencoded" {
			t.Errorf("token endpoint: Content-Type = %q, want form-urlencoded", ct)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(ts.mint(ts.hits, r))
	}))
	t.Cleanup(ts.Close)
	return ts
}

// parseForm decodes the request body recorded by the mock.
func tokenRequestForm(t *testing.T, r *http.Request) map[string]string {
	t.Helper()
	if err := r.ParseForm(); err != nil {
		t.Fatalf("parse token request form: %v", err)
	}
	form := map[string]string{}
	for k := range r.PostForm {
		form[k] = r.PostForm.Get(k)
	}
	return form
}

func TestNewClientCredentialsFlow(t *testing.T) {
	t.Run("valid config builds a flow", func(t *testing.T) {
		f, err := NewClientCredentialsFlow("client-id", "client-secret", "https://auth.example.com/token", []string{"read"})
		if err != nil {
			t.Fatalf("NewClientCredentialsFlow() error = %v", err)
		}
		if f.ClientID != "client-id" || f.ClientSecret != "client-secret" {
			t.Errorf("flow client credentials not carried: %+v", f)
		}
		if len(f.Scopes) != 1 || f.Scopes[0] != "read" {
			t.Errorf("Scopes = %v, want [read]", f.Scopes)
		}
	})

	t.Run("missing client id", func(t *testing.T) {
		if _, err := NewClientCredentialsFlow("", "s", "https://t", nil); err == nil {
			t.Error("expected error for empty client ID")
		} else if !strings.Contains(err.Error(), "client ID is required") {
			t.Errorf("error = %v, want client ID required", err)
		}
	})

	t.Run("missing token url", func(t *testing.T) {
		if _, err := NewClientCredentialsFlow("id", "s", "", nil); err == nil {
			t.Error("expected error for empty token URL")
		} else if !strings.Contains(err.Error(), "token URL is required") {
			t.Errorf("error = %v, want token URL required", err)
		}
	})

	t.Run("empty client secret allowed (public client)", func(t *testing.T) {
		if _, err := NewClientCredentialsFlow("id", "", "https://auth.example.com/token", nil); err != nil {
			t.Errorf("empty client secret should be allowed, got %v", err)
		}
	})
}

func TestClientCredentialsFlow_Token(t *testing.T) {
	t.Run("mints a token with the client-credentials grant", func(t *testing.T) {
		var gotForm map[string]string
		ts := newTokenServer(t, func(reqNo int, r *http.Request) TokenResponse {
			gotForm = tokenRequestForm(t, r)
			return TokenResponse{AccessToken: "cc-token-1", TokenType: "Bearer", ExpiresIn: 3600}
		})

		f, err := NewClientCredentialsFlow("cc-client", "cc-secret", ts.URL, []string{"read", "write"})
		if err != nil {
			t.Fatalf("build flow: %v", err)
		}

		token, err := f.Token()
		if err != nil {
			t.Fatalf("Token() error = %v", err)
		}
		if token.AccessToken != "cc-token-1" {
			t.Errorf("AccessToken = %q, want cc-token-1", token.AccessToken)
		}
		if token.TokenType != "Bearer" {
			t.Errorf("TokenType = %q, want Bearer", token.TokenType)
		}
		if token.ExpiresAt.Before(time.Now().Add(55 * time.Minute)) {
			t.Errorf("ExpiresAt = %v, want ~now+3600s", token.ExpiresAt)
		}

		if gotForm["grant_type"] != "client_credentials" {
			t.Errorf("grant_type = %q, want client_credentials", gotForm["grant_type"])
		}
		if gotForm["client_id"] != "cc-client" {
			t.Errorf("client_id = %q, want cc-client", gotForm["client_id"])
		}
		if gotForm["client_secret"] != "cc-secret" {
			t.Errorf("client_secret = %q, want cc-secret", gotForm["client_secret"])
		}
		if gotForm["scope"] != "read write" {
			t.Errorf("scope = %q, want joined 'read write'", gotForm["scope"])
		}
	})

	t.Run("empty secret is omitted from the request", func(t *testing.T) {
		var gotForm map[string]string
		ts := newTokenServer(t, func(reqNo int, r *http.Request) TokenResponse {
			gotForm = tokenRequestForm(t, r)
			return TokenResponse{AccessToken: "pub-token", TokenType: "Bearer", ExpiresIn: 60}
		})

		f, err := NewClientCredentialsFlow("public-client", "", ts.URL, nil)
		if err != nil {
			t.Fatalf("build flow: %v", err)
		}
		if _, err := f.Token(); err != nil {
			t.Fatalf("Token() error = %v", err)
		}
		if _, ok := gotForm["client_secret"]; ok {
			t.Errorf("client_secret sent for empty secret: %v", gotForm)
		}
	})

	t.Run("no scopes omits the scope parameter", func(t *testing.T) {
		var gotForm map[string]string
		ts := newTokenServer(t, func(reqNo int, r *http.Request) TokenResponse {
			gotForm = tokenRequestForm(t, r)
			return TokenResponse{AccessToken: "tok", ExpiresIn: 60}
		})

		f, err := NewClientCredentialsFlow("id", "secret", ts.URL, nil)
		if err != nil {
			t.Fatalf("build flow: %v", err)
		}
		if _, err := f.Token(); err != nil {
			t.Fatalf("Token() error = %v", err)
		}
		if _, ok := gotForm["scope"]; ok {
			t.Errorf("scope sent without scopes: %v", gotForm)
		}
	})

	t.Run("token endpoint error surfaces the status", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, `{"error":"invalid_client"}`, http.StatusUnauthorized)
		}))
		defer server.Close()

		f, err := NewClientCredentialsFlow("id", "bad-secret", server.URL, nil)
		if err != nil {
			t.Fatalf("build flow: %v", err)
		}
		_, err = f.Token()
		if err == nil {
			t.Fatal("Token() should fail on a 401 token endpoint")
		}
		if !strings.Contains(err.Error(), "status 401") {
			t.Errorf("error = %v, want status 401", err)
		}
	})

	t.Run("non-json response fails cleanly", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("not json"))
		}))
		defer server.Close()

		f, err := NewClientCredentialsFlow("id", "secret", server.URL, nil)
		if err != nil {
			t.Fatalf("build flow: %v", err)
		}
		if _, err := f.Token(); err == nil {
			t.Fatal("Token() should fail on a non-JSON body")
		}
	})

	t.Run("response without access_token fails", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"token_type":"Bearer"}`))
		}))
		defer server.Close()

		f, err := NewClientCredentialsFlow("id", "secret", server.URL, nil)
		if err != nil {
			t.Fatalf("build flow: %v", err)
		}
		_, err = f.Token()
		if err == nil || !strings.Contains(err.Error(), "no access_token") {
			t.Errorf("error = %v, want missing access_token", err)
		}
	})

	t.Run("zero expires_in yields an immediately expired token", func(t *testing.T) {
		ts := newTokenServer(t, func(reqNo int, r *http.Request) TokenResponse {
			return TokenResponse{AccessToken: "short-lived", ExpiresIn: 0}
		})
		f, err := NewClientCredentialsFlow("id", "secret", ts.URL, nil)
		if err != nil {
			t.Fatalf("build flow: %v", err)
		}
		token, err := f.Token()
		if err != nil {
			t.Fatalf("Token() error = %v", err)
		}
		if !token.IsExpired() {
			t.Error("token with expires_in=0 should be treated as expired")
		}
	})

	t.Run("rate limiter rejects when the client account is locked", func(t *testing.T) {
		ts := newTokenServer(t, func(reqNo int, r *http.Request) TokenResponse {
			return TokenResponse{AccessToken: "tok", ExpiresIn: 3600}
		})
		f, err := NewClientCredentialsFlow("locked-client", "secret", ts.URL, nil)
		if err != nil {
			t.Fatalf("build flow: %v", err)
		}
		f.RateLimiter = NewOAuthRateLimiter()
		f.RateLimiter.Configure(1, time.Minute)
		f.RateLimiter.RecordFailedAttempt("locked-client") // 1 failure = lockout

		_, err = f.Token()
		if err == nil {
			t.Fatal("Token() should refuse a locked client account")
		}
		if ts.hits != 0 {
			t.Errorf("token endpoint hit %d times under lockout, want 0", ts.hits)
		}
	})
}
