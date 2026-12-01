package builtin

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
	"github.com/wojons/muster/pkg/auth"
	"github.com/wojons/muster/pkg/config"
)

// stubKeychain is an in-memory Keychain stub for the auth command tests,
// so no test touches the platform keychain.
type stubKeychain struct {
	store map[string]string
}

func newStubKeychain() *stubKeychain {
	return &stubKeychain{store: map[string]string{}}
}

func (s *stubKeychain) Set(service, account, password string) error {
	s.store[service+"\x00"+account] = password
	return nil
}

func (s *stubKeychain) Get(service, account string) (string, error) {
	if v, ok := s.store[service+"\x00"+account]; ok {
		return v, nil
	}
	return "", auth.ErrNotFound
}

func (s *stubKeychain) Delete(service, account string) error {
	delete(s.store, service+"\x00"+account)
	return nil
}

func (s *stubKeychain) List(service string) ([]auth.Account, error) { return nil, nil }

// stubAuthKeychain points newAuthKeychain at an in-memory stub for the
// duration of the test.
func stubAuthKeychain(t *testing.T) *stubKeychain {
	t.Helper()
	kc := newStubKeychain()
	orig := newAuthKeychain
	newAuthKeychain = func() (auth.Keychain, error) { return kc, nil }
	t.Cleanup(func() { newAuthKeychain = orig })
	return kc
}

// newTestAuthCommand builds the auth command against an isolated config
// dir with the keychain stubbed.
func newTestAuthCommand(t *testing.T) (authCmd *cobra.Command, kc *stubKeychain, cfgDir string) {
	t.Helper()
	kc = stubAuthKeychain(t)
	cfg := &config.Config{ConfigDir: t.TempDir()}
	cmd := newAuthCommand(cfg)
	out := &bytes.Buffer{}
	cmd.SetOut(out)
	cmd.SetErr(&bytes.Buffer{})
	return cmd, kc, cfg.ConfigDir
}

var errAuthAddNotFound = errors.New("auth add subcommand not found")

// findAuthAdd locates the `add` subcommand under the auth command.
func findAuthAdd(authCmd *cobra.Command) (*cobra.Command, error) {
	for _, c := range authCmd.Commands() {
		if c.Name() == "add" {
			return c, nil
		}
	}
	return nil, errAuthAddNotFound
}

// TestAuthAddOAuth2StoresConfig drives `auth add --type oauth2` end to end:
// the command stores the client secret in the keychain, the type in
// credentials.json and the grant config in oauth2_credentials.json — the
// config a generated command later consumes to fetch a token.
func TestAuthAddOAuth2StoresConfig(t *testing.T) {
	var mintForm url.Values
	tokenSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = r.ParseForm()
		mintForm = r.PostForm
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"cli-minted-token","token_type":"Bearer","expires_in":3600}`))
	}))
	defer tokenSrv.Close()

	cmd, kc, cfgDir := newTestAuthCommand(t)
	if _, err := findAuthAdd(cmd); err != nil {
		t.Fatalf("find auth add: %v", err)
	}

	cmd.SetArgs([]string{
		"add",
		"--name", "authsvc",
		"--type", "oauth2",
		"--token-url", tokenSrv.URL,
		"--client-id", "cc-client",
		"--client-secret", "cc-secret",
		"--scope", "tasks.read",
		"--scope", "tasks.write",
	})
	require.NoError(t, cmd.Execute())

	// Keychain: the client secret, keyed like every other credential type.
	require.Equal(t, "cc-secret", kc.store[authServiceName+"\x00authsvc"])

	// credentials.json: name → oauth2, driving resolution to the mint path.
	typeData, err := os.ReadFile(filepath.Join(cfgDir, auth.CredentialMetaFileName))
	require.NoError(t, err)
	var types map[string]string
	require.NoError(t, json.Unmarshal(typeData, &types))
	require.Equal(t, "oauth2", types["authsvc"])

	// oauth2_credentials.json: the non-secret grant config.
	cfgData, err := os.ReadFile(filepath.Join(cfgDir, auth.OAuth2CredentialFileName))
	require.NoError(t, err)
	var cfgs map[string]auth.OAuth2CredentialConfig
	require.NoError(t, json.Unmarshal(cfgData, &cfgs))
	require.Contains(t, cfgs, "authsvc")
	require.Equal(t, tokenSrv.URL, cfgs["authsvc"].TokenURL)
	require.Equal(t, "cc-client", cfgs["authsvc"].ClientID)
	require.Equal(t, []string{"tasks.read", "tasks.write"}, cfgs["authsvc"].Scopes)
	require.Equal(t, "client_credentials", cfgs["authsvc"].Grant)
	// The client secret never lands in the config file.
	require.NotContains(t, string(cfgData), "cc-secret")

	// Acceptance: the stored config is what a generated command uses to
	// fetch a token — resolve the credential the way the request command,
	// generated commands and reloaded commands all do, and observe the
	// token endpoint being hit with the stored grant config and the
	// minted token coming back as the Authorization header.
	auth.ResetOAuth2TokenSources()
	header, err := auth.ResolveCredentialHeaderFrom(kc, cfgDir, "authsvc")
	require.NoError(t, err)
	require.Equal(t, "Authorization", header.Name)
	require.Equal(t, "Bearer cli-minted-token", header.Value)
	require.Equal(t, "Bearer ***", header.Shielded)
	require.Equal(t, "client_credentials", mintForm.Get("grant_type"))
	require.Equal(t, "cc-client", mintForm.Get("client_id"))
	require.Equal(t, "tasks.read tasks.write", mintForm.Get("scope"))
	require.Equal(t, "cc-secret", mintForm.Get("client_secret"))
}

// TestAuthAddOAuth2Validation pins the required flags for --type oauth2:
// a config missing the token URL or client ID fails before anything is
// stored. Each subtest builds a fresh command — cobra flags persist their
// parsed values across Execute calls on one command.
func TestAuthAddOAuth2Validation(t *testing.T) {
	t.Run("missing token url", func(t *testing.T) {
		cmd, kc, cfgDir := newTestAuthCommand(t)
		cmd.SetArgs([]string{"add", "--name", "x", "--type", "oauth2", "--client-id", "id", "--client-secret", "s"})
		err := cmd.Execute()
		require.Error(t, err)
		require.Contains(t, err.Error(), "--token-url is required")
		require.Empty(t, kc.store)
		require.NoFileExists(t, filepath.Join(cfgDir, auth.OAuth2CredentialFileName))
	})

	t.Run("missing client id", func(t *testing.T) {
		cmd, kc, cfgDir := newTestAuthCommand(t)
		cmd.SetArgs([]string{"add", "--name", "x", "--type", "oauth2", "--token-url", "https://auth.example.com/token", "--client-secret", "s"})
		err := cmd.Execute()
		require.Error(t, err)
		require.Contains(t, err.Error(), "--client-id is required")
		require.Empty(t, kc.store)
		require.NoFileExists(t, filepath.Join(cfgDir, auth.OAuth2CredentialFileName))
	})
}

// captureAuthStdout redirects os.Stdout for the duration of fn and returns
// what was written — needed because the auth commands print with
// fmt.Printf, not the cobra output writer. (Named separately from the
// audit package's captureStdout, whose signature differs.)
func captureAuthStdout(t *testing.T, fn func()) string {
	t.Helper()
	orig := os.Stdout
	r, w, err := os.Pipe()
	require.NoError(t, err)
	os.Stdout = w
	defer func() { os.Stdout = orig }()

	fn()
	require.NoError(t, w.Close())

	out, err := io.ReadAll(r)
	require.NoError(t, err)
	return string(out)
}

// TestAuthListShowsOAuth2Type keeps `auth list` truthful for the new type.
func TestAuthListShowsOAuth2Type(t *testing.T) {
	cmd, _, _ := newTestAuthCommand(t)

	cmd.SetArgs([]string{
		"add", "--name", "svc", "--type", "oauth2",
		"--token-url", "https://auth.example.com/token",
		"--client-id", "id", "--client-secret", "secret",
	})
	require.NoError(t, cmd.Execute())

	listed := captureAuthStdout(t, func() {
		cmd.SetArgs([]string{"list"})
		require.NoError(t, cmd.Execute())
	})
	require.Contains(t, listed, "svc	oauth2")
}

// TestAuthRemoveCleansOAuth2Config proves `auth remove` also drops the
// oauth2 grant config, leaving no resolution-able residue.
func TestAuthRemoveCleansOAuth2Config(t *testing.T) {
	cmd, _, cfgDir := newTestAuthCommand(t)

	cmd.SetArgs([]string{
		"add", "--name", "svc", "--type", "oauth2",
		"--token-url", "https://auth.example.com/token",
		"--client-id", "id", "--client-secret", "secret",
	})
	require.NoError(t, cmd.Execute())
	_, ok := auth.LoadOAuth2CredentialConfig(cfgDir, "svc")
	require.True(t, ok)

	cmd.SetArgs([]string{"remove", "svc"})
	require.NoError(t, cmd.Execute())
	_, ok = auth.LoadOAuth2CredentialConfig(cfgDir, "svc")
	require.False(t, ok)
}

// TestAuthAddOtherTypesUnchanged guards the fence: api-key/bearer/basic
// keep their exact storage behavior — the secret in the keychain, the
// type in credentials.json, and NO oauth2 grant config file.
func TestAuthAddOtherTypesUnchanged(t *testing.T) {
	cmd, kc, cfgDir := newTestAuthCommand(t)

	cmd.SetArgs([]string{"add", "--name", "k", "--type", "api-key", "--value", "sk-1"})
	require.NoError(t, cmd.Execute())
	require.Equal(t, "sk-1", kc.store[authServiceName+"\x00k"])

	typeData, err := os.ReadFile(filepath.Join(cfgDir, auth.CredentialMetaFileName))
	require.NoError(t, err)
	require.Contains(t, string(typeData), "api-key")
	_, ok := auth.LoadOAuth2CredentialConfig(cfgDir, "k")
	require.False(t, ok, "non-oauth2 credential must not get an oauth2 grant config")
}
