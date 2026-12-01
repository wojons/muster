package auth

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// TestOAuth2CredentialConfigRoundTrip pins the stored-config lifecycle the
// CLI depends on: save → load → delete on the oauth2_credentials.json file
// in an isolated config dir.
func TestOAuth2CredentialConfigRoundTrip(t *testing.T) {
	dir := t.TempDir()

	if _, ok := LoadOAuth2CredentialConfig(dir, "authsvc"); ok {
		t.Fatal("empty config dir should report the credential as not configured")
	}

	cfg := OAuth2CredentialConfig{
		TokenURL: "https://auth.example.com/token",
		ClientID: "client-id-1",
		Scopes:   []string{"read", "write"},
		Grant:    "client_credentials",
	}
	if err := SaveOAuth2CredentialConfig(dir, "authsvc", cfg); err != nil {
		t.Fatalf("SaveOAuth2CredentialConfig: %v", err)
	}

	got, ok := LoadOAuth2CredentialConfig(dir, "authsvc")
	if !ok {
		t.Fatal("stored config not found after save")
	}
	if got.TokenURL != cfg.TokenURL || got.ClientID != cfg.ClientID || got.Grant != cfg.Grant {
		t.Errorf("loaded config = %+v, want %+v", got, cfg)
	}
	if len(got.Scopes) != 2 || got.Scopes[0] != "read" || got.Scopes[1] != "write" {
		t.Errorf("loaded scopes = %v, want [read write]", got.Scopes)
	}

	// A second credential must not clobber the first.
	other := OAuth2CredentialConfig{TokenURL: "https://other/token", ClientID: "client-2"}
	if err := SaveOAuth2CredentialConfig(dir, "other", other); err != nil {
		t.Fatalf("SaveOAuth2CredentialConfig(other): %v", err)
	}
	if _, ok := LoadOAuth2CredentialConfig(dir, "authsvc"); !ok {
		t.Error("first credential lost after saving a second")
	}

	// The file must not be world-readable: it names private token
	// endpoints and client IDs. Windows reports 0666 for any writable file
	// (no POSIX mode bits), so the exact-permission arm only holds on POSIX;
	// there the ACL is the collector's contract instead.
	if runtime.GOOS != "windows" {
		info, err := os.Stat(filepath.Join(dir, OAuth2CredentialFileName))
		if err != nil {
			t.Fatalf("stat config file: %v", err)
		}
		if perm := info.Mode().Perm(); perm&0077 != 0 {
			t.Errorf("config file permissions = %o, want no group/other access", perm)
		}
	}

	// Deleting removes exactly the named entry.
	if err := DeleteOAuth2CredentialConfig(dir, "authsvc"); err != nil {
		t.Fatalf("DeleteOAuth2CredentialConfig: %v", err)
	}
	if _, ok := LoadOAuth2CredentialConfig(dir, "authsvc"); ok {
		t.Error("deleted credential still configured")
	}
	if _, ok := LoadOAuth2CredentialConfig(dir, "other"); !ok {
		t.Error("sibling credential lost by delete")
	}

	// Deleting a missing entry is a no-op, matching removeCredentialMeta.
	if err := DeleteOAuth2CredentialConfig(dir, "ghost"); err != nil {
		t.Errorf("DeleteOAuth2CredentialConfig(missing) error = %v, want nil", err)
	}

	// Invalid saves are rejected before touching the file.
	if err := SaveOAuth2CredentialConfig(dir, "bad", OAuth2CredentialConfig{ClientID: "x"}); err == nil {
		t.Error("save without token URL should fail")
	}
}

// TestResolveOAuth2Credential drives the stored-config resolution path end
// to end against a local token endpoint: keychain secret + stored config →
// minted Authorization header.
func TestResolveOAuth2Credential(t *testing.T) {
	clearOAuth2SourceRegistry()
	defer clearOAuth2SourceRegistry()

	var mintForm map[string]string
	ts := newTokenServer(t, func(reqNo int, r *http.Request) TokenResponse {
		mintForm = tokenRequestForm(t, r)
		return TokenResponse{AccessToken: "resolved-token-1", TokenType: "Bearer", ExpiresIn: 3600}
	})

	dir := t.TempDir()
	kc := newMemKeychain()
	if err := kc.Set(credentialServiceName, "authsvc", "client-secret-1"); err != nil {
		t.Fatalf("seed keychain: %v", err)
	}
	// `auth add --type oauth2` records the credential in credentials.json
	// (name → type) and the grant config in oauth2_credentials.json; both
	// are needed for resolution to route to the mint path.
	if err := writeCredentialTypeForTest(t, dir, "authsvc", "oauth2"); err != nil {
		t.Fatalf("write credentials.json: %v", err)
	}
	if err := SaveOAuth2CredentialConfig(dir, "authsvc", OAuth2CredentialConfig{
		TokenURL: ts.URL,
		ClientID: "cc-client",
		Scopes:   []string{"api"},
		Grant:    "client_credentials",
	}); err != nil {
		t.Fatalf("save config: %v", err)
	}

	header, err := ResolveOAuth2Credential(kc, dir, "authsvc")
	if err != nil {
		t.Fatalf("ResolveOAuth2Credential: %v", err)
	}
	if header.Name != "Authorization" {
		t.Errorf("header name = %q, want Authorization", header.Name)
	}
	if header.Value != "Bearer resolved-token-1" {
		t.Errorf("header value = %q, want Bearer resolved-token-1", header.Value)
	}
	if header.Shielded != "Bearer ***" {
		t.Errorf("shielded = %q, want 'Bearer ***'", header.Shielded)
	}
	if mintForm["grant_type"] != "client_credentials" || mintForm["client_id"] != "cc-client" || mintForm["scope"] != "api" {
		t.Errorf("token request form = %v, want client_credentials grant for cc-client with scope api", mintForm)
	}
	if mintForm["client_secret"] != "client-secret-1" {
		t.Errorf("client_secret = %q, want the keychain secret", mintForm["client_secret"])
	}
	if strings.Contains(fmt.Sprintf("%v %v", header.Value, header.Shielded), "client-secret-1") {
		t.Error("client secret leaked into the credential header")
	}

	// The resolved header is what ResolveCredentialHeaderFrom returns for
	// an oauth2-typed credential — the seam every command execution path
	// uses for --auth.
	got, err := ResolveCredentialHeaderFrom(kc, dir, "authsvc")
	if err != nil {
		t.Fatalf("ResolveCredentialHeaderFrom(oauth2): %v", err)
	}
	if got.Value != "Bearer resolved-token-1" {
		t.Errorf("ResolveCredentialHeaderFrom value = %q, want the minted token", got.Value)
	}

	// A second resolution reuses the cached token: no new mint while the
	// cached one is live.
	hits := ts.hits
	if _, err := ResolveOAuth2Credential(kc, dir, "authsvc"); err != nil {
		t.Fatalf("second resolve: %v", err)
	}
	if ts.hits != hits {
		t.Errorf("second resolve minted again (token endpoint hits %d → %d)", hits, ts.hits)
	}
}

// TestResolveOAuth2Credential_ExpiryRemints proves the expiry-check
// refresh: a cached token the client sees as expired causes the next
// resolution to mint again — no API call needed to notice.
func TestResolveOAuth2Credential_ExpiryRemints(t *testing.T) {
	clearOAuth2SourceRegistry()
	defer clearOAuth2SourceRegistry()

	// The mock issues already-expired tokens (expires_in=0): every
	// resolution must mint afresh, never reuse.
	ts := newTokenServer(t, func(reqNo int, r *http.Request) TokenResponse {
		return TokenResponse{AccessToken: fmt.Sprintf("short-%d", reqNo), ExpiresIn: 0}
	})

	dir := t.TempDir()
	kc := newMemKeychain()
	_ = kc.Set(credentialServiceName, "authsvc", "secret")
	if err := SaveOAuth2CredentialConfig(dir, "authsvc", OAuth2CredentialConfig{
		TokenURL: ts.URL,
		ClientID: "cc-client",
	}); err != nil {
		t.Fatalf("save config: %v", err)
	}

	first, err := ResolveOAuth2Credential(kc, dir, "authsvc")
	if err != nil {
		t.Fatalf("first resolve: %v", err)
	}
	second, err := ResolveOAuth2Credential(kc, dir, "authsvc")
	if err != nil {
		t.Fatalf("second resolve: %v", err)
	}
	if ts.hits != 2 {
		t.Errorf("token endpoint hits = %d, want 2 (re-mint after expiry)", ts.hits)
	}
	if first.Value == second.Value {
		t.Errorf("expired token reused: %q", first.Value)
	}
}

// TestResolveOAuth2Credential_Errors pins the failure messages when the
// stored config or the keychain secret is missing.
func TestResolveOAuth2Credential_Errors(t *testing.T) {
	clearOAuth2SourceRegistry()
	defer clearOAuth2SourceRegistry()

	dir := t.TempDir()
	kc := newMemKeychain()

	if _, err := ResolveOAuth2Credential(kc, dir, "authsvc"); err == nil {
		t.Error("resolution without stored config should fail")
	} else if !strings.Contains(err.Error(), "has no oauth2 config") {
		t.Errorf("error = %v, want missing-config guidance", err)
	}

	// Config present but keychain secret missing.
	if err := SaveOAuth2CredentialConfig(dir, "authsvc", OAuth2CredentialConfig{
		TokenURL: "https://auth.example.com/token",
		ClientID: "id",
	}); err != nil {
		t.Fatalf("save config: %v", err)
	}
	_, err := ResolveOAuth2Credential(kc, dir, "authsvc")
	if err == nil {
		t.Error("resolution without keychain secret should fail")
	} else if !strings.Contains(err.Error(), "not found") || strings.Contains(err.Error(), "secret-") {
		t.Errorf("error = %v, want not-found without secret echo", err)
	}
}

// TestResolveCredentialHeaderFrom_OAuth2Routing pins the dispatch: a
// credential typed oauth2 resolves through the mint path (the static
// X-API-Key fallback must never send the client secret raw).
func TestResolveCredentialHeaderFrom_OAuth2Routing(t *testing.T) {
	clearOAuth2SourceRegistry()
	defer clearOAuth2SourceRegistry()

	// No token endpoint reachable — if the oauth2 branch is missed, the
	// client secret would be formatted as a header value instead of
	// erroring on the mint.
	dir := t.TempDir()
	kc := newMemKeychain()
	_ = kc.Set(credentialServiceName, "svc", "the-client-secret")
	if err := writeCredentialTypeForTest(t, dir, "svc", "oauth2"); err != nil {
		t.Fatalf("write credentials.json: %v", err)
	}

	if _, err := ResolveCredentialHeaderFrom(kc, dir, "svc"); err == nil {
		t.Fatal("oauth2 credential without config should fail via the mint path, not resolve as a static secret")
	} else if strings.Contains(err.Error(), "the-client-secret") {
		t.Errorf("error echoed the client secret: %v", err)
	}
}

// writeCredentialTypeForTest writes the credentials.json name→type map.
func writeCredentialTypeForTest(t *testing.T, dir, name, credType string) error {
	t.Helper()
	data := []byte(fmt.Sprintf(`{%q:%q}`, name, credType))
	return os.WriteFile(filepath.Join(dir, CredentialMetaFileName), data, 0600)
}

// TestOAuth2TokenSource_Invalidate pins the 401-recovery hook: after
// Invalidate the next Token mints again even though the dropped token was
// still live by its expires_at.
func TestOAuth2TokenSource_Invalidate(t *testing.T) {
	ts := newTokenServer(t, func(reqNo int, r *http.Request) TokenResponse {
		return TokenResponse{AccessToken: fmt.Sprintf("live-%d", reqNo), ExpiresIn: 3600}
	})
	f, err := NewClientCredentialsFlow("id", "secret", ts.URL, nil)
	if err != nil {
		t.Fatalf("build flow: %v", err)
	}
	source := NewOAuth2TokenSource(f)

	first, err := source.Token()
	if err != nil {
		t.Fatalf("first Token: %v", err)
	}
	reused, err := source.Token()
	if err != nil {
		t.Fatalf("cached Token: %v", err)
	}
	if first.AccessToken != reused.AccessToken || ts.hits != 1 {
		t.Errorf("live token not reused (hits=%d)", ts.hits)
	}

	source.Invalidate()
	next, err := source.Token()
	if err != nil {
		t.Fatalf("Token after invalidate: %v", err)
	}
	if ts.hits != 2 || next.AccessToken == first.AccessToken {
		t.Errorf("Invalidate did not force a re-mint (hits=%d)", ts.hits)
	}
	if time.Until(next.ExpiresAt) <= 0 {
		t.Error("re-minted token already expired")
	}
}
