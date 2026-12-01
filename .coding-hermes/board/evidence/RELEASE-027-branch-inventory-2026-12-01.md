# RELEASE-027 — Live inventory + classification of all remote heads of wojons/muster

Date: 2026-12-01. Baseline: `heads-all/main` = 4e4947e0 (worktree branch wt/RELEASE-027, base 4e4947e0).
Method (read-only, no ref mutation, no push):

- `git ls-remote --heads origin` → 37 remote heads (1 default `main` + 36 non-default).
- `git fetch origin '+refs/heads/*:refs/remotes/origin/heads-all/*'` → 37 refs fetched into the namespaced namespace; existing `refs/remotes/origin/*` untouched.
- Unreachable count per ref: `git rev-list --count refs/remotes/origin/heads-all/<ref> ^refs/remotes/origin/heads-all/main`.
- Path scope: `git diff --stat <main>...<ref> | tail -1` + `git diff --name-only <main>...<ref> | cut -d/ -f1 | sort | uniq -c | sort -rn | head -10`. NOTE: the two `axiom/*` branches have NO merge base with main (unrelated roots — legacy standalone product trees); two-dot `main..ref` tree diff used for their stat/dir numbers instead.
- Hygiene: sweep's per-ref gitleaks run recorded as INHERITED; gitleaks WAS on PATH (`/home/kara/.local/bin/gitleaks`) so each ref with unreachable commits was re-scanned: `gitleaks detect --source . --log-opts="<ref> ^<main>"` → **no leaks found** on all 10 (counts scanned: axiom-rebuild 249; axiom/audit-logging-01 92/94 — 2 merge commits excluded by gitleaks' range; jitter/jitter-probe 3; review-muster-6 10; wt/GAP-032-recheck 5; each of the five singletons 1).

## Drift vs the sweep row (34 heads / 365 unreachable across 9 refs)

| metric | row (6cf32c9e) | live (4e4947e0) | delta |
|---|---|---|---|
| remote heads | 34 | 37 | +3 |
| refs with unreachable commits | 9 | 10 | +1 |
| total unreachable commits | 365 | 366 | +1 |

All nine of the row's per-ref counts re-confirmed identical today (249, 94, 10, 5, 3, 1, 1, 1, 1). The +1 head/commit is `wt/RELEASE-026` (head 1ece877e, 1 unreachable commit) — a new non-default ref not in the row's nine. The remaining +2 heads are additional FULLY MERGED refs. Gitleaks re-run adds to the inherited claim, does not replace it.

## Classification legend

- **FULLY MERGED** — unreachable count = 0; branch tip content is already on main; deletion is safe housekeeping (not performed here; NO ref mutation).
- **RETAINED** — owner/purpose stated in the row (legacy axiom product histories, old review branch, probe branch, historic wt/ branch); keep, review-by 2027-01-15.
- **OWNER-PENDING** — retained until an explicit owner decision; no deletion; review-by 2027-01-15 (assigned where purpose/content is unknown or the branch holds real code changes not on main).

## Inventory table — 36 non-default refs (classification count: unclassified = 0)

| ref | unreachable commits | path-scope summary | classification | owner/purpose | review-by | notes |
|---|---|---|---|---|---|---|
| axiom-rebuild | 249 | 3052 files changed, 613087(+)/180523(-) vs main (no merge base; 2-dot diff); dirs: .memory-bank 897, .opencode 533, pkg 464, .coding-hermes 311, .axiom 188, internal 185, .gitreins 114, demo 65, docs 62, specs 55 | RETAINED | legacy axiom product history (separate root, unrelated to main) | 2027-01-15 | gitleaks re-run on 249 unreachable commits: no leaks found |
| axiom/audit-logging-01 | 94 | 2333 files changed, 298076(+)/380948(-) vs main (no merge base; 2-dot diff); dirs: .opencode 481, .coding-hermes 314, specs 291, pkg 265, .axiom 194, .gitreins 114, internal 92, docs 78, demo 74, .memory-bank 68 | RETAINED | legacy axiom product history (audit-logging line) | 2027-01-15 | gitleaks re-run: no leaks found (92 commits scanned; 2 merges excluded by range) |
| jitter/jitter-probe | 3 | 1 file changed, 11(+)/3(-); dirs: .github | RETAINED | probe branch (row-stated) | 2027-01-15 | content confined to .github workflow probe |
| review-muster-6 | 10 | 9 files changed, 523(+)/195(-); dirs: demo 5, .coding-hermes 2, pkg 1, docs 1 | RETAINED | old review branch (row-stated) | 2027-01-15 | gitleaks re-run on 10 commits: no leaks found |
| wt/GAP-032-recheck-20261111-194840 | 5 | 8 files changed, 135(+)/2(-); dirs: .coding-hermes 7, docs 1 | RETAINED | historic wt/ worktree branch (row-stated) | 2027-01-15 | content is board/docs recheck fixes superseded by later main (4e4947e0 closes DOC-22/25, README-051-R2) |
| wt/INT-CI-14-guard | 1 | 1 file changed, 40(+)/13(-); dirs: pkg | OWNER-PENDING | wt/ historic worktree branch; guard-path pkg change NOT on main | 2027-01-15 | owner decision needed: adopt (rebase/cherry-pick) or drop |
| wt/INT-CI-14-tenant | 1 | 2 files changed, 44(+)/3(-); dirs: pkg | OWNER-PENDING | wt/ historic worktree branch; tenant-path pkg change NOT on main | 2027-01-15 | owner decision needed: adopt or drop |
| wt/OBS-MUSTER-4 | 1 | 5 files changed, 126(+)/185(-); dirs: internal 3, docs 2 | OWNER-PENDING | wt/ historic worktree branch; internal/docs change NOT on main | 2027-01-15 | matches row's singleton count (1) |
| wt/RELEASE-026 | 1 | 4 files changed, 147(+)/105(-); dirs: cmd 2, pkg 1, demo 1 | OWNER-PENDING | purpose unknown — new ref absent from row's nine | 2027-01-15 | +1 unreachable commit explains row drift 365→366; owner decision needed |
| wt/REVIEW-MUSTER-21 | 1 | 5 files changed, 41(+)/4(-); dirs: internal 2, docs 2, README.md 1 | OWNER-PENDING | wt/ historic review branch; doc/internal change NOT on main | 2027-01-15 | matches row's singleton count (1) |
| qa/muster-2026-11-13-04-14-58 | 0 | — | FULLY MERGED | qa run branch | n/a | tip ab0db608 |
| wt/DF-029 | 0 | — | FULLY MERGED | historic wt/ branch | n/a | tip 586ea5fb |
| wt/DF-036 | 0 | — | FULLY MERGED | historic wt/ branch | n/a | tip d16ec319 |
| wt/DF-037 | 0 | — | FULLY MERGED | historic wt/ branch | n/a | tip a7aa5079 |
| wt/DF-040 | 0 | — | FULLY MERGED | historic wt/ branch | n/a | tip 8172f3e5 |
| wt/DF-MUSTER-6-r2 | 0 | — | FULLY MERGED | historic wt/ branch | n/a | tip a3e62c86 |
| wt/FLK-001 | 0 | — | FULLY MERGED | historic wt/ branch | n/a | tip 8c8646e6 |
| wt/GAP-032-20261102-191337 | 0 | — | FULLY MERGED | historic wt/ branch | n/a | tip a64c67c4 |
| wt/INT-CI-016 | 0 | — | FULLY MERGED | historic wt/ branch | n/a | tip 90ab1379 |
| wt/INT-CI-017 | 0 | — | FULLY MERGED | historic wt/ branch | n/a | tip 315143ab |
| wt/INT-CI-14-combined | 0 | — | FULLY MERGED | historic wt/ branch | n/a | tip 56e0332a |
| wt/OBS-MUSTER-4-INTEGRATION | 0 | — | FULLY MERGED | historic wt/ branch | n/a | tip b5cddc54 |
| wt/PROTO-008 | 0 | — | FULLY MERGED | historic wt/ branch | n/a | tip 2fe63411 |
| wt/QA-MUSTER-030 | 0 | — | FULLY MERGED | historic wt/ branch | n/a | tip 8d8def9b |
| wt/QA-MUSTER-038 | 0 | — | FULLY MERGED | historic wt/ branch | n/a | tip 97645c5c |
| wt/QA-MUSTER-12 | 0 | — | FULLY MERGED | historic wt/ branch | n/a | tip 0699588b |
| wt/QA-MUSTER-6 | 0 | — | FULLY MERGED | historic wt/ branch | n/a | tip 023fed3a |
| wt/README-045 | 0 | — | FULLY MERGED | historic wt/ branch | n/a | tip 8e63ea3f |
| wt/RELEASE-014-V-20261114-093105 | 0 | — | FULLY MERGED | historic wt/ verification branch | n/a | tip a149d8fb |
| wt/RELEASE-018-V-20261114-090305 | 0 | — | FULLY MERGED | historic wt/ verification branch | n/a | tip 16a7134b |
| wt/RELEASE-019 | 0 | — | FULLY MERGED | historic wt/ branch | n/a | tip 5991dda2 |
| wt/RELEASE-020 | 0 | — | FULLY MERGED | historic wt/ branch | n/a | tip 39f8ef10 |
| wt/RELEASE-025-V-20261115-060428 | 0 | — | FULLY MERGED | historic wt/ verification branch | n/a | tip 8fc71496 |
| wt/RELEASE-029 | 0 | — | FULLY MERGED | historic wt/ branch | n/a | tip 72eb628b |
| wt/REVIEW-MUSTER-13 | 0 | — | FULLY MERGED | historic wt/ review branch | n/a | tip f0b97c6c |
| wt/WAVE-RECOVERY-2026-11-13-02-37-29 | 0 | — | FULLY MERGED | historic wt/ wave-recovery branch | n/a | tip 472cae62 |

Totals: 36 non-default refs = 26 FULLY MERGED + 5 RETAINED + 5 OWNER-PENDING; **unclassified = 0**.
Total unreachable commits across non-default refs: 249+94+10+5+3+1+1+1+1+1 = **366**.

## Hygiene & constraints

- NO ref mutation: no branch deletes, no push, no force-anything; the only write to git refs was the ordinary `git fetch` into the NEW namespace `refs/remotes/origin/heads-all/*`.
- gitleaks: sweep ran it per-ref with zero findings — that claim is recorded as inherited. Because a gitleaks binary WAS on PATH, this artifact additionally carries a fresh re-run over the 10 refs holding unreachable commits (366 commits; 364 scanned directly — see merge-commit note for axiom/audit-logging-01): zero findings on every ref.
- Deletion remains out of scope; all FULLY MERGED branches are listed so a future owner-gated cleanup can act on them.
