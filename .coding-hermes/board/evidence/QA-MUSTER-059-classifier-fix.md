# QA-MUSTER-059 — chaos-disconnect grades FAIL when the cut suite ran and failed

## Defect

In the fleet QA harness `/home/kara/.hermes/scripts/bunker-qa.sh` (NOT git-tracked,
424,037 bytes), the chaos-disconnect cell's classifier ladder (remote-script heredoc,
src lines ~4611-4632) graded on rc shape, not on the suite's failure record. The row
verified the original defect: the final arm graded ANY non-zero rc as
OK "fails fast on disconnect", so a cut suite that executed fully and RED-failed
(rc=1, disc.log ending `--- FAIL: TestSubscribe_DurationTruncatesCleanly (0.15s)`
then `FAIL github.com/wojons/muster/pkg/protocol/graphql 4.419s`) was graded OK.

At fix time the file already carried an interim inversion (QA-CONSENSUS-046,
2026-11-30) that graded EVERY non-zero rc FAIL — the opposite over-fire: no failure
record required, so a genuinely fast clean exit also graded FAIL. This row's fix
reconciles both directions: grade on the FAILURE RECORD.

## Fix applied to bunker-qa.sh

In the final `else` arm only (after all rc=0 / rc=124 / rc=127 / infra-signature
branches have had their chance), scan disc.log for go-suite FAILURE signatures
(`^--- FAIL` or `^FAIL `): present -> FAIL naming every distinct failing package
and test (comma-joined from disc.log); absent -> the original
OK "fails fast on disconnect" arm. rc=0/124/127 and all infra branches' semantics
are untouched; heredoc `\$` escaping preserved exactly.

Exact diff hunk (`diff -u bunker-qa.sh.pre-QA-MUSTER-059 bunker-qa.sh`, one hunk):

```diff
@@ -4618,18 +4618,28 @@
 elif suite_deps_missing \$LOGD/disc.log; then cell chaos-disconnect UNVERIFIED "missing test dependencies — the suite NEVER RAN, so the network cut was never exercised; INFRA-FAIL, not a disconnect result (rc=\$disc_rc): \$(suite_deps_missing_cause \$LOGD/disc.log)"
 elif native_runner_missing \$LOGD/disc.log; then cell chaos-disconnect UNVERIFIED "native runner missing (rc=\$disc_rc) - the suite NEVER RAN, so the network cut was never exercised; INFRA-FAIL, not a disconnect result: \$(native_runner_missing_cause \$LOGD/disc.log)"
 else
-  # QA-CONSENSUS-046 (2026-11-30): the old final arm graded ANY non-zero rc as
-  # OK "fails fast on disconnect" — a RED go suite (rc=1) under the cut was read
-  # as the success arm and the summary printed "suite green under the cut" over
-  # a FAIL log (consensus qa-2026-11-28-1536: internal/llm,
-  # TestLLMClient_FastFailOnInvalidKey, suite rc=1). Reaching this arm means the
-  # suite RAN (no infra-refusal classifier above fired) and exited non-zero, so
-  # grade FAIL with the failing package + failing test + suite rc extracted from
-  # the log. OK is not emitted here; rc=0 stays INFO (arm above: suite passes
-  # under the cut = no network dependency).
-  disc_fail_pkg=\$(grep -m1 '^FAIL[[:space:]]' \$LOGD/disc.log 2>/dev/null | awk '{print \$2}')
-  disc_fail_test=\$(grep -m1 '^--- FAIL' \$LOGD/disc.log 2>/dev/null | awk '{print \$3}')
-  cell chaos-disconnect FAIL "suite RED under the cut: failing package \${disc_fail_pkg:-unknown}, failing test \${disc_fail_test:-unknown}, suite rc=\$disc_rc — a non-zero suite exit is a failing suite, not a fast-fail success (QA-CONSENSUS-046): \$(grep -m1 '^--- FAIL' \$LOGD/disc.log 2>/dev/null | head -1)"; fi
+  # QA-CONSENSUS-046 (2026-11-30) + QA-MUSTER-059 (2026-12-01): the old final arm
+  # graded ANY non-zero rc as OK "fails fast on disconnect" — a RED go suite
+  # (rc=1) under the cut was read as the success arm and the summary printed
+  # "suite green under the cut" over a FAIL log (consensus qa-2026-11-28-1536,
+  # TestLLMClient_FastFailOnInvalidKey). A later interim fix inverted that too
+  # far: it graded EVERY non-zero rc FAIL, re-falsifying the fast-exit shape in
+  # the opposite direction. Reaching this arm means the suite RAN (no
+  # infra-refusal classifier above fired) and exited non-zero, so grade on the
+  # FAILURE RECORD, not the rc shape: a red go suite leaves '--- FAIL: Test...'
+  # lines plus a 'FAIL <pkg> <dur>' summary in disc.log, so grade FAIL naming
+  # every distinct failing package and test. A non-zero rc whose log carries NO
+  # failure record is genuinely a fast, clean exit — keep the original
+  # OK "fails fast on disconnect" arm (QA-MUSTER-059). rc=0 stays INFO (arm
+  # above: suite passes under the cut = no network dependency).
+  if grep -qE '^(--- FAIL|FAIL[[:space:]])' \$LOGD/disc.log 2>/dev/null; then
+    disc_fail_pkgs=\$(grep '^FAIL[[:space:]]' \$LOGD/disc.log 2>/dev/null | awk '{print \$2}' | sort -u | paste -sd, -)
+    disc_fail_tests=\$(grep '^--- FAIL' \$LOGD/disc.log 2>/dev/null | awk '{print \$3}' | sort -u | paste -sd, -)
+    disc_fail_line=\$(grep -m1 '^--- FAIL' \$LOGD/disc.log 2>/dev/null | head -1)
+    cell chaos-disconnect FAIL "suite RED under the cut: failing package(s) \${disc_fail_pkgs:-unknown}, failing test(s) \${disc_fail_tests:-unknown}, suite rc=\$disc_rc — the cut suite ran and left a failure record in disc.log; graded on the record, not the rc (QA-CONSENSUS-046 + QA-MUSTER-059): \$disc_fail_line"
+  else
+    cell chaos-disconnect OK "fails fast on disconnect (rc=\$disc_rc; disc.log carries no '--- FAIL'/'FAIL' record — QA-MUSTER-059: an rc without a failure record is not a red suite)"
+  fi; fi
 
 # 7 · chaos-shutdown — SIGTERM stop/restart + SIGKILL recovery (docker path)
```

## bash -n

```
$ bash -n /home/kara/.hermes/scripts/bunker-qa.sh
(no output)
exit 0  (prior run in the same tick printed: BASH_N_EXIT=0)
$ bash -n /home/kara/.hermes/scripts/bunker-qa.sh   [run again after diff capture]
(no output, exit_code 0)
```

## Fixture proof

`/home/kara/.hermes/cache/scratch/qa059-fixture/classifier-fixture.sh` + `runner.sh`:
a standalone reconstruction of the patched ladder slice (src lines 4611-4632, the
heredoc `\$` escapes resolved), with the infra predicate greps copied verbatim from
bunker-qa.sh (`build_incomplete_cause` ~2347, `go_suite_env_failure` ~2365,
`native_runner_missing_cause` ~2516, `suite_deps_missing_cause` ~2539,
`disconnect_log_valid` ~4585). Fixture logs in `logs/`. Note: of the existing infra
branches, none matches the row's example string "dial tcp: connection refused"
(`grep -c 'dial tcp' bunker-qa.sh` -> 0 matches), so fixture C uses a real
infra signature (`native_runner_missing`) and cases E1/E2 additionally pin the
dial-tcp shapes; fixture F pins infra-arm precedence over a FAIL record.

Full runner output verbatim (`bash /home/kara/.hermes/cache/scratch/qa059-fixture/runner.sh`):

```
=== fixture [A: cut suite ran and failed (FAIL record)] (rc=1) ===
cell chaos-disconnect FAIL "suite RED under the cut: failing package(s) github.com/wojons/muster/pkg/protocol/graphql, failing test(s) TestSubscribe_DurationTruncatesCleanly, suite rc=1 — the cut suite ran and left a failure record in disc.log; graded on the record, not the rc (QA-CONSENSUS-046 + QA-MUSTER-059): --- FAIL: TestSubscribe_DurationTruncatesCleanly (0.15s)"
VERDICT: PASS — grade contains 'FAIL "suite RED under the cut: failing package(s) github.com/wojons/muster/pkg/protocol/graphql, failing test(s) TestSubscribe_DurationTruncatesCleanly'

=== fixture [B: fast-exit rc=1 with NO failure record] (rc=1) ===
cell chaos-disconnect OK "fails fast on disconnect (rc=1; disc.log carries no '--- FAIL'/'FAIL' record — QA-MUSTER-059: an rc without a failure record is not a red suite)"
VERDICT: PASS — grade contains 'OK "fails fast on disconnect'

=== fixture [C: infra signature (runner missing) wins over rc] (rc=1) ===
cell chaos-disconnect UNVERIFIED "native runner missing (rc=1) - the suite NEVER RAN, so the network cut was never exercised; INFRA-FAIL, not a disconnect result: bash: go: command not found"
VERDICT: PASS — grade contains 'UNVERIFIED "native runner missing'

=== fixture [AC3: completed FAIL-free suite rc=0] (rc=0) ===
cell chaos-disconnect INFO "passes with network cut (no network dep)"
VERDICT: PASS — grade contains 'INFO "passes with network cut'

=== fixture [E1: dial-tcp noise, NO FAIL record -> OK] (rc=1) ===
cell chaos-disconnect OK "fails fast on disconnect (rc=1; disc.log carries no '--- FAIL'/'FAIL' record — QA-MUSTER-059: an rc without a failure record is not a red suite)"
VERDICT: PASS — grade contains 'OK "fails fast on disconnect'

=== fixture [E2: dial-tcp WITH FAIL record -> FAIL] (rc=1) ===
cell chaos-disconnect FAIL "suite RED under the cut: failing package(s) github.com/wojons/muster/pkg/protocol/graphql, failing test(s) TestSubscribe_Dial, suite rc=1 — the cut suite ran and left a failure record in disc.log; graded on the record, not the rc (QA-CONSENSUS-046 + QA-MUSTER-059): --- FAIL: TestSubscribe_Dial (0.03s)"
VERDICT: PASS — grade contains 'FAIL "suite RED under the cut: failing package(s) github.com/wojons/muster/pkg/protocol/graphql, failing test(s) TestSubscribe_Dial'

=== fixture [F: go env infra signature wins over FAIL record] (rc=1) ===
cell chaos-disconnect INFO "ENV-BLOCKED: the go suite failed because the test host lacks a build tool (make on JIT agents, measured 2026-09-19) — the disconnect cut was exercised against a broken build, no disconnect finding (rc=1): exec: "make": executable file not found in $PATH"
VERDICT: PASS — grade contains 'INFO "ENV-BLOCKED'

ALL FIXTURES PASS
```

Acceptance criteria mapping:
- AC1: fixtures A and E2 (FAIL record, rc=1 -> FAIL naming package + test).
- AC2: fixtures C (native runner missing -> UNVERIFIED) and F (go env -> ENV-BLOCKED);
  all prior branches untouched, infra precedence intact.
- AC3: fixture B (fast-exit rc=1, no record -> OK "fails fast on disconnect") and
  fixture AC3 (completed FAIL-free suite rc=0 -> INFO, unchanged arm).

## Residual

Full bunker QA battery NOT rerun this tick — no clean agent available in this wave
(reproducer tree 7d187222 named in the row; that tree's cut-suite run is the
originating evidence). The classifier was proven against the real ladder logic via
the 7-fixture runner above plus `bash -n`; a live-battery confirmation on a clean
agent remains open.
