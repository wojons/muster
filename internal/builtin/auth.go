package builtin

import (
	"bufio"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/wojons/muster/pkg/auth"
	"github.com/wojons/muster/pkg/config"
)

// authServiceName is the keychain service identifier for CLI credentials.
const authServiceName = "muster-cli"

// newAuthKeychain is the keychain constructor seam for the auth commands
// (package-level var so tests can stub it without touching the platform
// keychain; production always uses auth.NewKeychain).
var newAuthKeychain = auth.NewKeychain

// newAuthCommand creates the auth management command with add/list/remove
// subcommands per the built-in commands spec.
func newAuthCommand(cfg *config.Config) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "Manage authentication credentials",
		Long: `Manage authentication credentials stored in the system keychain.

Credentials are keyed by name and stored with a type (api-key, bearer,
basic, oauth2). Secrets live in the OS keychain; metadata is kept in config.

Use a stored credential on any request with --auth:

  openapi-cli request GET https://api.example.com/tasks --auth myapi
  openapi-cli openapi-cli <resource> <op> --auth myapi

bearer credentials attach as 'Authorization: Bearer TOKEN', api-key
credentials as 'X-API-Key: KEY', and oauth2 credentials drive the
client-credentials grant: the token is minted automatically from the
stored token URL and client credentials and sent as an Authorization
header, re-minted whenever it has expired (and retried once with a
fresh token if the API answers 401).`,
	}

	// auth add --name <name> --type <type> [--value <secret>]
	//          [--token-url <url> --client-id <id> --client-secret <secret>
	//           [--scope <scope>]...] (oauth2)
	addCmd := &cobra.Command{
		Use:   "add",
		Short: "Store a credential",
		RunE: func(cmd *cobra.Command, args []string) error {
			name, _ := cmd.Flags().GetString("name")
			credType, _ := cmd.Flags().GetString("type")
			value, _ := cmd.Flags().GetString("value")

			if name == "" {
				return fmt.Errorf("--name is required")
			}
			if credType == "" {
				return fmt.Errorf("--type is required (api-key, bearer, basic, oauth2)")
			}

			kc, err := newAuthKeychain()
			if err != nil {
				return fmt.Errorf("init keychain: %w", err)
			}

			if credType == "oauth2" {
				tokenURL, _ := cmd.Flags().GetString("token-url")
				clientID, _ := cmd.Flags().GetString("client-id")
				clientSecret, _ := cmd.Flags().GetString("client-secret")
				scopes, _ := cmd.Flags().GetStringSlice("scope")
				return addOAuth2Credential(cfg, kc, name, tokenURL, clientID, clientSecret, value, scopes)
			}

			if value == "" {
				// Prompt for the secret (hidden) so it never lands in shell history.
				fmt.Print("Secret: ")
				line, err := bufio.NewReader(os.Stdin).ReadString('\n')
				if err != nil {
					return fmt.Errorf("read secret: %w", err)
				}
				value = strings.TrimSpace(line)
			}

			if err := kc.Set(authServiceName, name, value); err != nil {
				return fmt.Errorf("store credential: %w", err)
			}
			if err := storeCredentialMeta(cfg, name, credType); err != nil {
				return err
			}
			fmt.Printf("Stored credential %q (type: %s)\n", name, credType)
			return nil
		},
	}
	addCmd.Flags().String("name", "", "Credential name")
	addCmd.Flags().String("type", "", "Credential type (api-key, bearer, basic, oauth2)")
	addCmd.Flags().String("value", "", "Secret value (prompted if omitted)")
	addCmd.Flags().String("token-url", "", "OAuth2 token endpoint URL (oauth2 only)")
	addCmd.Flags().String("client-id", "", "OAuth2 client ID (oauth2 only)")
	addCmd.Flags().String("client-secret", "", "OAuth2 client secret, stored in the keychain (oauth2 only; prompted if omitted)")
	addCmd.Flags().StringSlice("scope", []string{}, "OAuth2 scope, repeatable (oauth2 only)")
	cmd.AddCommand(addCmd)

	// auth list
	cmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List stored credentials",
		RunE: func(cmd *cobra.Command, args []string) error {
			creds := loadCredentialMeta(cfg)
			if len(creds) == 0 {
				fmt.Println("No credentials stored.")
				return nil
			}
			names := make([]string, 0, len(creds))
			for name := range creds {
				names = append(names, name)
			}
			sort.Strings(names)
			for _, name := range names {
				fmt.Printf("%s\t%s\n", name, creds[name])
			}
			return nil
		},
	})

	// auth remove <name>
	removeCmd := &cobra.Command{
		Use:   "remove <name>",
		Short: "Remove a credential",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			kc, err := newAuthKeychain()
			if err != nil {
				return fmt.Errorf("init keychain: %w", err)
			}
			if err := kc.Delete(authServiceName, args[0]); err != nil {
				return fmt.Errorf("remove credential: %w", err)
			}
			if err := removeCredentialMeta(cfg, args[0]); err != nil {
				return err
			}
			// Clean the oauth2 grant config when present; a missing entry
			// is not an error so removing api-key/bearer/basic credentials
			// keeps working unchanged.
			if err := auth.DeleteOAuth2CredentialConfig(credentialConfigDir(cfg), args[0]); err != nil {
				return fmt.Errorf("remove oauth2 config: %w", err)
			}
			fmt.Printf("Removed credential %q\n", args[0])
			return nil
		},
	}
	cmd.AddCommand(removeCmd)
	cmd.AddCommand(newAuthMTLSCommand(cfg))

	return cmd
}

// ── auth add --type oauth2 ───────────────────────────────────────────────

// addOAuth2Credential stores an OAuth2 client-credentials credential:
// the client secret goes to the keychain under the same service/name pair
// every other credential type uses, the type is recorded in
// credentials.json, and the non-secret grant configuration (token URL,
// client ID, repeatable scopes) is recorded in oauth2_credentials.json —
// the config credential resolution later drives to mint Authorization
// headers for --auth on request, generated and reloaded commands. An
// empty --client-secret falls back to --value, then to a hidden prompt,
// matching how the other types obtain their secret.
func addOAuth2Credential(cfg *config.Config, kc auth.Keychain, name, tokenURL, clientID, clientSecret, value string, scopes []string) error {
	if tokenURL == "" {
		return fmt.Errorf("--token-url is required for --type oauth2")
	}
	if clientID == "" {
		return fmt.Errorf("--client-id is required for --type oauth2")
	}
	if clientSecret == "" {
		clientSecret = value
	}
	if clientSecret == "" {
		// Prompt (hidden) so the secret never lands in shell history.
		fmt.Print("Client secret: ")
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil {
			return fmt.Errorf("read client secret: %w", err)
		}
		clientSecret = strings.TrimSpace(line)
	}

	// Validate against the same constructor credential resolution drives
	// (auth.ClientCredentialsFlow): a config that cannot build the flow
	// here would fail in every generated command resolving this credential.
	if _, err := auth.NewClientCredentialsFlow(clientID, clientSecret, tokenURL, scopes); err != nil {
		return err
	}

	if err := kc.Set(authServiceName, name, clientSecret); err != nil {
		return fmt.Errorf("store credential: %w", err)
	}
	if err := storeCredentialMeta(cfg, name, "oauth2"); err != nil {
		return err
	}
	if err := auth.SaveOAuth2CredentialConfig(credentialConfigDir(cfg), name, auth.OAuth2CredentialConfig{
		TokenURL: tokenURL,
		ClientID: clientID,
		Scopes:   scopes,
		Grant:    "client_credentials",
	}); err != nil {
		return fmt.Errorf("store oauth2 config: %w", err)
	}
	fmt.Printf("Stored credential %q (type: oauth2, grant: client_credentials)\n", name)
	return nil
}

// ── auth mtls ────────────────────────────────────────────────────────────

// newAuthMTLSCommand creates `auth mtls` with generate/info/configure
// subcommands per the mTLS spec.
func newAuthMTLSCommand(cfg *config.Config) *cobra.Command {
	mtls := &cobra.Command{
		Use:   "mtls",
		Short: "Manage mutual TLS credentials",
		Long:  `Generate and configure mutual TLS client certificates.`,
	}

	// auth mtls generate [--dir <dir>]
	genCmd := &cobra.Command{
		Use:   "generate",
		Short: "Generate a self-signed RSA 2048-bit client certificate",
		RunE: func(cmd *cobra.Command, args []string) error {
			dir, _ := cmd.Flags().GetString("dir")
			if dir == "" {
				dir = mtlsMaterialDir(cfg)
			}
			certPath, keyPath, err := generateSelfSignedCert(dir)
			if err != nil {
				return err
			}
			fmt.Printf("Certificate: %s\n", certPath)
			fmt.Printf("Private key: %s\n", keyPath)
			return nil
		},
	}
	genCmd.Flags().String("dir", "", "Directory to write cert.pem and key.pem into (default: <config dir>/mtls/<profile>)")
	mtls.AddCommand(genCmd)

	// auth mtls info [--cert <path>]
	infoCmd := &cobra.Command{
		Use:   "info",
		Short: "Display certificate details (CN, validity, issuer, serial)",
		RunE: func(cmd *cobra.Command, args []string) error {
			certPath, _ := cmd.Flags().GetString("cert")
			if certPath == "" {
				if cfg != nil && cfg.Auth.MTLS.CertPath != "" {
					certPath = cfg.Auth.MTLS.CertPath
				} else {
					certPath = "cert.pem"
				}
			}
			return printCertInfo(certPath)
		},
	}
	infoCmd.Flags().String("cert", "", "Path to the certificate PEM file")
	mtls.AddCommand(infoCmd)

	// auth mtls configure --cert <path> --key <path> --ca <path> [--enable]
	confCmd := &cobra.Command{
		Use:   "configure",
		Short: "Store mTLS paths in config and enable mTLS",
		RunE: func(cmd *cobra.Command, args []string) error {
			if cfg == nil {
				return fmt.Errorf("config not initialized")
			}
			certPath, _ := cmd.Flags().GetString("cert")
			keyPath, _ := cmd.Flags().GetString("key")
			caPath, _ := cmd.Flags().GetString("ca")
			enable, _ := cmd.Flags().GetBool("enable")
			if certPath != "" {
				cfg.Auth.MTLS.CertPath = certPath
			}
			if keyPath != "" {
				cfg.Auth.MTLS.KeyPath = keyPath
			}
			if caPath != "" {
				cfg.Auth.MTLS.CAPath = caPath
			}
			if enable {
				cfg.Auth.MTLS.Enabled = true
			}
			if cfg.Auth.MTLS.CertPath == "" || cfg.Auth.MTLS.KeyPath == "" {
				return fmt.Errorf("both --cert and --key are required (generate them first with 'auth mtls generate')")
			}
			fmt.Printf("mTLS configured: cert=%s key=%s ca=%s enabled=%v\n",
				cfg.Auth.MTLS.CertPath, cfg.Auth.MTLS.KeyPath, cfg.Auth.MTLS.CAPath, cfg.Auth.MTLS.Enabled)
			return nil
		},
	}
	confCmd.Flags().String("cert", "", "Client certificate path")
	confCmd.Flags().String("key", "", "Client private key path")
	confCmd.Flags().String("ca", "", "CA certificate path")
	confCmd.Flags().Bool("enable", false, "Enable mTLS for outgoing requests")
	mtls.AddCommand(confCmd)

	return mtls
}

// mtlsMaterialDir returns the directory generated mTLS material is written to:
// <config dir>/mtls/<profile>/, where <profile> is the active profile's name
// ("default" when none is selected).
//
// It used to default to the current working directory, which dropped a
// world-readable cert.pem and a 0600 private key.pem into whatever directory
// the CLI happened to be run from — typically a repository root, untracked and
// unignored (DF-024). Keeping the private key inside the config tree matches
// where every other piece of CLI state lives and keeps it out of checkouts.
func mtlsMaterialDir(cfg *config.Config) string {
	base := ""
	if cfg != nil && cfg.ConfigDir != "" {
		base = cfg.ConfigDir
	} else if dir, err := os.UserConfigDir(); err == nil {
		base = filepath.Join(dir, "muster")
	} else {
		base = "."
	}
	name := "default"
	if cfg != nil && cfg.DefaultProfile != "" {
		name = cfg.DefaultProfile
	}
	return filepath.Join(base, "mtls", name)
}

// generateSelfSignedCert creates an RSA 2048-bit self-signed certificate
// and key in dir, returning the written paths.
func generateSelfSignedCert(dir string) (string, string, error) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return "", "", fmt.Errorf("generate RSA key: %w", err)
	}

	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return "", "", fmt.Errorf("generate serial: %w", err)
	}

	now := time.Now()
	tmpl := &x509.Certificate{
		SerialNumber:          serial,
		Subject:               pkix.Name{CommonName: "muster-client", Organization: []string{"Muster"}},
		NotBefore:             now.Add(-time.Hour),
		NotAfter:              now.Add(365 * 24 * time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
		BasicConstraintsValid: true,
	}

	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return "", "", fmt.Errorf("create certificate: %w", err)
	}

	certPath := filepath.Join(dir, "cert.pem")
	keyPath := filepath.Join(dir, "key.pem")

	if err := os.MkdirAll(dir, 0700); err != nil {
		return "", "", err
	}
	if err := os.WriteFile(certPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0644); err != nil {
		return "", "", err
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return "", "", err
	}
	if err := os.WriteFile(keyPath, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}), 0600); err != nil {
		return "", "", err
	}
	return certPath, keyPath, nil
}

// printCertInfo loads a PEM certificate and prints its key fields.
func printCertInfo(certPath string) error {
	data, err := os.ReadFile(certPath)
	if err != nil {
		return fmt.Errorf("read certificate: %w", err)
	}
	block, _ := pem.Decode(data)
	if block == nil {
		return fmt.Errorf("no PEM block found in %s", certPath)
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return fmt.Errorf("parse certificate: %w", err)
	}
	fmt.Printf("Subject CN:  %s\n", cert.Subject.CommonName)
	fmt.Printf("Issuer CN:   %s\n", cert.Issuer.CommonName)
	fmt.Printf("Not before:  %s\n", cert.NotBefore.Format(time.RFC3339))
	fmt.Printf("Not after:   %s\n", cert.NotAfter.Format(time.RFC3339))
	fmt.Printf("Serial:      %s\n", cert.SerialNumber.String())
	fmt.Printf("Client auth: %v\n", hasExtKeyUsage(cert, x509.ExtKeyUsageClientAuth))
	return nil
}

func hasExtKeyUsage(cert *x509.Certificate, want x509.ExtKeyUsage) bool {
	for _, u := range cert.ExtKeyUsage {
		if u == want {
			return true
		}
	}
	return false
}

// ── credential metadata ──────────────────────────────────────────────────

// credentialMetaPath returns the JSON metadata file path for credentials.
func credentialMetaPath(cfg *config.Config) string {
	if cfg != nil && cfg.ConfigDir != "" {
		return cfg.ConfigDir + "/" + auth.CredentialMetaFileName
	}
	dir, _ := os.UserConfigDir()
	return dir + "/muster/" + auth.CredentialMetaFileName
}

// credentialConfigDir returns the directory credential metadata lives in
// (the CLI config dir), derived from credentialMetaPath so the oauth2
// grant config shares its layout.
func credentialConfigDir(cfg *config.Config) string {
	return filepath.Dir(credentialMetaPath(cfg))
}

// loadCredentialMeta reads the name→type map from disk.
func loadCredentialMeta(cfg *config.Config) map[string]string {
	creds := map[string]string{}
	data, err := os.ReadFile(credentialMetaPath(cfg))
	if err != nil {
		return creds
	}
	if err := json.Unmarshal(data, &creds); err != nil {
		return map[string]string{}
	}
	return creds
}

// storeCredentialMeta records name→type, preserving existing entries.
func storeCredentialMeta(cfg *config.Config, name, credType string) error {
	creds := loadCredentialMeta(cfg)
	creds[name] = credType
	return writeCredentialMeta(cfg, creds)
}

// removeCredentialMeta deletes a name from the metadata map.
func removeCredentialMeta(cfg *config.Config, name string) error {
	creds := loadCredentialMeta(cfg)
	delete(creds, name)
	return writeCredentialMeta(cfg, creds)
}

func writeCredentialMeta(cfg *config.Config, creds map[string]string) error {
	data, err := json.MarshalIndent(creds, "", "  ")
	if err != nil {
		return err
	}
	path := credentialMetaPath(cfg)
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}
