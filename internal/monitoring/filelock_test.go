package monitoring

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

// readLockCounter reads the file-backed counter a lock test keeps in target.
func readLockCounter(t *testing.T, target string) int {
	t.Helper()
	raw, err := os.ReadFile(target)
	require.NoError(t, err)
	n, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	require.NoError(t, err, "counter file must hold an integer, got %q", raw)
	return n
}

// TestAcquireTextfileLock_SerializesConcurrentWriters is the DF-064
// concurrency guard at the primitive level: N concurrent read-increment-write
// cycles through the lock record exactly N increments. Unlocked, the cycle
// loses updates — the CLI symptom was 40 parallel invocations recorded 7.
func TestAcquireTextfileLock_SerializesConcurrentWriters(t *testing.T) {
	if !lockSupported() {
		t.Skip("advisory flock is a no-op on this platform (filelock_other.go): cross-process serialization is not claimed on windows")
	}
	const writers = 24 // above the -P8 parallelism of the live repro

	dir := t.TempDir()
	target := filepath.Join(dir, "counter.prom")
	require.NoError(t, os.WriteFile(target, []byte("0\n"), 0o644))

	var wg sync.WaitGroup
	for i := 0; i < writers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			release, err := AcquireTextfileLock(target)
			if err != nil {
				t.Errorf("acquire lock: %v", err)
				return
			}
			defer func() { _ = release() }()

			n := readLockCounter(t, target) + 1
			if err := os.WriteFile(target, []byte(fmt.Sprintf("%d\n", n)), 0o644); err != nil {
				t.Errorf("write counter: %v", err)
			}
		}()
	}
	wg.Wait()

	require.Equal(t, writers, readLockCounter(t, target),
		"every locked read-increment-write cycle must survive the rename-free rewrite")
}

// TestAcquireTextfileLock_ReleaseAllowsReacquire pins the release half of the
// contract: after release a second acquisition succeeds immediately and holds
// the lock again.
func TestAcquireTextfileLock_ReleaseAllowsReacquire(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "counter.prom")

	release, err := AcquireTextfileLock(target)
	require.NoError(t, err, "first acquisition must succeed")
	require.NotNil(t, release, "a successful acquisition must return a release function")

	// The sidecar exists next to the textfile and is NOT a .prom file, so the
	// textfile collector never scrapes it.
	require.FileExists(t, target+".lock", "the lock sidecar must live next to the textfile")
	require.NotEqual(t, ".prom", filepath.Ext(target+".lock"),
		"the sidecar must not be scrapeable by the textfile collector")

	require.NoError(t, release(), "release must succeed")

	release2, err := AcquireTextfileLock(target)
	require.NoError(t, err, "release must allow reacquisition")
	require.NoError(t, release2(), "the second release must succeed")
}

// TestAcquireTextfileLock_FailureReturnsError pins the failure contract that
// makes the caller's non-fatal policy possible: an unopenable lock file
// returns an error (never a release func), so the CLI completion path can
// warn once and proceed.
func TestAcquireTextfileLock_FailureReturnsError(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("running as root: a permission-denied lock file cannot be simulated")
	}

	dir := t.TempDir()
	target := filepath.Join(dir, "counter.prom")

	// A read-only lock file cannot be opened O_RDWR, so acquisition fails.
	require.NoError(t, os.WriteFile(target+".lock", []byte("x"), 0o444))

	release, err := AcquireTextfileLock(target)
	require.Error(t, err, "an unopenable lock file must fail the acquisition")
	require.Nil(t, release, "a failed acquisition must not return a release function")
}
