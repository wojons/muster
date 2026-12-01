package builtin

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/wojons/muster/pkg/auth"
)

// oauth2RequestPathHarness hosts the two halves of an OAuth2-protected API
// for the REQUEST COMMAND tests: a token endpoint (mint counter) and the
// protected API. Mint #1 is "stale-token-1" — live by its expires_in, but
// stale at the API (the server-revoked-the-token-before-expiry case the
// expiry check cannot catch); the API answers 401 for it and 200 for any
// later mint.
type oauth2RequestPathHarness struct {
	tokenSrv *httptest.Server
	apiSrv   *httptest.Server

	mu         sync.Mutex
	tokenHits  int
	apiHits    int
	apiAuthLog []string // Authorization header per /api request
}

func newOAuth2RequestPathHarness(t *testing.T) *oauth2RequestPathHarness {
	t.Helper()
	h := &oauth2RequestPathHarness{}

	h.tokenSrv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h.mu.Lock()
		h.tokenHits++
		n := h.tokenHits
		h.mu.Unlock()

		if err := r.ParseForm(); err != nil {
			t.Errorf("token endpoint: parse form: %v", err)
		}
		if got := r.PostForm.Get("grant_type"); got != "client_credentials" {
			t.Errorf("token endpoint: grant_type = %q, want client_credentials", got)
		}
		token := fmt.Sprintf("stale-token-%d", n)
		if n > 1 {
			token = fmt.Sprintf("fresh-token-%d", n)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprintf(w, `{"access_token":%q,"token_type":"Bearer","expires_in":3600}`, token)
	}))
	t.Cleanup(h.tokenSrv.Close)

	h.apiSrv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h.mu.Lock()
		h.apiHits++
		h.apiAuthLog = append(h.apiAuthLog, r.Header.Get("Authorization"))
		authHeader := r.Header.Get("Authorization")
		h.mu.Unlock()

		if authHeader == "Bearer stale-token-1" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"invalid_token","error_description":"token revoked"}`))
			return
		}
		if authHeader == "" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"invalid_token","error_description":"no bearer token"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintf(w, `{"ok":true,"saw":%q}`, authHeader)
	}))
	t.Cleanup(h.apiSrv.Close)

	return h
}

func (h *oauth2RequestPathHarness) snapshot() (tokenHits, apiHits int, authLog []string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.tokenHits, h.apiHits, append([]string(nil), h.apiAuthLog...)
}

// TestHandleRequest_OAuth2RemintsOn401 drives the request command path
// (handleRequest — what `openapi-cli request … --auth NAME` executes) end
// to end against local mocks: the cached token is stale-but-format-valid,
// the API answers 401, the transport re-mints from the same source
// resolution used, and the single retry answers 200 — exactly two
// token-endpoint calls.
func TestHandleRequest_OAuth2RemintsOn401(t *testing.T) {
	auth.ResetOAuth2TokenSources()
	t.Cleanup(auth.ResetOAuth2TokenSources)

	h := newOAuth2RequestPathHarness(t)

	// The real token source over the mock endpoint, primed with the stale
	// token — the state production is in when resolution minted a token
	// the API has since revoked.
	flow, err := auth.NewClientCredentialsFlow("cc-client", "cc-secret", h.tokenSrv.URL, []string{"tasks.read"})
	require.NoError(t, err)
	source := auth.NewOAuth2TokenSource(flow)
	stale, err := source.Token() // mint #1: stale-token-1, cached
	require.NoError(t, err)
	require.Equal(t, "stale-token-1", stale.AccessToken)

	// Both request-command seams point at the same source, mirroring
	// production where resolution and transport share the registry entry.
	origResolve := resolveRequestCredential
	origSource := resolveRequestOAuth2Source
	resolveRequestCredential = func(name string) (auth.CredentialHeader, error) {
		return auth.CredentialHeader{
			Name:     "Authorization",
			Value:    "Bearer " + stale.AccessToken,
			Shielded: "Bearer ***",
		}, nil
	}
	resolveRequestOAuth2Source = func(name string) *auth.OAuth2TokenSource {
		return source
	}
	t.Cleanup(func() {
		resolveRequestCredential = origResolve
		resolveRequestOAuth2Source = origSource
	})

	err = handleRequest(nil, "GET", h.apiSrv.URL+"/api", nil, nil, "", false, 5*time.Second, "", "", "authsvc")
	require.NoError(t, err)

	tokenHits, apiHits, authLog := h.snapshot()
	require.Equal(t, 2, tokenHits, "want exactly 2 token-endpoint calls (initial mint + 401-driven re-mint)")
	require.Equal(t, 2, apiHits, "want the 401 call plus exactly one retry")
	require.Len(t, authLog, 2)
	require.Equal(t, "Bearer stale-token-1", authLog[0], "first call must carry the stale cached token")
	require.Equal(t, "Bearer fresh-token-2", authLog[1], "retry must carry the re-minted token")
}

// TestHandleRequest_OAuth2CachedTokenReusedAfterRemint proves the wiring
// shares one cache with resolution: a SECOND request in the same process
// rides the token the 401-driven re-mint produced — no new mint, 200
// immediately.
func TestHandleRequest_OAuth2CachedTokenReusedAfterRemint(t *testing.T) {
	auth.ResetOAuth2TokenSources()
	t.Cleanup(auth.ResetOAuth2TokenSources)

	h := newOAuth2RequestPathHarness(t)

	flow, err := auth.NewClientCredentialsFlow("cc-client", "cc-secret", h.tokenSrv.URL, nil)
	require.NoError(t, err)
	source := auth.NewOAuth2TokenSource(flow)
	_, err = source.Token()
	require.NoError(t, err)

	// Resolution reflects the live cache: the token the source currently
	// holds is what the header carries.
	origResolve := resolveRequestCredential
	origSource := resolveRequestOAuth2Source
	resolveRequestCredential = func(name string) (auth.CredentialHeader, error) {
		tok, tokErr := source.Token()
		require.NoError(t, tokErr)
		return auth.CredentialHeader{
			Name:     "Authorization",
			Value:    "Bearer " + tok.AccessToken,
			Shielded: "Bearer ***",
		}, nil
	}
	resolveRequestOAuth2Source = func(name string) *auth.OAuth2TokenSource {
		return source
	}
	t.Cleanup(func() {
		resolveRequestCredential = origResolve
		resolveRequestOAuth2Source = origSource
	})

	require.NoError(t, handleRequest(nil, "GET", h.apiSrv.URL+"/api", nil, nil, "", false, 5*time.Second, "", "", "authsvc"))
	require.NoError(t, handleRequest(nil, "GET", h.apiSrv.URL+"/api", nil, nil, "", false, 5*time.Second, "", "", "authsvc"))

	tokenHits, apiHits, authLog := h.snapshot()
	require.Equal(t, 2, tokenHits, "second request must not mint again")
	require.Equal(t, 3, apiHits)
	require.Equal(t, []string{
		"Bearer stale-token-1", // request 1: stale → 401
		"Bearer fresh-token-2", // request 1 retry: re-minted → 200
		"Bearer fresh-token-2", // request 2: cached re-minted token → 200
	}, authLog)
}

// TestHandleRequest_NonOAuth2CredentialDoesNotWrapTransport gates the
// wiring: a bearer credential gets no OAuth2 transport, so a 401 is
// surfaced as the command's status error instead of triggering a mint.
func TestHandleRequest_NonOAuth2CredentialDoesNotWrapTransport(t *testing.T) {
	auth.ResetOAuth2TokenSources()
	t.Cleanup(auth.ResetOAuth2TokenSources)

	var tokenHits int
	tokenSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tokenHits++
		_, _ = w.Write([]byte(`{"access_token":"should-never-mint","expires_in":3600}`))
	}))
	defer tokenSrv.Close()

	apiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer apiSrv.Close()

	origResolve := resolveRequestCredential
	origSource := resolveRequestOAuth2Source
	resolveRequestCredential = func(name string) (auth.CredentialHeader, error) {
		return auth.CredentialHeader{Name: "Authorization", Value: "Bearer static-secret", Shielded: "Bearer ***"}, nil
	}
	resolveRequestOAuth2Source = func(name string) *auth.OAuth2TokenSource {
		return nil // not an oauth2 credential — no grant config
	}
	t.Cleanup(func() {
		resolveRequestCredential = origResolve
		resolveRequestOAuth2Source = origSource
	})

	err := handleRequest(nil, "GET", apiSrv.URL, nil, nil, "", false, 5*time.Second, "", "", "bearersvc")
	require.Error(t, err)
	require.Contains(t, err.Error(), "status 401")
	require.Zero(t, tokenHits, "a bearer credential must never reach the token endpoint")
}
