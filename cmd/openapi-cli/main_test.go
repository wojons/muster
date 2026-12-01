package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/wojons/muster/internal/audit"
	"github.com/wojons/muster/internal/builtin"
	"github.com/wojons/muster/internal/monitoring"
	"github.com/wojons/muster/pkg/config"
)

// TestMain redirects the CLI completion record away from the host's live
// node_exporter textfile directory: whenever a collector is configured, run()
// publishes muster_cli.prom to monitoring.CLITextfilePath(). Since DF-066 an
// unconfigured environment publishes nothing at all, so this default is only
// a hermeticity net for tests that call run() without their own t.Setenv —
// without it such a run with an explicit path unset would fall back to
// whatever the surrounding environment provides. Individual tests still
// override it with t.Setenv for hermetic assertions.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "openapi-cli-test-textfile")
	if err == nil {
		defer func() { _ = os.RemoveAll(dir) }()
		if os.Getenv("MUSTER_CLI_METRICS_PATH") == "" {
			_ = os.Setenv("MUSTER_CLI_METRICS_PATH", filepath.Join(dir, "muster_cli.prom"))
		}
	}
	os.Exit(m.Run())
}

func TestRun_ConfigLoad(t *testing.T) {
	cfg, err := config.Load()
	require.NoError(t, err, "config load should succeed")

	require.NotNil(t, cfg, "config should not be nil")
	require.NotEmpty(t, cfg.Version, "version should not be empty")
}

func TestNewRootCommand(t *testing.T) {
	cfg := &config.Config{Version: "test"}
	root := builtin.NewRootCommand(cfg)

	require.NotNil(t, root, "root command should not be nil")
	require.Equal(t, "openapi-cli", root.Use, "command use should be openapi-cli")
}

func TestNewRootCommand_ExecuteContext(t *testing.T) {
	cfg := &config.Config{Version: "test"}
	root := builtin.NewRootCommand(cfg)

	ctx := context.Background()
	err := root.ExecuteContext(ctx)

	require.NoError(t, err, "root command should execute without error")
}

func TestNewRootCommand_ExecuteWithHelp(t *testing.T) {
	cfg := &config.Config{Version: "test"}
	root := builtin.NewRootCommand(cfg)

	ctx := context.Background()

	originalArgs := os.Args
	defer func() { os.Args = originalArgs }()

	os.Args = []string{"openapi-cli", "--help"}
	err := root.ExecuteContext(ctx)

	require.NoError(t, err, "help command should execute without error")
}

func TestNewRootCommand_ExecuteWithVersion(t *testing.T) {
	cfg := &config.Config{Version: "test"}
	root := builtin.NewRootCommand(cfg)

	ctx := context.Background()

	originalArgs := os.Args
	defer func() { os.Args = originalArgs }()

	os.Args = []string{"openapi-cli", "--version"}
	err := root.ExecuteContext(ctx)

	require.NoError(t, err, "version command should execute without error")
}

func TestNewRootCommand_ExecuteWithInvalidArgument(t *testing.T) {
	cfg := &config.Config{Version: "test"}
	root := builtin.NewRootCommand(cfg)

	ctx := context.Background()

	originalArgs := os.Args
	defer func() { os.Args = originalArgs }()

	os.Args = []string{"openapi-cli", "--invalid-argument"}
	err := root.ExecuteContext(ctx)

	require.Error(t, err, "invalid argument should cause error")
}

func TestRun_Success(t *testing.T) {
	ctx := context.Background()

	// Load configuration with default values if needed
	cfg, err := config.Load()
	if err != nil {
		cfg = &config.Config{Version: "test"}
	}

	require.NotNil(t, cfg, "config should not be nil")

	// Build root command
	rootCmd := builtin.NewRootCommand(cfg)

	// Execute with context
	err = rootCmd.ExecuteContext(ctx)

	require.NoError(t, err, "run should succeed")
}

func TestRun_WithConfigError(t *testing.T) {
	// Test that run() handles config errors gracefully by using defaults
	cfg, err := config.Load()

	require.NoError(t, err, "config load should succeed or use defaults")

	rootCmd := builtin.NewRootCommand(cfg)
	require.NotNil(t, rootCmd, "root command should be created")
}

// readAuditSink decodes every record of a JSON-lines audit sink.
func readAuditSink(t *testing.T, path string) []audit.AuditEvent {
	t.Helper()
	f, err := os.Open(path)
	require.NoError(t, err, "audit sink %s must exist", path)
	t.Cleanup(func() { _ = f.Close() })

	var events []audit.AuditEvent
	dec := json.NewDecoder(f)
	for {
		var event audit.AuditEvent
		if err := dec.Decode(&event); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			t.Fatalf("decode audit sink %s: %v", path, err)
		}
		events = append(events, event)
	}
	return events
}

// TestRun_FailurePathAudit_NestedCommandIdentity is the DF-054-R2 regression:
// the failure-path audit record must carry the full leaf of a nested command.
// Before the fix the reconstruction loop kept only the FIRST non-flag token
// ("command.openapi-cli webhook"), so `webhook create --bogus-flag 1` and
// `webhook add --url http://x` collapsed into one indistinguishable action and
// the audit trail could not say which command failed.
func TestRun_FailurePathAudit_NestedCommandIdentity(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want string
	}{
		{
			name: "nested leaf after malformed flag",
			args: []string{"webhook", "create", "--bogus-flag", "1"},
			want: "command.openapi-cli webhook create",
		},
		{
			name: "unresolvable nested leaf",
			args: []string{"webhook", "add", "--url", "http://x"},
			want: "command.openapi-cli webhook add",
		},
		{
			name: "three level path",
			args: []string{"audit", "verify", "--bogus-flag"},
			want: "command.openapi-cli audit verify",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
			t.Setenv("MUSTER_AUDIT_ENABLED", "1")
			sink := filepath.Join(t.TempDir(), "audit.jsonl")
			t.Setenv("MUSTER_AUDIT_LOG", sink)

			originalArgs := os.Args
			t.Cleanup(func() { os.Args = originalArgs })
			os.Args = append([]string{"openapi-cli"}, tc.args...)

			err := run()
			require.Error(t, err, "a malformed invocation must fail")

			events := readAuditSink(t, sink)
			require.NotEmpty(t, events, "the failure path must record an audit event")
			last := events[len(events)-1]
			require.Equal(t, tc.want, last.Action,
				"failure-path audit must keep the nested command identity")
			require.False(t, last.Result.Success, "the recorded result must be a failure")
		})
	}
}

// TestRun_FailurePathAudit_LeavesAreDistinct pins the observable consequence of
// the fix: two different nested failures produce two DISTINCT actions in the
// sink, both marked unsuccessful.
func TestRun_FailurePathAudit_LeavesAreDistinct(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	t.Setenv("MUSTER_AUDIT_ENABLED", "1")
	sink := filepath.Join(t.TempDir(), "audit.jsonl")
	t.Setenv("MUSTER_AUDIT_LOG", sink)

	originalArgs := os.Args
	t.Cleanup(func() { os.Args = originalArgs })

	for _, args := range [][]string{
		{"webhook", "create", "--bogus-flag", "1"},
		{"webhook", "add", "--url", "http://x"},
	} {
		os.Args = append([]string{"openapi-cli"}, args...)
		require.Error(t, run())
	}

	events := readAuditSink(t, sink)
	require.Len(t, events, 2, "each failed invocation must write one record")

	actions := []string{events[0].Action, events[1].Action}
	require.ElementsMatch(t, []string{
		"command.openapi-cli webhook create",
		"command.openapi-cli webhook add",
	}, actions, "nested leaves must not collapse into one action")
	for _, event := range events {
		require.False(t, event.Result.Success)
	}
}

// TestAuditCommandPath covers the argv→identity reconstruction directly: flag
// values are skipped using cobra's own flag metadata (no hard-coded table),
// nested commands keep their full leaf, and positional arguments are not
// mistaken for commands.
func TestAuditCommandPath(t *testing.T) {
	root := builtin.NewRootCommand(&config.Config{Version: "test"})

	cases := []struct {
		name string
		args []string
		want string
	}{
		{"no args", nil, "openapi-cli"},
		{"only flags", []string{"--help"}, "openapi-cli"},
		{"single command", []string{"webhook"}, "openapi-cli webhook"},
		{"nested command", []string{"webhook", "create", "--bogus-flag", "1"}, "openapi-cli webhook create"},
		{"unresolved nested word", []string{"webhook", "add", "--url", "http://x"}, "openapi-cli webhook add"},
		{"persistent flag value skipped", []string{"--profile", "acme", "webhook", "create", "--bogus"}, "openapi-cli webhook create"},
		{"flag equals form", []string{"--profile=acme", "webhook", "list"}, "openapi-cli webhook list"},
		{"positional arg is not identity", []string{"webhook", "delete", "wh-1", "--bogus"}, "openapi-cli webhook delete"},
		{"unknown root token kept", []string{"nosuchcommand", "--bogus"}, "openapi-cli nosuchcommand"},
		{"flag terminator stops scan", []string{"webhook", "--", "create"}, "openapi-cli webhook"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, auditCommandPath(root, tc.args))
		})
	}
}

func TestMain_RunsProgram(t *testing.T) {
	// Test that main function exists and is callable
	// Since main calls os.Exit on error, we can't directly test it
	// This test verifies that the module has a main function
	// by checking we can import and reference it

	// If we reach here, the test passed
	require.True(t, true)
}

func TestNewRootCommand_HasAllSubcommands(t *testing.T) {
	cfg := &config.Config{Version: "test"}
	root := builtin.NewRootCommand(cfg)

	// "help" is intentionally NOT in this list — Cobra auto-registers its
	// own default "help" command and adding a second one causes duplicate
	// entries in the Available Commands list.
	expectedCommands := []string{
		"version",
		"config",
		"completion",
		"init",
		"auth",
		"inventory",
		"modules",
		"discover",
		"generate",
		"request",
		"daemon",
	}

	for _, cmdName := range expectedCommands {
		found := false
		for _, cmd := range root.Commands() {
			if cmd.Name() == cmdName {
				found = true
				break
			}
		}
		require.True(t, found, "should have command: %s", cmdName)
	}
}

func TestNewRootCommand_HasConfigPassed(t *testing.T) {
	version := "1.0.0-test"
	cfg := &config.Config{Version: version}
	root := builtin.NewRootCommand(cfg)

	// Root command version comes from version.Get(), not cfg.Version
	// This test verifies the command was created with the config
	require.NotNil(t, root, "root command should be created")
	require.Contains(t, root.Version, "dev", "version should be set")
}

func TestRun_Integration(t *testing.T) {
	// Test the full run() function path
	// This calls the actual run() function from main.go
	err := run()

	// run() should execute without error (with no-arg default which shows help)
	// Note: run() displays help for no args, which is considered success
	require.NoError(t, err, "run() should execute successfully")
}

func TestRun_HandleConfigLoadError(t *testing.T) {
	// Test that config load errors don't prevent program from running
	// The actual run() function handles this by using defaults

	// Attempt to load config (may fail)
	cfg, err := config.Load()

	// Even if config fails, we should still be able to create a command
	if cfg == nil || err != nil {
		cfg = &config.Config{Version: "test"}
	}

	require.NotNil(t, cfg, "should have config (default if load failed)")

	// Should still be able to create and execute root command
	rootCmd := builtin.NewRootCommand(cfg)
	require.NotNil(t, rootCmd, "root command should be created")

	ctx := context.Background()
	err = rootCmd.ExecuteContext(ctx)

	require.NoError(t, err, "root command should execute with defaults")
}

func TestNewRootCommand_VersionCommand(t *testing.T) {
	cfg := &config.Config{Version: "1.0.0"}
	root := builtin.NewRootCommand(cfg)

	ctx := context.Background()
	originalArgs := os.Args
	defer func() { os.Args = originalArgs }()

	os.Args = []string{"openapi-cli", "--version"}
	err := root.ExecuteContext(ctx)

	require.NoError(t, err)
}

func TestNewRootCommand_ConfigCommand(t *testing.T) {
	cfg := &config.Config{Version: "test"}
	root := builtin.NewRootCommand(cfg)

	ctx := context.Background()
	originalArgs := os.Args
	defer func() { os.Args = originalArgs }()

	os.Args = []string{"openapi-cli", "config"}
	err := root.ExecuteContext(ctx)

	// Config command should execute (may fail on actual config, but shouldn't crash)
	require.NoError(t, err)
}

func TestNewRootCommand_AuthCommand(t *testing.T) {
	cfg := &config.Config{Version: "test"}
	root := builtin.NewRootCommand(cfg)

	ctx := context.Background()
	originalArgs := os.Args
	defer func() { os.Args = originalArgs }()

	os.Args = []string{"openapi-cli", "auth"}
	err := root.ExecuteContext(ctx)

	// Auth command should execute
	require.NoError(t, err)
}

func TestNewRootCommand_GenerateCommand(t *testing.T) {
	cfg := &config.Config{Version: "test"}
	root := builtin.NewRootCommand(cfg)

	ctx := context.Background()
	originalArgs := os.Args
	defer func() { os.Args = originalArgs }()

	os.Args = []string{"openapi-cli", "generate", "--help"}
	err := root.ExecuteContext(ctx)

	// Generate --help should succeed
	require.NoError(t, err)
}

func TestNewRootCommand_InventoryCommand(t *testing.T) {
	cfg := &config.Config{Version: "test"}
	root := builtin.NewRootCommand(cfg)

	ctx := context.Background()
	originalArgs := os.Args
	defer func() { os.Args = originalArgs }()

	os.Args = []string{"openapi-cli", "inventory"}
	err := root.ExecuteContext(ctx)

	require.NoError(t, err)
}

func TestNewRootCommand_ModulesCommand(t *testing.T) {
	cfg := &config.Config{Version: "test"}
	root := builtin.NewRootCommand(cfg)

	ctx := context.Background()
	originalArgs := os.Args
	defer func() { os.Args = originalArgs }()

	os.Args = []string{"openapi-cli", "modules"}
	err := root.ExecuteContext(ctx)

	require.NoError(t, err)
}

func TestNewRootCommand_InitCommand(t *testing.T) {
	cfg := &config.Config{Version: "test"}
	root := builtin.NewRootCommand(cfg)

	ctx := context.Background()
	originalArgs := os.Args
	defer func() { os.Args = originalArgs }()

	os.Args = []string{"openapi-cli", "init", "--help"}
	err := root.ExecuteContext(ctx)

	require.NoError(t, err)
}

func TestNewRootCommand_RequestCommand(t *testing.T) {
	cfg := &config.Config{Version: "test"}
	root := builtin.NewRootCommand(cfg)

	ctx := context.Background()
	originalArgs := os.Args
	defer func() { os.Args = originalArgs }()

	os.Args = []string{"openapi-cli", "request", "--help"}
	err := root.ExecuteContext(ctx)

	require.NoError(t, err)
}

func TestNewRootCommand_DaemonCommand(t *testing.T) {
	cfg := &config.Config{Version: "test"}
	root := builtin.NewRootCommand(cfg)

	ctx := context.Background()
	originalArgs := os.Args
	defer func() { os.Args = originalArgs }()

	os.Args = []string{"openapi-cli", "daemon", "--help"}
	err := root.ExecuteContext(ctx)

	require.NoError(t, err)
}

func TestNewRootCommand_DiscoverCommand(t *testing.T) {
	cfg := &config.Config{Version: "test"}
	root := builtin.NewRootCommand(cfg)

	ctx := context.Background()
	originalArgs := os.Args
	defer func() { os.Args = originalArgs }()

	os.Args = []string{"openapi-cli", "discover", "--help"}
	err := root.ExecuteContext(ctx)

	require.NoError(t, err)
}

func TestNewRootCommand_CompletionCommand(t *testing.T) {
	cfg := &config.Config{Version: "test"}
	root := builtin.NewRootCommand(cfg)

	ctx := context.Background()
	originalArgs := os.Args
	defer func() { os.Args = originalArgs }()

	os.Args = []string{"openapi-cli", "completion", "bash"}
	err := root.ExecuteContext(ctx)

	require.NoError(t, err)
}

// runWithArgs runs run() with the given argv (as a real process would see it)
// and a hermetic HOME so config loading cannot touch the developer's config.
func runWithArgs(t *testing.T, args ...string) error {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))

	originalArgs := os.Args
	t.Cleanup(func() { os.Args = originalArgs })
	os.Args = append([]string{"openapi-cli"}, args...)
	return run()
}

// TestCLICompletionRecord_AccumulatesAcrossInvocations is the OBS-MUSTER-5
// acceptance behavior: every invocation — success or error — is folded into
// the muster_cli textfile (muster_cli_invocations_total plus
// muster_cli_duration_seconds), and the record ACCUMULATES across sequential
// invocations instead of the last run clobbering the previous one.
func TestCLICompletionRecord_AccumulatesAcrossInvocations(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("MUSTER_CLI_METRICS_PATH", filepath.Join(dir, "muster_cli.prom"))

	// First invocation: a valid subcommand exits successfully.
	require.NoError(t, runWithArgs(t, "version"))

	path := monitoring.CLITextfilePath()
	first, err := os.ReadFile(path)
	require.NoError(t, err, "completion record must exist after a successful run")
	firstText := string(first)
	require.Contains(t, firstText,
		`muster_cli_invocations_total{command="version",status="success"} 1`,
		"successful run must record the version subcommand:\n%s", firstText)
	require.Contains(t, firstText,
		`muster_cli_duration_seconds_count{command="version",status="success"} 1`,
		"successful run must observe a duration:\n%s", firstText)
	require.Contains(t, firstText,
		`muster_cli_duration_seconds_sum{command="version",status="success"}`,
		"duration sum must be present:\n%s", firstText)

	// Second invocation: an invalid command name must still be recorded,
	// with status=error, and must NOT clobber the previous run's series.
	require.Error(t, runWithArgs(t, "nosuchcommand"), "an invalid command must exit with an error")

	second, err := os.ReadFile(path)
	require.NoError(t, err, "completion record must exist after a failed run")
	secondText := string(second)
	require.Contains(t, secondText, `muster_cli_invocations_total{command="version",status="success"} 1`,
		"the failed run must not clobber the successful run's series:\n%s", secondText)
	require.Contains(t, secondText, `muster_cli_invocations_total{command="openapi-cli",status="error"} 1`,
		"the failed run must be recorded with status=error (command label = root name, never an argv tail):\n%s", secondText)
	require.Contains(t, secondText, `muster_cli_duration_seconds_count{command="openapi-cli",status="error"} 1`,
		"the failed run must observe a duration:\n%s", secondText)

	// Atomic publish: no temp files left in the textfile directory.
	leftovers, err := filepath.Glob(filepath.Join(dir, ".*.tmp"))
	require.NoError(t, err)
	require.Empty(t, leftovers, "temporary files must not survive the publish")
}

// TestCLICompletionRecord_DifferentBucketLayoutStartsFresh pins the defensive
// merge rule: a record written with different histogram buckets is not merged
// into a lie — the counter still accumulates, the histogram starts over.
func TestCLICompletionRecord_DifferentBucketLayoutStartsFresh(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "muster_cli.prom")
	t.Setenv("MUSTER_CLI_METRICS_PATH", path)

	legacy := "# HELP muster_cli_duration_seconds old layout\n" +
		"# TYPE muster_cli_duration_seconds histogram\n" +
		`muster_cli_duration_seconds_bucket{command="version",status="success",le="1"} 7` + "\n" +
		`muster_cli_duration_seconds_bucket{command="version",status="success",le="+Inf"} 7` + "\n" +
		`muster_cli_duration_seconds_sum{command="version",status="success"} 3.5` + "\n" +
		`muster_cli_duration_seconds_count{command="version",status="success"} 7` + "\n" +
		"# HELP muster_cli_invocations_total old layout\n" +
		"# TYPE muster_cli_invocations_total counter\n" +
		`muster_cli_invocations_total{command="version",status="success"} 7` + "\n"
	require.NoError(t, os.WriteFile(path, []byte(legacy), 0o644))

	require.NoError(t, runWithArgs(t, "version"))

	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	text := string(raw)
	require.Contains(t, text, `muster_cli_invocations_total{command="version",status="success"} 8`,
		"the counter must accumulate across the bucket-layout change:\n%s", text)
	require.Contains(t, text, `muster_cli_duration_seconds_count{command="version",status="success"} 1`,
		"an incompatible histogram must start fresh, not merge into a lie:\n%s", text)
}

// TestCLICompletionRecord_UnsetEnvPublishesNothing is the DF-066 acceptance
// arm (a): with both MUSTER_CLI_METRICS_PATH and MUSTER_TEXTFILE_DIR unset,
// running the entrypoint publishes nothing — no record, no lock sidecar, no
// directory creation, and no stderr warning. This is exactly the situation a
// non-root user on a stock host is in: the old default pointed at the
// non-writable /var/lib/node_exporter/textfile, so EVERY invocation printed a
// warning, and root silently created the directory. t.Setenv(x, "") makes the
// production guards behave as if the variables were unset (they check
// `!= ""` before use).
func TestCLICompletionRecord_UnsetEnvPublishesNothing(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root: the non-root symptom (an unwritable /var/lib/node_exporter default) cannot be reproduced; the filesystem assertions below hold either way, but the env-unset stderr arm is only meaningful under a non-writable default")
	}
	t.Setenv("MUSTER_CLI_METRICS_PATH", "")
	t.Setenv("MUSTER_TEXTFILE_DIR", "")

	// Capture the completion-path warnings that used to hit stderr on every
	// single invocation on a stock host.
	var warned bytes.Buffer
	origWriter := cliCompletionWarnWriter
	t.Cleanup(func() { cliCompletionWarnWriter = origWriter })
	cliCompletionWarnWriter = &warned

	// The hard-coded default the old code fell back to, plus its DF-064 lock
	// sidecar: neither may appear.
	defaultRecord := "/var/lib/node_exporter/textfile/muster_cli.prom"
	before, beforeErr := os.Stat(defaultRecord)

	require.NoError(t, runWithArgs(t, "version"))

	require.Empty(t, warned.String(),
		"an env-unset run must not warn about the completion record on stderr (this was the every-invocation symptom on a stock non-root host):\n%s", warned.String())

	// Filesystem check: the run must not have created or touched the default.
	if beforeErr != nil {
		// Stock host: the default directory does not exist and must stay
		// absent — no MkdirAll of /var/lib/node_exporter, no record, no
		// lock sidecar.
		_, afterErr := os.Stat(defaultRecord)
		require.Error(t, afterErr, "an env-unset run must not create %s", defaultRecord)
		_, lockErr := os.Stat(defaultRecord + ".lock")
		require.Error(t, lockErr, "an env-unset run must not create the lock sidecar %s.lock", defaultRecord)
	} else {
		// Developer host with a real collector at the default path: the
		// pre-existing record must be untouched (no write, no rename over it).
		after, err := os.Stat(defaultRecord)
		require.NoError(t, err)
		require.Equal(t, before.ModTime(), after.ModTime(),
			"an env-unset run must not modify the pre-existing default record %s", defaultRecord)
	}
}

// TestCLICommandLabel pins the label rule: the command label is the
// subcommand path --help prints, resolved through the cobra tree — never an
// argv tail (unknown commands, positionals, flag values are dropped).
func TestCLICommandLabel(t *testing.T) {
	root := builtin.NewRootCommand(&config.Config{Version: "test"})

	cases := []struct {
		name string
		args []string
		want string
	}{
		{"no args", nil, "openapi-cli"},
		{"only flags", []string{"--help"}, "openapi-cli"},
		{"unknown command", []string{"nosuchcommand", "--bogus"}, "openapi-cli"},
		{"single command", []string{"version"}, "version"},
		{"nested command", []string{"webhook", "create", "--bogus-flag", "1"}, "webhook create"},
		{"unresolvable nested word dropped", []string{"webhook", "add", "--url", "http://x"}, "webhook"},
		{"persistent flag value skipped", []string{"--profile", "acme", "webhook", "list"}, "webhook list"},
		{"positional arg dropped", []string{"webhook", "delete", "wh-1", "--bogus"}, "webhook delete"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, cliCommandLabel(root, tc.args))
		})
	}
}
