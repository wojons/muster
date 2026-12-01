package builtin

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/wojons/muster/pkg/config"
)

// REVIEW-MUSTER-25: a failed protocol/inventory invocation must print exactly
// one error line (the one main.go writes to stderr as `Error: <err>`) with NO
// Usage/Flags block, while data-plane commands (e.g. `request`) keep printing
// the error alone. These are CLI-level tests: they dispatch through the root
// command exactly as the real binary does, so they fail if anyone regresses
// the SilenceUsage wiring on the leaf commands (REVIEW-MUSTER-32's
// silenceRuntimeUsage helper) or "fixes" the inconsistency by blanket-
// suppressing usage for flag misuse too.

// runRM25CLI executes one full root-command invocation the way the real
// binary would and captures both output channels. It returns the error the
// CLI would print on stderr (main.go: `fmt.Fprintf(os.Stderr, "Error: %v\n")`)
// plus whatever cobra itself wrote to its out/err writers — the usage block
// would land in one of those buffers if the leaf's SilenceUsage were false.
func runRM25CLI(t *testing.T, cfg *config.Config, args ...string) (error, string, string) {
	t.Helper()

	root := NewRootCommand(cfg)
	var outBuf, errBuf bytes.Buffer
	root.SetOut(&outBuf)
	root.SetErr(&errBuf)
	root.SetArgs(args)
	err := root.Execute()

	return err, outBuf.String(), errBuf.String()
}

// rm25TestConfig returns a config rooted in temp directories so the CLI test
// never reads or writes the real user config / persisted-command store.
func rm25TestConfig(t *testing.T) *config.Config {
	t.Helper()
	return &config.Config{
		ConfigDir:             t.TempDir(),
		PersistedCommandsPath: filepath.Join(t.TempDir(), "commands.json"),
	}
}

// TestRM25_FailingJSONRPC_NoUsageBlock is the row's acceptance assertion: a
// failing jsonrpc call (unreachable endpoint — loopback port 1, connection
// refused instantly, no external network) reports the error and no Usage
// block on any output channel.
func TestRM25_FailingJSONRPC_NoUsageBlock(t *testing.T) {
	execErr, out, errOut := runRM25CLI(t, rm25TestConfig(t),
		"protocol", "jsonrpc", "--endpoint", "http://127.0.0.1:1", "--method", "add")

	// The stderr line the CLI prints carries the real error, not noise.
	require.Error(t, execErr)
	assert.NotEmpty(t, execErr.Error())

	// No Usage/Flags block on stdout or stderr.
	assert.NotContains(t, out, "Usage:")
	assert.NotContains(t, errOut, "Usage:")
}

// TestRM25_FailingJSONRPC_MissingEndpointFlag_NoUsageBlock pins the fully
// offline failure mode named in the row's measured facts
// (`protocol jsonrpc --method boom`): the missing --endpoint is a runtime
// RunE error, so it prints one line and no usage block.
func TestRM25_FailingJSONRPC_MissingEndpointFlag_NoUsageBlock(t *testing.T) {
	execErr, out, errOut := runRM25CLI(t, rm25TestConfig(t),
		"protocol", "jsonrpc", "--method", "boom")

	require.Error(t, execErr)
	assert.Contains(t, execErr.Error(), "--endpoint is required")

	assert.NotContains(t, out, "Usage:")
	assert.NotContains(t, errOut, "Usage:")
}

// TestRM25_FailingJSONRPC_FlagMisuse_StillShowsUsage guards the fence: usage
// suppression is scoped to runtime failures. Flag misuse must still surface
// the usage block (the FlagErrorFunc inside silenceRuntimeUsage un-silences
// it), so the only way to pass the row's no-usage assertions is the correct
// wiring, not global SilenceUsage.
func TestRM25_FailingJSONRPC_FlagMisuse_StillShowsUsage(t *testing.T) {
	execErr, out, errOut := runRM25CLI(t, rm25TestConfig(t),
		"protocol", "jsonrpc", "--no-such-rm25-flag")

	require.Error(t, execErr)
	assert.Contains(t, strings.Join([]string{out, errOut}, "\n"), "Usage:",
		"flag misuse must still print the usage block")
}

// TestRM25_Inventory_RuntimeError_NoUsageBlock extends the row's assertion to
// the inventory subcommands: a remove against an empty (temp-dir) inventory
// store reports "not found" as one line with no usage block.
func TestRM25_Inventory_RuntimeError_NoUsageBlock(t *testing.T) {
	execErr, out, errOut := runRM25CLI(t, rm25TestConfig(t),
		"inventory", "remove", "--host", "http://rm25.example.invalid")

	require.Error(t, execErr)
	assert.Contains(t, execErr.Error(), "not found")

	assert.NotContains(t, out, "Usage:")
	assert.NotContains(t, errOut, "Usage:")
}

// TestRM25_DataPlane_Request_RuntimeError_Unchanged pins the other half of
// the row: data-plane behavior is unchanged. The `request` verb already
// printed the error alone; it must keep doing so — same one-line shape, no
// usage block, error text intact. The dial-error wording is OS-specific
// (Windows: "connectex: ... actively refused it"), so pin the endpoint the
// error must name and the retry wrapper, not the platform's message.
func TestRM25_DataPlane_Request_RuntimeError_Unchanged(t *testing.T) {
	execErr, out, errOut := runRM25CLI(t, rm25TestConfig(t),
		"request", "GET", "http://127.0.0.1:1")

	require.Error(t, execErr)
	assert.NotEmpty(t, execErr.Error())
	assert.Contains(t, execErr.Error(), "127.0.0.1:1")
	assert.Contains(t, execErr.Error(), "request failed after")

	assert.NotContains(t, out, "Usage:")
	assert.NotContains(t, errOut, "Usage:")
}
