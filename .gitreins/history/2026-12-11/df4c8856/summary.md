# Verdict: RELEASE-041

**Task:** Docker Build workflow must skip bookkeeping-only commits
**Evaluated:** 2026-12-11T01:20:07.574507
**Result:** ✓ PASS

## Criteria

- ✓ **PROOF: the command python3 scripts/ci-docker-paths-guard.py --selftest exits 0 on the graded tree, demonstrating in-tree that each of the three committed red fixtures under scripts/testdata/ci/ (docker-build-no-paths.yml, docker-build-no-bookkeeping-exclude.yml, docker-build-no-tags.yml) is rejected while the live .github/workflows/docker-build.yml is accepted; AND the live-file invocation python3 scripts/ci-docker-paths-guard.py .github/workflows/docker-build.yml exits 0. FAILIF: the selftest mode is missing or exits nonzero, or the live-file invocation exits nonzero on the graded tree, or the on.push block of .github/workflows/docker-build.yml loses the v* tags trigger or the pull_request trigger, or the paths list no longer covers Dockerfile and go.mod.**
  - python3 scripts/ci-docker-paths-guard.py --selftest -> 'OK: selftest — all three red fixtures rejected, live workflow accepted', EXIT=0. python3 scripts/ci-docker-paths-guard.py .github/workflows/docker-build.yml -> 'OK: docker-build.yml paths filter triggers all product paths, skips bookkeeping paths, and keeps the v* tag and pull_request triggers', EXIT=0. Each fixture individually rejected with the expected clause: docker-build-no-paths.yml -> 'FAIL clause (a): on.push is missing a paths filter' EXIT=1; docker-build-no-bookkeeping-exclude.yml -> 'FAIL clause (b): bookkeeping path releng/release-notes-RELEASE-036-evidence.log still triggers' EXIT=1; docker-build-no-tags.yml -> 'FAIL clause (c): on.push no longer carries the v* tag trigger' EXIT=1. FAILIF conditions all hold in .github/workflows/docker-build.yml: line 7 'tags: ['v*']', line 15 'pull_request:', lines 13-14 paths include 'go.mod' and 'Dockerfile'. All files confirmed committed via git ls-files.

## Pipeline Stages

- ✓ **tier1**
  -   ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.009s
- ✓ **tier2**
  - COMPLETE
  ✓ PROOF: the command python3 scripts/ci-docker-paths-guard.py --selftest exits 0 on the graded tree, demonstrating in-tree that each of the three committed red fixtures under scripts/testdata/ci/ (docker-build-no-paths.yml, docker-build-no-bookkeeping-exclude.yml, docker-build-no-tags.yml) is rejected while the live .github/workflows/docker-build.yml is accepted; AND the live-file invocation python3 scripts/ci-docker-paths-guard.py .github/workflows/docker-build.yml exits 0. FAILIF: the selftest mode is missing or exits nonzero, or the live-file invocation exits nonzero on the graded tree, or the on.push block of .github/workflows/docker-build.yml loses the v* tags trigger or the pull_request trigger, or the paths list no longer covers Dockerfile and go.mod. [band: pass]: python3 scripts/ci-docker-paths-guard.py --selftest -> 'OK: selftest — all three red fixtures rejected, live workflow accepted', EXIT=0. python3 scripts/ci-docker-paths-guard.py .github/workflows/docker-build.yml -> 'OK: docker-build.yml paths filter triggers all product paths, skips bookkeeping paths, and keeps the v* tag and pull_request triggers', EXIT=0. Each fixture individually rejected with the expected clause: docker-build-no-paths.yml -> 'FAIL clause (a): on.push is missing a paths filter' EXIT=1; docker-build-no-bookkeeping-exclude.yml -> 'FAIL clause (b): bookkeeping path releng/release-notes-RELEASE-036-evidence.log still triggers' EXIT=1; docker-build-no-tags.yml -> 'FAIL clause (c): on.push no longer carries the v* tag trigger' EXIT=1. FAILIF conditions all hold in .github/workflows/docker-build.yml: line 7 'tags: ['v*']', line 15 'pull_request:', lines 13-14 paths include 'go.mod' and 'Dockerfile'. All files confirmed committed via git ls-files.
The ci-docker-paths-guard.py selftest and live-file invocation both exit 0, all three red fixtures are correctly rejected with the expected clause failures, and the live docker-build.yml retains the v* tag trigger, pull_request trigger, and Dockerfile/go.mod paths.

## Summary

Stage tier1: PASS
    ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.009s

Stage tier2: PASS
  COMPLETE
  ✓ PROOF: the command python3 scripts/ci-docker-paths-guard.py --selftest exits 0 on the graded tree, demonstrating in-tree that each of the three committed red fixtures under scripts/testdata/ci/ (docker-build-no-paths.yml, docker-build-no-bookkeeping-exclude.yml, docker-build-no-tags.yml) is rejected while the live .github/workflows/docker-build.yml is accepted; AND the live-file invocation python3 scripts/ci-docker-paths-guard.py .github/workflows/docker-build.yml exits 0. FAILIF: the selftest mode is missing or exits nonzero, or the live-file invocation exits nonzero on the graded tree, or the on.push block of .github/workflows/docker-build.yml loses the v* tags trigger or the pull_request trigger, or the paths list no longer covers Dockerfile and go.mod. [band: pass]: python3 scripts/ci-docker-paths-guard.py --selftest -> 'OK: selftest — all three red fixtures rejected, live workflow accepted', EXIT=0. python3 scripts/ci-docker-paths-guard.py .github/workflows/docker-build.yml -> 'OK: docker-build.yml paths filter triggers all product paths, skips bookkeeping paths, and keeps the v* tag and pull_request triggers', EXIT=0. Each fixture individually rejected with the expected clause: docker-build-no-paths.yml -> 'FAIL clause (a): on.push is missing a paths filter' EXIT=1; docker-build-no-bookkeeping-exclude.yml -> 'FAIL clause (b): bookkeeping path releng/release-notes-RELEASE-036-evidence.log still triggers' EXIT=1; docker-build-no-tags.yml -> 'FAIL clause (c): on.push no longer carries the v* tag trigger' EXIT=1. FAILIF conditions all hold in .github/workflows/docker-build.yml: line 7 'tags: ['v*']', line 15 'pull_request:', lines 13-14 paths include 'go.mod' and 'Dockerfile'. All files confirmed committed via git ls-files.
The ci-docker-paths-guard.py selftest and live-file invocation both exit 0, all three red fixtures are correctly rejected with the expected clause failures, and the live docker-build.yml retains the v* tag trigger, pull_request trigger, and Dockerfile/go.mod paths.

Review scope: repo-read (whole worktree; criteria source: task)

Overall: PASS ✓
