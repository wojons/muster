# Verdict: INT-CI-013-R2

**Task:** macOS ARM64 watcher EBADF recurrence: real fsnotify stop plus deterministic config read
**Evaluated:** 2026-12-03T02:07:15.456031
**Result:** ✓ PASS

## Criteria

- ✓ **PROOF: go test ./pkg/config/ -run TestWatcher -count=20 exits 0 at the graded tree; pkg/config/watcher.go implements a real stop for the fsnotify watcher it creates so Watcher.Stop closes the watch and its goroutine ends; pkg/config/watcher_test.go contains a test proving no change callback fires after Stop; go vet ./pkg/config/ and GOOS=darwin go vet ./pkg/config/ both exit 0. FAILIF: the fix only skips or deletes TestWatcher_GetConfig, or Stop leaves the watch goroutine running, or the bad-file-descriptor read is silenced by removing the config read.**
  - go test ./pkg/config/ -run TestWatcher -count=20 -> 'ok github.com/wojons/muster/pkg/config 16.237s' EXIT:0 (also -race variant passes). watcher.go Stop() closes the fsnotify watcher via f.Close() (watcher.go:118) and waits on the done channel (watcher.go:123); the watch goroutine ends via defer close(done) (watcher.go:66) when f.Close() closes the Events channel. watcher_test.go:250 TestWatcher_StopHaltsWatch proves no callback fires after Stop (writes file post-Stop, asserts no change within 750ms). go vet ./pkg/config/ -> EXIT:0; GOOS=darwin go vet ./pkg/config/ -> EXIT:0. FAILIF not triggered: TestWatcher_GetConfig still present and passes (go test -run TestWatcher_GetConfig -v -> PASS); Stop does not leave goroutine running (f.Close + done wait); ReadInConfig still called at watcher.go:83 (config read not removed).
- ✓ **Watcher.Stop must actually terminate the watch goroutine (not merely set a flag)**
  - watcher.go:118 f.Close() closes fsnotify's Events channel, causing watch()'s 'case e, ok := <-f.Events' to return on ok=false, then defer close(done) (watcher.go:66) fires, and Stop waits on <-done (watcher.go:123). TestWatcher_StopHaltsWatch (watcher_test.go:250) empirically proves no callback after Stop.
- ✓ **The EBADF recurrence must be addressed by serializing config reads (configMu) so a read does not race with fd close, not by deleting the read**
  - watcher.go:82-84 configMu.Lock guards ReadInConfig in watch(); watcher.go:146-147 configMu.RLock guards Unmarshal in GetConfig(). ReadInConfig still present (not removed). readInConfig EBADF retry helper (watcher_test.go:14) plus TestWatcher_GetConfigRetriesTransientEBADF cover the deterministic-read path.

## Pipeline Stages

- ✓ **tier1**
  -   ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.019s
- ✓ **tier2**
  - COMPLETE
  ✓ PROOF: go test ./pkg/config/ -run TestWatcher -count=20 exits 0 at the graded tree; pkg/config/watcher.go implements a real stop for the fsnotify watcher it creates so Watcher.Stop closes the watch and its goroutine ends; pkg/config/watcher_test.go contains a test proving no change callback fires after Stop; go vet ./pkg/config/ and GOOS=darwin go vet ./pkg/config/ both exit 0. FAILIF: the fix only skips or deletes TestWatcher_GetConfig, or Stop leaves the watch goroutine running, or the bad-file-descriptor read is silenced by removing the config read.: go test ./pkg/config/ -run TestWatcher -count=20 -> 'ok github.com/wojons/muster/pkg/config 16.237s' EXIT:0 (also -race variant passes). watcher.go Stop() closes the fsnotify watcher via f.Close() (watcher.go:118) and waits on the done channel (watcher.go:123); the watch goroutine ends via defer close(done) (watcher.go:66) when f.Close() closes the Events channel. watcher_test.go:250 TestWatcher_StopHaltsWatch proves no callback fires after Stop (writes file post-Stop, asserts no change within 750ms). go vet ./pkg/config/ -> EXIT:0; GOOS=darwin go vet ./pkg/config/ -> EXIT:0. FAILIF not triggered: TestWatcher_GetConfig still present and passes (go test -run TestWatcher_GetConfig -v -> PASS); Stop does not leave goroutine running (f.Close + done wait); ReadInConfig still called at watcher.go:83 (config read not removed).
  ✓ Watcher.Stop must actually terminate the watch goroutine (not merely set a flag): watcher.go:118 f.Close() closes fsnotify's Events channel, causing watch()'s 'case e, ok := <-f.Events' to return on ok=false, then defer close(done) (watcher.go:66) fires, and Stop waits on <-done (watcher.go:123). TestWatcher_StopHaltsWatch (watcher_test.go:250) empirically proves no callback after Stop.
  ✓ The EBADF recurrence must be addressed by serializing config reads (configMu) so a read does not race with fd close, not by deleting the read: watcher.go:82-84 configMu.Lock guards ReadInConfig in watch(); watcher.go:146-147 configMu.RLock guards Unmarshal in GetConfig(). ReadInConfig still present (not removed). readInConfig EBADF retry helper (watcher_test.go:14) plus TestWatcher_GetConfigRetriesTransientEBADF cover the deterministic-read path.
The fix delivers a real fsnotify stop (Stop closes the watcher and joins the goroutine via a done channel) plus configMu-serialized deterministic reads, with a test proving no callback fires after Stop; all required test/vet commands exit 0 and no FAILIF condition is triggered.

## Summary

Stage tier1: PASS
    ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.019s

Stage tier2: PASS
  COMPLETE
  ✓ PROOF: go test ./pkg/config/ -run TestWatcher -count=20 exits 0 at the graded tree; pkg/config/watcher.go implements a real stop for the fsnotify watcher it creates so Watcher.Stop closes the watch and its goroutine ends; pkg/config/watcher_test.go contains a test proving no change callback fires after Stop; go vet ./pkg/config/ and GOOS=darwin go vet ./pkg/config/ both exit 0. FAILIF: the fix only skips or deletes TestWatcher_GetConfig, or Stop leaves the watch goroutine running, or the bad-file-descriptor read is silenced by removing the config read.: go test ./pkg/config/ -run TestWatcher -count=20 -> 'ok github.com/wojons/muster/pkg/config 16.237s' EXIT:0 (also -race variant passes). watcher.go Stop() closes the fsnotify watcher via f.Close() (watcher.go:118) and waits on the done channel (watcher.go:123); the watch goroutine ends via defer close(done) (watcher.go:66) when f.Close() closes the Events channel. watcher_test.go:250 TestWatcher_StopHaltsWatch proves no callback fires after Stop (writes file post-Stop, asserts no change within 750ms). go vet ./pkg/config/ -> EXIT:0; GOOS=darwin go vet ./pkg/config/ -> EXIT:0. FAILIF not triggered: TestWatcher_GetConfig still present and passes (go test -run TestWatcher_GetConfig -v -> PASS); Stop does not leave goroutine running (f.Close + done wait); ReadInConfig still called at watcher.go:83 (config read not removed).
  ✓ Watcher.Stop must actually terminate the watch goroutine (not merely set a flag): watcher.go:118 f.Close() closes fsnotify's Events channel, causing watch()'s 'case e, ok := <-f.Events' to return on ok=false, then defer close(done) (watcher.go:66) fires, and Stop waits on <-done (watcher.go:123). TestWatcher_StopHaltsWatch (watcher_test.go:250) empirically proves no callback after Stop.
  ✓ The EBADF recurrence must be addressed by serializing config reads (configMu) so a read does not race with fd close, not by deleting the read: watcher.go:82-84 configMu.Lock guards ReadInConfig in watch(); watcher.go:146-147 configMu.RLock guards Unmarshal in GetConfig(). ReadInConfig still present (not removed). readInConfig EBADF retry helper (watcher_test.go:14) plus TestWatcher_GetConfigRetriesTransientEBADF cover the deterministic-read path.
The fix delivers a real fsnotify stop (Stop closes the watcher and joins the goroutine via a done channel) plus configMu-serialized deterministic reads, with a test proving no callback fires after Stop; all required test/vet commands exit 0 and no FAILIF condition is triggered.

Review scope: repo-read (whole worktree; criteria source: task+derived)

Overall: PASS ✓
