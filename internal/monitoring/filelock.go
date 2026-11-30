package monitoring

import (
	"fmt"
	"os"
	"path/filepath"
)

// AcquireTextfileLock takes an exclusive advisory lock on the textfile's lock
// sidecar (<path>.lock) so the CLI completion record's read-merge-rename
// cycle is serialized across PROCESSES, not just goroutines (DF-064):
// without it, two concurrent invocations each read the same stale record and
// the later rename wins, silently dropping every earlier one. The lock is
// blocking: concurrent invocations queue and each one folds the previous
// writer's record in.
//
// The sidecar lives next to the textfile so it inherits the same directory
// and permissions story. node_exporter's textfile collector reads only *.prom
// files, so the sidecar is invisible to scrapes; it is intentionally left in
// place after release because removing it would race a concurrent
// acquisition back into last-writer-wins.
//
// On platforms without flock (windows and other non-UNIX targets) the lock
// is a no-op that always succeeds; those builds keep the previous
// last-writer-wins behavior rather than failing the command.
//
// TextfileLockSupported reports whether the textfile advisory lock actually
// serializes on this build: true on unix targets, false where flock is a
// no-op (windows and other non-UNIX targets). Callers that require exact
// cross-process counting — tests, in particular — must gate on it.
func TextfileLockSupported() bool { return lockSupported() }

// Callers treat lock failure as non-fatal: the CLI completion path warns at
// most once on stderr and proceeds without cross-process serialization, and
// the command's exit code is never affected by the completion record.
func AcquireTextfileLock(path string) (release func() error, err error) {
	if path == "" {
		return nil, fmt.Errorf("textfile lock: empty path")
	}
	lockPath := path + ".lock"
	if err := os.MkdirAll(filepath.Dir(lockPath), 0o755); err != nil {
		return nil, fmt.Errorf("textfile lock %s: create directory: %w", lockPath, err)
	}
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, fmt.Errorf("textfile lock %s: open: %w", lockPath, err)
	}
	if err := lockExclusive(f); err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("textfile lock %s: flock: %w", lockPath, err)
	}
	return func() error {
		defer func() { _ = f.Close() }()
		return unlockExclusive(f)
	}, nil
}
