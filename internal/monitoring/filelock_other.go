//go:build !unix

package monitoring

import "os"

// lockExclusive is a no-op on platforms without flock (windows and other
// non-UNIX targets): the CLI completion record falls back to the previous
// last-writer-wins behavior instead of failing the command. See
// AcquireTextfileLock.
func lockExclusive(f *os.File) error { return nil }

// unlockExclusive is the matching no-op release.
func unlockExclusive(f *os.File) error { return nil }

// lockSupported reports whether lockExclusive actually serializes: false on
// targets without flock, where the completion record keeps last-writer-wins
// behavior (see AcquireTextfileLock).
func lockSupported() bool { return false }
