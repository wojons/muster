package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/prometheus/common/expfmt"
	"github.com/prometheus/common/model"
	"github.com/stretchr/testify/require"
	"github.com/wojons/muster/internal/builtin"
	"github.com/wojons/muster/internal/monitoring"
	"github.com/wojons/muster/pkg/config"
)

// cliInvocationsFromRecord reads the completion record and returns the total
// recorded invocations across every (command, status) label combination.
func cliInvocationsFromRecord(t *testing.T, path string) float64 {
	t.Helper()
	raw, err := os.ReadFile(path)
	require.NoError(t, err, "completion record must exist")
	parser := expfmt.NewTextParser(model.UTF8Validation)
	families, err := parser.TextToMetricFamilies(strings.NewReader(string(raw)))
	require.NoError(t, err, "completion record must parse:\n%s", raw)
	family, ok := families["muster_cli_invocations_total"]
	require.True(t, ok, "invocations family missing from record:\n%s", raw)
	var total float64
	for _, metric := range family.GetMetric() {
		total += metric.GetCounter().GetValue()
	}
	return total
}

// TestCLICompletionRecord_ConcurrentInvocationsAreExact is the DF-064
// acceptance guard: N concurrent invocations must record exactly N. Before
// the cross-process lock, every concurrent writer read the same stale record
// and the later rename won, silently dropping the earlier invocations (the
// live measurement: 40 parallel `version` runs recorded 12, and 7 before
// that on the discovery host).
func TestCLICompletionRecord_ConcurrentInvocationsAreExact(t *testing.T) {
	if !monitoring.TextfileLockSupported() {
		t.Skip("advisory flock is a no-op on this platform (filelock_other.go): cross-process exactness is not claimed on windows")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "muster_cli.prom")
	t.Setenv("MUSTER_CLI_METRICS_PATH", path)

	root := builtin.NewRootCommand(&config.Config{Version: "test"})

	// Warm-up: initialize cobra's lazily-built flag sets once (the command
	// tree is only read concurrently below) and create the record file.
	recordCLICompletion(root, []string{"version"}, nil, time.Millisecond)

	const concurrency = 24 // above the -P8 parallelism of the live repro
	var wg sync.WaitGroup
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// The tree is shared: cobra's Find mutates finder state on the
			// commands it traverses, so cliCommandLabel serializes that call
			// (cliLabelMu). Concurrent Find on one tree otherwise data-races
			// under -race; in production recordCLICompletion runs once per
			// process on a single-owner tree, and the mutex costs one lock.
			recordCLICompletion(root, []string{"version"}, nil, 2*time.Millisecond)
		}()
	}
	wg.Wait()

	total := cliInvocationsFromRecord(t, path)
	require.Equal(t, float64(1+concurrency), total,
		"every concurrent invocation must be recorded exactly once")
}

// TestCLICompletionRecord_LockFailureIsNonFatal pins the DF-064 failure
// policy: when the lock cannot be taken, the invocation is still recorded,
// run() (and therefore the command's exit code) is unaffected, and the
// warning is printed at most once per process.
func TestCLICompletionRecord_LockFailureIsNonFatal(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root: a permission-denied lock file cannot be simulated")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "muster_cli.prom")
	t.Setenv("MUSTER_CLI_METRICS_PATH", path)

	// A read-only lock file cannot be opened for writing, so the
	// cross-process lock acquisition fails while the textfile itself stays
	// fully writable in the same directory.
	require.NoError(t, os.WriteFile(path+".lock", []byte("locked"), 0o444))

	// Capture warnings and reset the at-most-once guard for this test.
	var warned bytes.Buffer
	origWriter := cliCompletionWarnWriter
	origWarned := cliCompletionLockWarned.Load()
	t.Cleanup(func() {
		cliCompletionWarnWriter = origWriter
		cliCompletionLockWarned.Store(origWarned)
	})
	cliCompletionWarnWriter = &warned
	cliCompletionLockWarned.Store(false)

	require.NoError(t, runWithArgs(t, "version"), "a lock failure must not change the exit code")
	require.Equal(t, float64(1), cliInvocationsFromRecord(t, path),
		"the invocation must still be recorded without the lock")
	require.Contains(t, warned.String(), "warning: cli completion lock",
		"the lock failure must warn on stderr")

	// A second failing acquisition must not warn again (at most once).
	require.NoError(t, runWithArgs(t, "version"))
	count := strings.Count(warned.String(), "warning: cli completion lock")
	require.Equal(t, 1, count, "the lock-failure warning must be emitted at most once, got %d:\n%s", count, warned.String())
	require.Equal(t, float64(2), cliInvocationsFromRecord(t, path),
		"both unlocked invocations must still be recorded")
}
