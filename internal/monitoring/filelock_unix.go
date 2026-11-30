//go:build unix

package monitoring

import (
	"os"
	"syscall"
)

// lockExclusive takes an exclusive advisory flock on f, blocking until the
// lock is available. Advisory locks bind the open file description, so
// independent processes — and independent fds in one process — serialize
// against each other. See AcquireTextfileLock.
func lockExclusive(f *os.File) error {
	return syscall.Flock(int(f.Fd()), syscall.LOCK_EX)
}

// unlockExclusive releases the lock taken by lockExclusive.
func unlockExclusive(f *os.File) error {
	return syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
}

// lockSupported reports whether lockExclusive actually serializes: true on
// unix targets, where flock is real.
func lockSupported() bool { return true }
