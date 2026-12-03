# Verdict: INT-CI-013-R2

**Task:** macOS ARM64 watcher EBADF recurrence: real fsnotify stop plus deterministic config read
**Evaluated:** 2026-12-03T02:15:17.130883
**Result:** ✓ PASS

## Criteria

- ✓ **PROOF: go test ./pkg/config/ -run TestWatcher -count=20 exits 0 at the graded tree; pkg/config/watcher.go implements a real stop for the fsnotify watcher it creates so Watcher.Stop closes the watch and its goroutine ends; pkg/config/watcher_test.go contains a test proving no change callback fires after Stop; go vet ./pkg/config/ and GOOS=darwin go vet ./pkg/config/ both exit 0. FAILIF: the fix only skips or deletes TestWatcher_GetConfig, or Stop leaves the watch goroutine running, or the bad-file-descriptor read is silenced by removing the config read.**
  - go test ./pkg/config/ -run TestWatcher -count=20 → 'ok github.com/wojons/muster/pkg/config 16.228s' EXIT 0. watcher.go Stop() (line 126) calls f.Close() on the stored *fsnotify.Watcher; fsnotify v1.10.1 fsnotify.go:363 documents 'Close removes all watches and closes the Events channel', so the watch goroutine's `case e, ok := <-f.Events` (watcher.go:76-78) receives ok=false and returns, firing `defer close(done)` (line 70). watcher_test.go TestWatcher_StopHaltsWatch (line 249) writes the file, confirms the callback fires, calls Stop(), drains the channel, rewrites the file, and asserts no callback fires within 750ms. go vet ./pkg/config/ → EXIT 0; GOOS=darwin go vet ./pkg/config/ → EXIT 0. TestWatcher_GetConfig still present (watcher_test.go:160) and passes; the config read (w.v.ReadInConfig) remains in watch() at watcher.go:89, not removed.
- ✓ **Stop leaves the watch goroutine running (derived: goroutine actually terminates)**
  - Stop() waits on the done channel (watcher.go:133-141) with a 1s timeout and logs a warning if not closed. The watch goroutine has `defer close(done)` (line 70) and returns when f.Close() closes the Events channel. TestWatcher_StopHaltsWatch completes in 0.75s with no 'config watcher did not stop within 1s' warning, proving done closes promptly. go test ./pkg/config/ -run TestWatcher -count=5 -race → 'ok ... 5.110s' EXIT 0, no data races or leaked-goroutine failures.
- ✓ **Deterministic config read: concurrent ReadInConfig/Unmarshal serialized (derived)**
  - watcher.go adds configMu sync.RWMutex; the watch goroutine holds configMu.Lock() around w.v.ReadInConfig() (lines 88-90) and GetConfig holds configMu.RLock() around w.v.Unmarshal (lines 146-148), serializing the read/unmarshal pair that previously raced and produced EBADF. The readInConfig retry helper in watcher_test.go is test-setup only, not the production fix.

## Pipeline Stages

- ✓ **tier1**
  -   ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.012s
- ✓ **tier2**
  - COMPLETE
  ✓ PROOF: go test ./pkg/config/ -run TestWatcher -count=20 exits 0 at the graded tree; pkg/config/watcher.go implements a real stop for the fsnotify watcher it creates so Watcher.Stop closes the watch and its goroutine ends; pkg/config/watcher_test.go contains a test proving no change callback fires after Stop; go vet ./pkg/config/ and GOOS=darwin go vet ./pkg/config/ both exit 0. FAILIF: the fix only skips or deletes TestWatcher_GetConfig, or Stop leaves the watch goroutine running, or the bad-file-descriptor read is silenced by removing the config read.: go test ./pkg/config/ -run TestWatcher -count=20 → 'ok github.com/wojons/muster/pkg/config 16.228s' EXIT 0. watcher.go Stop() (line 126) calls f.Close() on the stored *fsnotify.Watcher; fsnotify v1.10.1 fsnotify.go:363 documents 'Close removes all watches and closes the Events channel', so the watch goroutine's `case e, ok := <-f.Events` (watcher.go:76-78) receives ok=false and returns, firing `defer close(done)` (line 70). watcher_test.go TestWatcher_StopHaltsWatch (line 249) writes the file, confirms the callback fires, calls Stop(), drains the channel, rewrites the file, and asserts no callback fires within 750ms. go vet ./pkg/config/ → EXIT 0; GOOS=darwin go vet ./pkg/config/ → EXIT 0. TestWatcher_GetConfig still present (watcher_test.go:160) and passes; the config read (w.v.ReadInConfig) remains in watch() at watcher.go:89, not removed.
  ✓ Stop leaves the watch goroutine running (derived: goroutine actually terminates): Stop() waits on the done channel (watcher.go:133-141) with a 1s timeout and logs a warning if not closed. The watch goroutine has `defer close(done)` (line 70) and returns when f.Close() closes the Events channel. TestWatcher_StopHaltsWatch completes in 0.75s with no 'config watcher did not stop within 1s' warning, proving done closes promptly. go test ./pkg/config/ -run TestWatcher -count=5 -race → 'ok ... 5.110s' EXIT 0, no data races or leaked-goroutine failures.
  ✓ Deterministic config read: concurrent ReadInConfig/Unmarshal serialized (derived): watcher.go adds configMu sync.RWMutex; the watch goroutine holds configMu.Lock() around w.v.ReadInConfig() (lines 88-90) and GetConfig holds configMu.RLock() around w.v.Unmarshal (lines 146-148), serializing the read/unmarshal pair that previously raced and produced EBADF. The readInConfig retry helper in watcher_test.go is test-setup only, not the production fix.
The fix delivers a real fsnotify stop (Stop closes the watcher, ending the goroutine) plus a configMu-serialized config read, with a test proving no callback fires after Stop and all required test/vet commands exiting 0.

## Summary

Stage tier1: PASS
    ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.012s

Stage tier2: PASS
  COMPLETE
  ✓ PROOF: go test ./pkg/config/ -run TestWatcher -count=20 exits 0 at the graded tree; pkg/config/watcher.go implements a real stop for the fsnotify watcher it creates so Watcher.Stop closes the watch and its goroutine ends; pkg/config/watcher_test.go contains a test proving no change callback fires after Stop; go vet ./pkg/config/ and GOOS=darwin go vet ./pkg/config/ both exit 0. FAILIF: the fix only skips or deletes TestWatcher_GetConfig, or Stop leaves the watch goroutine running, or the bad-file-descriptor read is silenced by removing the config read.: go test ./pkg/config/ -run TestWatcher -count=20 → 'ok github.com/wojons/muster/pkg/config 16.228s' EXIT 0. watcher.go Stop() (line 126) calls f.Close() on the stored *fsnotify.Watcher; fsnotify v1.10.1 fsnotify.go:363 documents 'Close removes all watches and closes the Events channel', so the watch goroutine's `case e, ok := <-f.Events` (watcher.go:76-78) receives ok=false and returns, firing `defer close(done)` (line 70). watcher_test.go TestWatcher_StopHaltsWatch (line 249) writes the file, confirms the callback fires, calls Stop(), drains the channel, rewrites the file, and asserts no callback fires within 750ms. go vet ./pkg/config/ → EXIT 0; GOOS=darwin go vet ./pkg/config/ → EXIT 0. TestWatcher_GetConfig still present (watcher_test.go:160) and passes; the config read (w.v.ReadInConfig) remains in watch() at watcher.go:89, not removed.
  ✓ Stop leaves the watch goroutine running (derived: goroutine actually terminates): Stop() waits on the done channel (watcher.go:133-141) with a 1s timeout and logs a warning if not closed. The watch goroutine has `defer close(done)` (line 70) and returns when f.Close() closes the Events channel. TestWatcher_StopHaltsWatch completes in 0.75s with no 'config watcher did not stop within 1s' warning, proving done closes promptly. go test ./pkg/config/ -run TestWatcher -count=5 -race → 'ok ... 5.110s' EXIT 0, no data races or leaked-goroutine failures.
  ✓ Deterministic config read: concurrent ReadInConfig/Unmarshal serialized (derived): watcher.go adds configMu sync.RWMutex; the watch goroutine holds configMu.Lock() around w.v.ReadInConfig() (lines 88-90) and GetConfig holds configMu.RLock() around w.v.Unmarshal (lines 146-148), serializing the read/unmarshal pair that previously raced and produced EBADF. The readInConfig retry helper in watcher_test.go is test-setup only, not the production fix.
The fix delivers a real fsnotify stop (Stop closes the watcher, ending the goroutine) plus a configMu-serialized config read, with a test proving no callback fires after Stop and all required test/vet commands exiting 0.

Review scope: repo-read (whole worktree; criteria source: task+derived)

Overall: PASS ✓
