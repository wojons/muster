# QA-MUSTER-025-R2-R2 — chaos-disconnect cut-window baseline sizing: CLOSED (verification + inherited-fix completion)

Row: QA-MUSTER-025-R2-R2 (P2 recurrence) · gitreins task QA-MUSTER-025-R2-R2 (inherited
in_progress from the 2026-12-05 landing session) · tick muster-foreman-2026-12-06-14-08-07
· tested HEAD 005c7419917e7cd61e189d9b7e58157168b022fc (muster, board tip = product tip).

## Defect (recap)

`disc_window` collapsed to the BUNKER_QA_DISCONNECT_TIMEOUT floor (240s) because suite_dur
was assigned only inside the ci-pass act-fallback else-arm; a passing act leg left it unset
and a genuine full suite hit rc=124, grading FAIL "HANGS when network is cut" — a false
product verdict.

## Disposition of the fix

The fix was implemented in the harness (`~/.hermes/scripts/bunker-qa.sh`, not tracked in
muster) by the 2026-12-05 harness session (regression rig shipped 2026-12-05 10:39 -0500)
and had been running in production batteries since (voice-mode-ops 2026-12-05 19:37 harvest
already carries the ladder). This tick inherited the in_progress gitreins task, reconciled
its criteria against the shipped code, completed the missing live muster arm, and closed.

Ladder now in bunker-qa.sh (~L4794-4830): baseline = tests cell's measured wall time
(TEST_RC=0, non-vacuous) → else ci-pass native fallback (nat_rc=0, suite_dur>0) →
disc_window = baseline*2 + 30, floored only when NO baseline exists; rc=124 with a baseline
grades FAIL HANGS naming the baseline + source; rc=124 with NO baseline grades UNVERIFIED
"BLOCKED" naming QA-MUSTER-025-R2-R2, never FAIL HANGS.

## PROOF — code level (rendered remote script via `__gen-remote`)

| Guard | Result |
|---|---|
| test_bunker_qa_disconnect_baseline.sh (rig, all 3 legs + window-math drive) | 35 passed, 0 failed |
| bash -n on rendered remote script | clean (inside rig) |
| test_bunker_qa_act_grade.sh (pre-existing) | 37 passed, 0 failed |
| test_bunker_qa_classifier.sh (pre-existing) | 98 passed, 0 failed (after 3 stale-assertion reconciliations, below) |

Guard reconciliations made this tick (all stale assertions vs landed semantic changes —
the harness behavior was correct in every case; each fix is commented in the guard file):

1. `test_bunker_qa_classifier.sh` L181 end-anchor hunted the retired
   `else cell chaos-disconnect OK "chaos-disconnect tests: fails fast` arm; re-anchored to
   the current OK arm + its closing `fi; fi` (QA-MUSTER-059 chain-tail rewrite).
2. Same guard L767 expected `OK` for rc=1 + `--- FAIL` record — the OLD semantics that
   QA-MUSTER-059 deliberately flipped (red suite under the cut now grades FAIL; live-verified
   on crier 2026-12-05 battery). Flipped the assertion to FAIL and added the paired
   fails-fast-stays-OK arm. Also re-anchored the docker_build lockstep `dbb` to the real
   invocation shape (`docker build -f "$DOCKERFILE_PATH"`), because QA-MUSTER-060's
   qa_docker_build_context() docstrings quote `docker build -f ./...` above and inside the
   cell and the old first-mention anchor matched those comments.
3. Same guard L861 required a `GOTOOLCHAIN=local` preflight — QA-MUSTER-051's landed
   floor-derived bootstrap probes the effective toolchain with `GOTOOLCHAIN=auto`
   (bunker-qa.sh L3259, self-described at L3267); assertion updated to the auto probe.

Cross-project live evidence for AC2 (no-baseline → UNVERIFIED, not FAIL HANGS): trouble
battery 2026-12-06 06:00Z graded chaos-disconnect UNVERIFIED with the exact new arm text
("BLOCKED: cut window 240s ran WITHOUT a completed full-suite baseline … UNVERIFIED per
QA-MUSTER-025-R2-R2, not FAIL HANGS").

## PROOF — live muster battery (this tick, agent-side arms)

Battery: `BUNKER_QA_PROJECT_IDENTITY=muster bash ~/.hermes/scripts/bunker-qa.sh launch
/home/kara/wojons/muster` → agent 38a0c756 @ bunker-mvp, launched 2026-12-06T14:19Z,
collected 15:16Z. Durable evidence
`~/.hermes/qa/evidence/muster/qa-20261206T151627Z/` EVIDENCE-SHA256
f263fc62700b4d8738c4fb9ea9142e811cef4fefa2cab32b22b5ccaedb650f32 (29 rows; per-cell logs
qa-logs-3748227). Log evidence quoted below from that directory.

AC1 — window derived from a completed baseline, never the bare floor (the FAILIF arm,
live): the act leg FAILED this battery (ci-pass act rc=124 inside the Trivy job → no
ci-pass-native fallback), yet the tests cell was OK, so the ladder sized the window from
the tests-cell baseline (300.268s package-time sum in tests.log → window 2×300.268+30 =
630s). Under the cut the suite's package-time sum was 280.742s (disc.log) — 40.7s MORE
than the 240s floor. A floor-sized window would have killed the cut (rc=124 → UNVERIFIED);
instead the cut completed rc=0 → the applied window provably exceeded the floor and came
from the measured baseline.

AC3 — the cut completes and the package set reconciles with the baseline:
disc.log = 55 `ok` packages, res.log = 55 `ok` packages, name sets IDENTICAL
(diff empty both directions), with `github.com/wojons/muster/test/security` and
`github.com/wojons/muster/test/upgrade` both present in the cut run. No 240s HANG marker;
NETWORK_CUT_APPLIED at disc.log line 1. Cell verdict: chaos-disconnect INFO "passes with
network cut (no network dep)" (rc=0 arm — correct classification).

AC2 — no-baseline arm: proven by rig drive (baseline 200 → 430; baseline 100 → floor 240;
nat_rc=1 / passing-act-defect-shape → floor 240 src=none) + the live trouble battery above.

Other cells this battery (context): fresh-install OK, lint OK, tests OK, docker_build OK,
compose_config OK, upgrade OK, chaos-resource PASS, chaos-errorpath INFO, ui-probe INFO;
ci-pass FAIL / ci-act UNVERIFIED (act sandbox timeout inside the Trivy job — infra, not
product; graded honestly by the harness).

## Verify arm

`bash ~/.hermes/scripts/bunker-qa.sh` on this tree completed the cut with the reconciled
package set (above) and the battery collected with rc=0. Post-ladder muster-specific AC3
was measured here for the first time; the 2026-11-28 measurement (53 packages complete at
7d187222) predates the ladder code.

## Close

- gitreins task QA-MUSTER-025-R2-R2: task complete → tier-2 judge verdict (see
  .gitreins/history/<date>/<run>/verdict.json).
- Board row closed from the judged state; evidence commit is this file's commit.
