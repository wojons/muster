package auth

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

// oauth2TestServer hosts both halves of an OAuth2-protected API on one
// local httptest server: a token endpoint and the protected resource.
//
// The token endpoint mints "tok-<n>" for the n-th mint. The FIRST mint is
// deliberately issued already expired (expires_in=0) — simulating a token
// whose lifetime ended between minting and use (short-lived tokens,
// clock skew). Later mints are live for an hour.
//
// The protected endpoint validates the bearer token: any token the token
// endpoint minted is accepted EXCEPT it answers 401 for expired ones —
// modelled by rejecting the first mint ("tok-1"), the only token the mock
// ever issues expired. Every other minted token gets a 200.
type oauth2TestServer struct {
	*httptest.Server
	mu        sync.Mutex
	tokenHits int // token endpoint requests handled
	apiHits   int // protected-endpoint requests handled
}

func newOAuth2TestServer(t *testing.T) *oauth2TestServer {
	t.Helper()
	ts := &oauth2TestServer{}
	ts.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token":
			ts.mu.Lock()
			ts.tokenHits++
			n := ts.tokenHits
			ts.mu.Unlock()

			if err := r.ParseForm(); err != nil {
				t.Errorf("token endpoint: parse form: %v", err)
			}
			if got := r.PostForm.Get("grant_type"); got != "client_credentials" {
				t.Errorf("token endpoint: grant_type = %q, want client_credentials", got)
			}

			resp := map[string]any{"access_token": fmt.Sprintf("tok-%d", n), "token_type": "Bearer"}
			if n == 1 {
				resp["expires_in"] = 0 // first mint is issued already expired
			} else {
				resp["expires_in"] = 3600
			}
			body, err := json.Marshal(resp)
			if err != nil {
				t.Errorf("token endpoint: marshal response: %v", err)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(body)

		case "/api":
			ts.mu.Lock()
			ts.apiHits++
			ts.mu.Unlock()

			auth := r.Header.Get("Authorization")
			if auth == "Bearer tok-1" {
				// The expired token: rejected exactly as a real resource
				// server rejects a token whose lifetime has ended.
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"error":"invalid_token","error_description":"token expired"}`))
				return
			}
			if auth == "" || !startsWithBearer(auth) {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"error":"invalid_token","error_description":"no bearer token"}`))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok":true,"saw":"` + auth + `"}`))

		default:
			t.Errorf("unexpected path %q", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(ts.Close)
	return ts
}

func startsWithBearer(v string) bool {
	return len(v) > 7 && v[:7] == "Bearer "
}

// TestOAuth2ClientCredentialsIntegration is the board-row acceptance
// scenario end to end against a local mock:
//
//	token request      → 200 (token minted)
//	call w/ EXPIRED token → 401 from the protected API
//	client re-mints       → retried call 200
//
// The client is OAuth2Transport wrapping an OAuth2TokenSource over
// ClientCredentialsFlow — exactly the components the stored-credential
// resolution path drives for `--type oauth2` credentials.
func TestOAuth2ClientCredentialsIntegration(t *testing.T) {
	ts := newOAuth2TestServer(t)

	flow, err := NewClientCredentialsFlow("integration-client", "integration-secret", ts.URL+"/token", []string{"tasks.read"})
	if err != nil {
		t.Fatalf("build flow: %v", err)
	}
	client := &http.Client{Transport: &OAuth2Transport{
		Base:   http.DefaultTransport,
		Source: NewOAuth2TokenSource(flow),
	}}

	// 1) Call the OAuth2-protected API. The source mints (token endpoint
	//    returns 200), the mock's first mint is expired, so the API
	//    answers 401; the transport invalidates, re-mints (second 200
	//    from the token endpoint) and retries the API call → 200.
	resp, err := client.Get(ts.URL + "/api")
	if err != nil {
		t.Fatalf("GET /api: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api status = %d, want 200 after 401-driven re-mint", resp.StatusCode)
	}

	ts.mu.Lock()
	tokenHits, apiHits := ts.tokenHits, ts.apiHits
	ts.mu.Unlock()
	if tokenHits != 2 {
		t.Errorf("token endpoint hits = %d, want 2 (initial mint + re-mint after 401)", tokenHits)
	}
	if apiHits != 2 {
		t.Errorf("api hits = %d, want 2 (expired-token call + retried call)", apiHits)
	}

	// 2) A follow-up call rides the cached live token: no new mint, API
	//    200 directly.
	resp2, err := client.Get(ts.URL + "/api")
	if err != nil {
		t.Fatalf("second GET /api: %v", err)
	}
	defer func() { _ = resp2.Body.Close() }()
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("second GET /api status = %d, want 200 from cached token", resp2.StatusCode)
	}
	ts.mu.Lock()
	tokenHits2, apiHits2 := ts.tokenHits, ts.apiHits
	ts.mu.Unlock()
	if tokenHits2 != tokenHits {
		t.Errorf("cached follow-up minted again (token hits %d → %d)", tokenHits, tokenHits2)
	}
	if apiHits2 != apiHits+1 {
		t.Errorf("api hits = %d, want %d", apiHits2, apiHits+1)
	}
}

// TestOAuth2ClientCredentialsIntegration_ExplicitHeaderWins keeps the
// documented precedence: an explicitly set Authorization header is passed
// through and the token source is not consulted on the wire.
func TestOAuth2ClientCredentialsIntegration_ExplicitHeaderWins(t *testing.T) {
	ts := newOAuth2TestServer(t)

	flow, err := NewClientCredentialsFlow("integration-client", "integration-secret", ts.URL+"/token", nil)
	if err != nil {
		t.Fatalf("build flow: %v", err)
	}
	client := &http.Client{Transport: &OAuth2Transport{
		Source: NewOAuth2TokenSource(flow),
	}}

	req, err := http.NewRequest(http.MethodGet, ts.URL+"/api", nil)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer manual-override")

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("GET /api: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api status = %d, want 200 for the explicit header", resp.StatusCode)
	}
	ts.mu.Lock()
	tokenHits := ts.tokenHits
	ts.mu.Unlock()
	if tokenHits != 0 {
		t.Errorf("token endpoint hits = %d, want 0 (an explicit Authorization header must bypass the token source entirely)", tokenHits)
	}
}
