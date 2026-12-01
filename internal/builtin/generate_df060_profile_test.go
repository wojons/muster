package builtin

// DF-060 regression guards: the generated command store must be namespaced
// per profile, so two APIs generated under two profiles coexist instead of
// the second generate deleting the first profile's commands. These tests
// failed before the fix, when every profile wrote the single global
// $XDG_DATA_HOME/openapi-cli/commands.json.

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wojons/muster/pkg/cmdstore"
	"github.com/wojons/muster/pkg/config"
)

// df060Spec returns an OpenAPI spec whose single GET operation has the given
// operationId, and a description text used to tell command sets apart.
func df060Spec(t *testing.T, dir, filename, operationID string) string {
	t.Helper()
	spec := "openapi: 3.0.0\n" +
		"info:\n  title: DF-060\n  version: 1.0.0\n" +
		"paths:\n  /df060-" + operationID + ":\n" +
		"    get:\n      operationId: " + operationID + "\n" +
		"      responses:\n        '200':\n          description: OK\n"
	path := filepath.Join(dir, filename)
	require.NoError(t, os.WriteFile(path, []byte(spec), 0o644))
	return path
}

// df060RunGenerate executes `generate <spec> --profile <profile>` the way the
// real CLI dispatches it: the profile flag is parsed before RunE runs.
func df060RunGenerate(t *testing.T, cfg *config.Config, specPath, profile string) *cobra.Command {
	t.Helper()
	cmd := newGenerateCommand(cfg)
	config.BindProfileFlag(cmd)
	require.NoError(t, cmd.PersistentFlags().Set("profile", profile))
	require.NoError(t, cmd.RunE(cmd, []string{specPath}))
	return cmd
}

// df060StoreNames lists the persisted command names stored for a profile.
func df060StoreNames(t *testing.T, cfg *config.Config, profile string) []string {
	t.Helper()
	store := cmdstore.NewCommandStore(resolveStoreForProfile(cfg, profile))
	sd := store.List()
	require.NotNil(t, sd, "store for profile %q must exist", profile)
	names := make([]string, 0, len(sd.Commands))
	for _, c := range sd.Commands {
		names = append(names, c.Name)
	}
	return names
}

// TestGenerateDF060TwoProfilesCoexist is the binding regression guard for
// DF-060 arm 5: generate two different specs under two profiles and assert
// the first profile's commands remain resolvable after the second generate.
// Before the fix the second generate overwrote the shared store.
func TestGenerateDF060TwoProfilesCoexist(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", tmpDir)
	t.Setenv("MUSTER_PROFILE", "")

	cfg := &config.Config{}
	specA := df060Spec(t, tmpDir, "tasks.yaml", "listTasks")
	specB := df060Spec(t, tmpDir, "repos.yaml", "reposGet")

	// Profile pa generates the tasks API.
	df060RunGenerate(t, cfg, specA, "pa")
	assert.Contains(t, df060StoreNames(t, cfg, "pa"), "list-tasks",
		"profile pa must resolve its own generated command")

	// Profile pb generates a DIFFERENT API — the historical bug deleted
	// profile pa's commands when this happened.
	df060RunGenerate(t, cfg, specB, "pb")
	assert.Contains(t, df060StoreNames(t, cfg, "pb"), "repos-get",
		"profile pb must resolve its own generated command")

	// DF-060 acceptance: after the second generate, the first profile's
	// commands must STILL resolve.
	assert.Contains(t, df060StoreNames(t, cfg, "pa"), "list-tasks",
		"profile pa's commands were deleted by profile pb's generate")
	assert.NotEqual(t,
		resolveStoreForProfile(cfg, "pa"),
		resolveStoreForProfile(cfg, "pb"),
		"the two profiles must not share one store file")

	// Each store records its own spec.
	storeA := cmdstore.NewCommandStore(resolveStoreForProfile(cfg, "pa")).List()
	storeB := cmdstore.NewCommandStore(resolveStoreForProfile(cfg, "pb")).List()
	require.NotNil(t, storeA)
	require.NotNil(t, storeB)
	assert.NotEqual(t, storeA.SpecHash, storeB.SpecHash)
	assert.Equal(t, specA, storeA.SpecPath)
	assert.Equal(t, specB, storeB.SpecPath)
}

// TestGenerateDF060StorePathContainsProfile pins the store path shape
// (DF-060 contract option (a)): profiles/<profile>/commands.json under the
// XDG data dir, with the legacy profile-less path unchanged.
func TestGenerateDF060StorePathContainsProfile(t *testing.T) {
	cfg := &config.Config{}
	dataDir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataDir)

	paPath := resolveStoreForProfile(cfg, "pa")
	assert.True(t, filepath.IsAbs(paPath))
	assert.Contains(t, paPath, filepath.Join("openapi-cli", "profiles", "pa", "commands.json"))

	// No profile: the legacy global store, exactly as before DF-060.
	assert.Equal(t, filepath.Join(dataDir, "openapi-cli", "commands.json"),
		resolveStoreForProfile(cfg, ""))

	// Profile names are canonicalized to lowercase like the config loader.
	assert.Equal(t, paPath, resolveStoreForProfile(cfg, "PA"))

	// Unusable profile names must never be embedded in a store path: the
	// read-only resolution falls back to the legacy location instead.
	assert.Equal(t, filepath.Join(dataDir, "openapi-cli", "commands.json"),
		resolveStoreForProfile(cfg, "../escape"),
		"path traversal must not produce a namespaced store path")
	assert.Equal(t, filepath.Join(dataDir, "openapi-cli", "commands.json"),
		resolveStoreForProfile(cfg, "bad name"))

	// An explicit PersistedCommandsPath (test redirection) bypasses
	// namespacing exactly as before.
	custom := filepath.Join(dataDir, "custom", "store.json")
	assert.Equal(t, custom, resolveStoreForProfile(&config.Config{PersistedCommandsPath: custom}, "pa"))
}

// TestGenerateDF060LoaderResolvesProfile checks the construction-time
// resolution used by loadPersistedCommands (which has no executed command):
// the --profile flag in argv, then MUSTER_PROFILE, then the persisted
// default_profile, must select the namespaced store.
func TestGenerateDF060LoaderResolvesProfile(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataDir)
	t.Setenv(config.ProfileEnvVar, "")
	cfg := &config.Config{}

	// --profile <name> in argv (space form).
	origArgs := os.Args
	os.Args = []string{"openapi-cli", "--profile", "pa", "generate", "--list"}
	assert.Equal(t,
		filepath.Join(dataDir, "openapi-cli", "profiles", "pa", "commands.json"),
		resolvePersistedCommandsPath(cfg),
		"--profile in argv must select the namespaced store")
	// --profile=<name> in argv (equals form).
	os.Args = []string{"openapi-cli", "--profile=pb", "generate", "--list"}
	assert.Equal(t,
		filepath.Join(dataDir, "openapi-cli", "profiles", "pb", "commands.json"),
		resolvePersistedCommandsPath(cfg))
	os.Args = origArgs

	// MUSTER_PROFILE env.
	t.Setenv(config.ProfileEnvVar, "pa")
	assert.Equal(t,
		filepath.Join(dataDir, "openapi-cli", "profiles", "pa", "commands.json"),
		resolvePersistedCommandsPath(cfg))

	// Persisted default_profile when no flag/env is set.
	t.Setenv(config.ProfileEnvVar, "")
	assert.Equal(t,
		filepath.Join(dataDir, "openapi-cli", "commands.json"),
		resolvePersistedCommandsPath(cfg))
	cfgWithDefault := &config.Config{DefaultProfile: "pb"}
	assert.Equal(t,
		filepath.Join(dataDir, "openapi-cli", "profiles", "pb", "commands.json"),
		resolvePersistedCommandsPath(cfgWithDefault))

	// The explicit --profile flag outranks the persisted default, matching
	// config.ResolveProfile's precedence.
	os.Args = []string{"openapi-cli", "--profile", "pa", "generate", "--list"}
	assert.Equal(t,
		filepath.Join(dataDir, "openapi-cli", "profiles", "pa", "commands.json"),
		resolvePersistedCommandsPath(cfgWithDefault))
	os.Args = origArgs

	// Profile-less argv keeps the legacy store.
	os.Args = []string{"openapi-cli", "generate", "--list"}
	assert.Equal(t,
		filepath.Join(dataDir, "openapi-cli", "commands.json"),
		resolvePersistedCommandsPath(cfg))
	os.Args = origArgs
}

// TestGenerateDF060OverwriteWarningNamesProfile pins arm 3: the overwrite
// warning must name the profile whose commands are being replaced.
func TestGenerateDF060OverwriteWarningNamesProfile(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", tmpDir)
	t.Setenv("MUSTER_PROFILE", "")
	cfg := &config.Config{}

	metadataA := &cmdstore.StoredData{
		SpecPath: "/a.yaml",
		SpecHash: "hashaaaa",
		Commands: []cmdstore.CommandMetadata{{Name: "list-tasks", Path: "/tasks", Method: "GET"}},
	}
	metadataB := &cmdstore.StoredData{
		SpecPath: "/b.yaml",
		SpecHash: "hashbbbb",
		Commands: []cmdstore.CommandMetadata{{Name: "repos-get", Path: "/repos", Method: "GET"}},
	}

	// Profile pa has an existing store from spec A…
	paStore := cmdstore.NewCommandStore(resolveStoreForProfile(cfg, "pa"))
	require.NoError(t, paStore.Save(metadataA))

	// …and spec B's generate for pa must attribute the overwrite to pa.
	origStderr := os.Stderr
	r, w, err := os.Pipe()
	require.NoError(t, err)
	os.Stderr = w
	warnErr := warnOnOverwrite(metadataB, cfg, "pa")
	w.Close()
	os.Stderr = origStderr
	require.NoError(t, warnErr)
	stderrBytes, err := io.ReadAll(r)
	require.NoError(t, err)
	stderrOutput := string(stderrBytes)
	assert.Contains(t, stderrOutput, `for profile "pa"`,
		"the overwrite warning must name the profile")
	assert.Contains(t, stderrOutput, "existing hash: hashaaaa")
	assert.Contains(t, stderrOutput, "new hash: hashbbbb")

	// Profile-less overwrites keep the historical wording (no attribution).
	legacyStore := cmdstore.NewCommandStore(resolveStoreForProfile(cfg, ""))
	require.NoError(t, legacyStore.Save(metadataA))
	r2, w2, err := os.Pipe()
	require.NoError(t, err)
	os.Stderr = w2
	warnErr = warnOnOverwrite(metadataB, cfg, "")
	w2.Close()
	os.Stderr = origStderr
	require.NoError(t, warnErr)
	legacyBytes, err := io.ReadAll(r2)
	require.NoError(t, err)
	assert.Contains(t, string(legacyBytes),
		"Warning: overwriting persisted commands from a different spec (existing hash: hashaaaa, new hash: hashbbbb)")
}

// TestGenerateDF060GenerateListReportsProfile pins arm 4: `generate --list`
// must report which profile the store belongs to, and the real store path.
func TestGenerateDF060GenerateListReportsProfile(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", tmpDir)
	t.Setenv("MUSTER_PROFILE", "")

	cfg := &config.Config{}
	specA := df060Spec(t, tmpDir, "tasks.yaml", "listTasks")
	df060RunGenerate(t, cfg, specA, "pa")

	cmd := newGenerateCommand(cfg)
	config.BindProfileFlag(cmd)
	require.NoError(t, cmd.PersistentFlags().Set("profile", "pa"))
	require.NoError(t, cmd.Flags().Set("list", "true"))

	stdoutText, listErr := captureStdout(func() error {
		return cmd.RunE(cmd, nil)
	})
	require.NoError(t, listErr)

	assert.Contains(t, stdoutText, "Profile:      pa")
	assert.Contains(t, stdoutText,
		filepath.Join(tmpDir, "openapi-cli", "profiles", "pa", "commands.json"))
	assert.Contains(t, stdoutText, "list-tasks")
}

// TestGenerateDF060ConfigShowReportsStoreLocation pins arm 4 (config show
// side): `config show` must report the store's real location, per profile.
func TestGenerateDF060ConfigShowReportsStoreLocation(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataDir)
	t.Setenv("MUSTER_PROFILE", "")

	cfg := &config.Config{DataDir: filepath.Join(dataDir, "does-not-exist")}
	// The active profile resolves the same way it does in production; use
	// MUSTER_PROFILE so the flag lives on the parent command rather than
	// the executed `show` subcommand, which the test invokes directly.
	t.Setenv("MUSTER_PROFILE", "pa")
	cmd := newConfigCommand(cfg, nil)
	show, _, err := cmd.Find([]string{"show"})
	require.NoError(t, err)

	out, runErr := captureStdout(func() error { return show.RunE(show, nil) })
	require.NoError(t, runErr)
	assert.Contains(t, out, "Command Store: ")
	assert.Contains(t, out,
		filepath.Join(dataDir, "openapi-cli", "profiles", "pa", "commands.json"),
		"config show must report the real per-profile store location")
}

// TestGenerateDF060ProfilelessKeepsLegacyStore pins the backward-compat half
// of the contract: profile-less generates keep writing the historical global
// store, so existing user setups are untouched.
func TestGenerateDF060ProfilelessKeepsLegacyStore(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", tmpDir)
	t.Setenv(config.ProfileEnvVar, "")

	cfg := &config.Config{}
	specA := df060Spec(t, tmpDir, "tasks.yaml", "listTasks")

	cmd := newGenerateCommand(cfg)
	require.NoError(t, cmd.RunE(cmd, []string{specA}))

	store := cmdstore.NewCommandStore(filepath.Join(tmpDir, "openapi-cli", "commands.json")).List()
	require.NotNil(t, store, "profile-less generate must keep the legacy store")
	assert.Equal(t, specA, store.SpecPath)
}

// TestGenerateDF060InvalidProfileNameRefused: a profile name that cannot be
// embedded in a filesystem path must be refused for store writes instead of
// silently aliasing the legacy store.
func TestGenerateDF060InvalidProfileNameRefused(t *testing.T) {
	tmpDir := t.TempDir()
	t.Setenv("XDG_DATA_HOME", tmpDir)
	t.Setenv("MUSTER_PROFILE", "")

	cfg := &config.Config{}
	specA := df060Spec(t, tmpDir, "tasks.yaml", "listTasks")

	cmd := newGenerateCommand(cfg)
	config.BindProfileFlag(cmd)
	require.NoError(t, cmd.PersistentFlags().Set("profile", "../escape"))
	err := cmd.RunE(cmd, []string{specA})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid profile name")
}
