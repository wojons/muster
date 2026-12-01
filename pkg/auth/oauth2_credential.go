package auth

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// OAuth2CredentialFileName is the metadata file `auth add --type oauth2`
// maintains (name → client-credentials config, e.g.
// {"authsvc":{"token_url":...,"client_id":...,"scopes":[...]}}). It sits
// beside credentials.json (the name→type map) in the CLI config dir; the
// client secret itself never lands here — it lives in the keychain under
// the same service/name pair every other credential type uses.
const OAuth2CredentialFileName = "oauth2_credentials.json"

// OAuth2CredentialConfig is the non-secret configuration of a stored
// OAuth2 client-credentials credential.
type OAuth2CredentialConfig struct {
	TokenURL string   `json:"token_url"`
	ClientID string   `json:"client_id"`
	Scopes   []string `json:"scopes,omitempty"`
	// Grant is the OAuth2 grant the credential resolves through. Only
	// the client-credentials grant is stored today; empty means
	// client_credentials for forward compatibility.
	Grant string `json:"grant,omitempty"`
}

// oauth2CredentialPath returns the config file path inside dir.
func oauth2CredentialPath(dir string) string {
	return filepath.Join(dir, OAuth2CredentialFileName)
}

// loadAllOAuth2CredentialConfigs reads the whole name→config map; a
// missing file yields an empty map (never an error) so resolution can
// produce a precise "not configured" message instead of failing on
// stale metadata.
func loadAllOAuth2CredentialConfigs(dir string) map[string]OAuth2CredentialConfig {
	cfgs := map[string]OAuth2CredentialConfig{}
	if dir == "" {
		return cfgs
	}
	data, err := os.ReadFile(oauth2CredentialPath(dir))
	if err != nil {
		return cfgs
	}
	if err := json.Unmarshal(data, &cfgs); err != nil {
		return map[string]OAuth2CredentialConfig{}
	}
	return cfgs
}

// LoadOAuth2CredentialConfig returns the stored config for name.
// found is false when the credential has no OAuth2 config.
func LoadOAuth2CredentialConfig(dir, name string) (OAuth2CredentialConfig, bool) {
	if dir == "" || name == "" {
		return OAuth2CredentialConfig{}, false
	}
	cfg, ok := loadAllOAuth2CredentialConfigs(dir)[name]
	return cfg, ok
}

// SaveOAuth2CredentialConfig records name→config, preserving other entries.
func SaveOAuth2CredentialConfig(dir, name string, cfg OAuth2CredentialConfig) error {
	if strings.TrimSpace(dir) == "" {
		return fmt.Errorf("config dir is empty: cannot store oauth2 credential config")
	}
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("credential name is empty: cannot store oauth2 credential config")
	}
	if strings.TrimSpace(cfg.TokenURL) == "" {
		return fmt.Errorf("token URL is required to store an oauth2 credential")
	}
	cfgs := loadAllOAuth2CredentialConfigs(dir)
	cfgs[name] = cfg
	data, err := json.MarshalIndent(cfgs, "", "  ")
	if err != nil {
		return err
	}
	path := oauth2CredentialPath(dir)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

// DeleteOAuth2CredentialConfig removes name from the config map. A
// missing entry is not an error, matching removeCredentialMeta's behavior
// for credentials.json.
func DeleteOAuth2CredentialConfig(dir, name string) error {
	if dir == "" || name == "" {
		return nil
	}
	cfgs := loadAllOAuth2CredentialConfigs(dir)
	if _, ok := cfgs[name]; !ok {
		return nil
	}
	delete(cfgs, name)
	data, err := json.MarshalIndent(cfgs, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(oauth2CredentialPath(dir), data, 0600)
}

// ── token source: mint once, reuse until expiry ─────────────────────────

// OAuth2TokenSource mints tokens through a ClientCredentialsFlow and
// caches the current token, re-minting only when the cached one has
// expired (IsExpired's 60s grace applies). Invalidate drops the cache so
// the next Token call mints afresh — the hook the 401-driven retry in
// OAuth2Transport uses when a server rejects a still-live token.
type OAuth2TokenSource struct {
	flow  *ClientCredentialsFlow
	mu    sync.Mutex
	token *Token
}

// NewOAuth2TokenSource wraps the flow in a caching token source.
func NewOAuth2TokenSource(flow *ClientCredentialsFlow) *OAuth2TokenSource {
	return &OAuth2TokenSource{flow: flow}
}

// Token returns the cached token when it is still live, minting a new one
// otherwise. At most one mint happens per call, so a server issuing
// immediately-expired tokens surfaces as a 401 on first use and heals via
// the transport's retry rather than mint-looping here.
func (ts *OAuth2TokenSource) Token() (*Token, error) {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	if ts.token != nil && !ts.token.IsExpired() {
		return ts.token, nil
	}
	token, err := ts.flow.Token()
	if err != nil {
		return nil, err
	}
	ts.token = token
	return token, nil
}

// Invalidate drops the cached token so the next Token call re-mints.
func (ts *OAuth2TokenSource) Invalidate() {
	ts.mu.Lock()
	defer ts.mu.Unlock()
	ts.token = nil
}

// oauth2SourceRegistry shares one token source per (config dir, credential
// name) within a process, so repeated resolution of the same credential —
// request command, generated commands, reloaded commands — reuses the
// cached token instead of minting per call.
var oauth2SourceRegistry sync.Map

// oauth2SourceKey namespaces registry entries by dir and name.
func oauth2SourceKey(dir, name string) string {
	return dir + "\x00" + name
}

// clearOAuth2SourceRegistry empties the registry (tests only).
func clearOAuth2SourceRegistry() {
	oauth2SourceRegistry.Range(func(key, _ any) bool {
		oauth2SourceRegistry.Delete(key)
		return true
	})
}

// ResetOAuth2TokenSources drops every cached OAuth2 token source, so the
// next resolution mints afresh. It exists for tests in other packages
// (the CLI command tests) that seed isolated config dirs and must not
// inherit sources cached against earlier, different token endpoints.
func ResetOAuth2TokenSources() {
	clearOAuth2SourceRegistry()
}

// StoredOAuth2TokenSource returns the process-shared token source backing
// the named stored oauth2 credential so several surfaces — credential
// resolution (Authorization headers) and the request command's transport
// wrapping (401 re-mint-and-retry) — drive ONE cache, and a re-mint on
// either side is visible to the other. It returns (nil, nil) when the
// credential has no oauth2 grant config (i.e. it is not an oauth2
// credential); errors cover a present-but-broken config or a missing
// keychain secret, and never echo the secret.
func StoredOAuth2TokenSource(kc Keychain, dir, name string) (*OAuth2TokenSource, error) {
	key := oauth2SourceKey(dir, name)
	if cached, ok := oauth2SourceRegistry.Load(key); ok {
		if ts, ok := cached.(*OAuth2TokenSource); ok && ts != nil {
			return ts, nil
		}
	}

	cfg, ok := LoadOAuth2CredentialConfig(dir, name)
	if !ok || strings.TrimSpace(cfg.TokenURL) == "" {
		return nil, nil
	}

	secret, err := kc.Get(credentialServiceName, name)
	if err != nil {
		if err == ErrNotFound {
			return nil, fmt.Errorf(
				"credential %q not found: add it first with 'auth add --name %s --type oauth2 --token-url <url> --client-id <id> --client-secret <secret>'",
				name, name)
		}
		return nil, fmt.Errorf("read credential %q: %w", name, err)
	}

	flow, err := NewClientCredentialsFlow(cfg.ClientID, secret, cfg.TokenURL, cfg.Scopes)
	if err != nil {
		return nil, fmt.Errorf("credential %q: %w", name, err)
	}
	ts := NewOAuth2TokenSource(flow)
	oauth2SourceRegistry.Store(key, ts)
	return ts, nil
}

// ResolveOAuth2Credential drives a stored OAuth2 client-credentials
// credential: it loads the stored config, fetches the client secret from
// the keychain, mints (or reuses) a token via ClientCredentialsFlow and
// formats it as the credential's Authorization header. Errors never echo
// the secret. It is the oauth2 branch of ResolveCredentialHeaderFrom, so
// every surface that resolves stored credentials (request command,
// generated commands, reloaded commands) reaches it through the same
// --auth NAME entry point as the other credential types.
func ResolveOAuth2Credential(kc Keychain, dir, name string) (CredentialHeader, error) {
	source, err := StoredOAuth2TokenSource(kc, dir, name)
	if err != nil {
		return CredentialHeader{}, err
	}
	if source == nil {
		return CredentialHeader{}, fmt.Errorf(
			"credential %q has no oauth2 config: re-add it with 'auth add --name %s --type oauth2 --token-url <url> --client-id <id> --client-secret <secret>'",
			name, name)
	}

	token, err := source.Token()
	if err != nil {
		return CredentialHeader{}, fmt.Errorf("mint token for credential %q: %w", name, err)
	}

	tokenType := strings.TrimSpace(token.TokenType)
	if tokenType == "" {
		tokenType = "Bearer"
	}
	value := tokenType + " " + token.AccessToken
	return CredentialHeader{
		Name:     "Authorization",
		Value:    value,
		Shielded: tokenType + " ***",
	}, nil
}
