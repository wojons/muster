# Verdict: INT-CI-013-R2

**Task:** macOS ARM64 watcher EBADF recurrence: real fsnotify stop plus deterministic config read
**Evaluated:** 2026-12-02T20:17:28.723637
**Result:** ✓ PASS

## Criteria

- ✓ **PROOF: go test ./pkg/config/ -run TestWatcher -count=20 exits 0 at the graded tree; pkg/config/watcher.go implements a real stop for the fsnotify watcher it creates so Watcher.Stop closes the watch and its goroutine ends; pkg/config/watcher_test.go contains a test proving no change callback fires after Stop; go vet ./pkg/config/ and GOOS=darwin go vet ./pkg/config/ both exit 0. FAILIF: the fix only skips or deletes TestWatcher_GetConfig, or Stop leaves the watch goroutine running, or the bad-file-descriptor read is silenced by removing the config read.**
  - go test ./pkg/config/ -run TestWatcher -count=20 -> 'ok github.com/wojons/muster/pkg/config 16.079s' EXIT 0. watcher.go WatchConfig creates its own fsnotify.Watcher (line 55) and stores it in w.watcher (line 63); Stop() calls f.Close() (line 126) which closes the fsnotify Events/Errors channels, causing the watch goroutine's select to receive ok=false and return (defer close(done) at line 70); Stop waits on done with a 1s ceiling (lines 130-136). watcher_test.go TestWatcher_StopHaltsWatch (line 247) writes a file after Stop() and asserts no callback fires within 750ms. go vet ./pkg/config/ EXIT 0; GOOS=darwin go vet ./pkg/config/ EXIT 0. ReadInConfig is still called in the watch goroutine (watcher.go:83) — config read NOT removed. TestWatcher_GetConfig still present (line 166), not skipped/deleted (go test -run TestWatcher_GetConfig -count=20 EXIT 0).
- ✓ **Watcher.Stop must not deadlock when the onChange callback calls Stop synchronously (the watch goroutine cannot finish while the callback holds the lock).**
  - Stop() bounds the wait on done with time.After(time.Second) (watcher.go:130-136), warning instead of blocking forever. Verified by commit 7ae44696 and go test ./pkg/config/ -run TestWatcher_StopHaltsWatch -race -count=3 -> 'ok ... 3.275s' EXIT 0.

## Pipeline Stages

- ✓ **tier1**
  -   ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.014s
- ✓ **tier2**
  - COMPLETE
  ✓ PROOF: go test ./pkg/config/ -run TestWatcher -count=20 exits 0 at the graded tree; pkg/config/watcher.go implements a real stop for the fsnotify watcher it creates so Watcher.Stop closes the watch and its goroutine ends; pkg/config/watcher_test.go contains a test proving no change callback fires after Stop; go vet ./pkg/config/ and GOOS=darwin go vet ./pkg/config/ both exit 0. FAILIF: the fix only skips or deletes TestWatcher_GetConfig, or Stop leaves the watch goroutine running, or the bad-file-descriptor read is silenced by removing the config read.: go test ./pkg/config/ -run TestWatcher -count=20 -> 'ok github.com/wojons/muster/pkg/config 16.079s' EXIT 0. watcher.go WatchConfig creates its own fsnotify.Watcher (line 55) and stores it in w.watcher (line 63); Stop() calls f.Close() (line 126) which closes the fsnotify Events/Errors channels, causing the watch goroutine's select to receive ok=false and return (defer close(done) at line 70); Stop waits on done with a 1s ceiling (lines 130-136). watcher_test.go TestWatcher_StopHaltsWatch (line 247) writes a file after Stop() and asserts no callback fires within 750ms. go vet ./pkg/config/ EXIT 0; GOOS=darwin go vet ./pkg/config/ EXIT 0. ReadInConfig is still called in the watch goroutine (watcher.go:83) — config read NOT removed. TestWatcher_GetConfig still present (line 166), not skipped/deleted (go test -run TestWatcher_GetConfig -count=20 EXIT 0).
  ✓ Watcher.Stop must not deadlock when the onChange callback calls Stop synchronously (the watch goroutine cannot finish while the callback holds the lock).: Stop() bounds the wait on done with time.After(time.Second) (watcher.go:130-136), warning instead of blocking forever. Verified by commit 7ae44696 and go test ./pkg/config/ -run TestWatcher_StopHaltsWatch -race -count=3 -> 'ok ... 3.275s' EXIT 0.
The fix delivers a real fsnotify stop (Stop closes the watcher and the goroutine ends), keeps the deterministic EBADF-retrying config read, and all required test/vet commands exit 0.

## Summary

Stage tier1: PASS
    ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.014s

Stage tier2: PASS
  COMPLETE
  ✓ PROOF: go test ./pkg/config/ -run TestWatcher -count=20 exits 0 at the graded tree; pkg/config/watcher.go implements a real stop for the fsnotify watcher it creates so Watcher.Stop closes the watch and its goroutine ends; pkg/config/watcher_test.go contains a test proving no change callback fires after Stop; go vet ./pkg/config/ and GOOS=darwin go vet ./pkg/config/ both exit 0. FAILIF: the fix only skips or deletes TestWatcher_GetConfig, or Stop leaves the watch goroutine running, or the bad-file-descriptor read is silenced by removing the config read.: go test ./pkg/config/ -run TestWatcher -count=20 -> 'ok github.com/wojons/muster/pkg/config 16.079s' EXIT 0. watcher.go WatchConfig creates its own fsnotify.Watcher (line 55) and stores it in w.watcher (line 63); Stop() calls f.Close() (line 126) which closes the fsnotify Events/Errors channels, causing the watch goroutine's select to receive ok=false and return (defer close(done) at line 70); Stop waits on done with a 1s ceiling (lines 130-136). watcher_test.go TestWatcher_StopHaltsWatch (line 247) writes a file after Stop() and asserts no callback fires within 750ms. go vet ./pkg/config/ EXIT 0; GOOS=darwin go vet ./pkg/config/ EXIT 0. ReadInConfig is still called in the watch goroutine (watcher.go:83) — config read NOT removed. TestWatcher_GetConfig still present (line 166), not skipped/deleted (go test -run TestWatcher_GetConfig -count=20 EXIT 0).
  ✓ Watcher.Stop must not deadlock when the onChange callback calls Stop synchronously (the watch goroutine cannot finish while the callback holds the lock).: Stop() bounds the wait on done with time.After(time.Second) (watcher.go:130-136), warning instead of blocking forever. Verified by commit 7ae44696 and go test ./pkg/config/ -run TestWatcher_StopHaltsWatch -race -count=3 -> 'ok ... 3.275s' EXIT 0.
The fix delivers a real fsnotify stop (Stop closes the watcher and the goroutine ends), keeps the deterministic EBADF-retrying config read, and all required test/vet commands exit 0.

Review scope: repo-read (whole worktree; criteria source: task+derived)

Overall: PASS ✓
