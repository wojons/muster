# Verdict: RELEASE-039

**Task:** SARIF upload must be authorized and its failure visible
**Evaluated:** 2026-12-11T01:18:29.091446
**Result:** ✗ FAIL

## Criteria

- — **PROOF: the command python3 scripts/ci-sarif-guard.py --selftest exits 0 on the graded tree, demonstrating in-tree that an embedded masked workflow (missing security-job permissions plus a truthy continue-on-error upload step) is rejected and a fixed workflow is accepted; AND the command python3 scripts/ci-sarif-guard.py .github/workflows/build.yml exits 0 on the graded tree printing its OK line. FAILIF: the selftest mode is missing or exits nonzero, or the live-file guard run exits nonzero on the graded tree, or the step whose uses is github/codeql-action/upload-sarif carries a continue-on-error key in .github/workflows/build.yml. The Trivy scan-execution step's continue-on-error is out of scope.**
  - python3 scripts/ci-sarif-guard.py --selftest -> exit_code 0, output 'OK: selftest — masked workflow rejected, fixed workflow accepted'. python3 scripts/ci-sarif-guard.py .github/workflows/build.yml -> exit_code 0, output 'OK: security job permissions grant security-events: write + contents: read; SARIF upload step has no continue-on-error'. The upload-sarif step (build.yml:112-116, uses github/codeql-action/upload-sarif@v3) carries no continue-on-error key; the two continue-on-error:true lines (build.yml:104 Docker build step, build.yml:108 Trivy scan step) are out of scope. Selftest mode exists (scripts/ci-sarif-guard.py:selftest) and exits 0.

## Could NOT verify — needs human review

- **PROOF: the command python3 scripts/ci-sarif-guard.py --selftest exits 0 on the graded tree, demonstrating in-tree that an embedded masked workflow (missing security-job permissions plus a truthy continue-on-error upload step) is rejected and a fixed workflow is accepted; AND the command python3 scripts/ci-sarif-guard.py .github/workflows/build.yml exits 0 on the graded tree printing its OK line. FAILIF: the selftest mode is missing or exits nonzero, or the live-file guard run exits nonzero on the graded tree, or the step whose uses is github/codeql-action/upload-sarif carries a continue-on-error key in .github/workflows/build.yml. The Trivy scan-execution step's continue-on-error is out of scope.** — python3 scripts/ci-sarif-guard.py --selftest -> exit_code 0, output 'OK: selftest — masked workflow rejected, fixed workflow accepted'. python3 scripts/ci-sarif-guard.py .github/workflows/build.yml -> exit_code 0, output 'OK: security job permissions grant security-events: write + contents: read; SARIF upload step has no continue-on-error'. The upload-sarif step (build.yml:112-116, uses github/codeql-action/upload-sarif@v3) carries no continue-on-error key; the two continue-on-error:true lines (build.yml:104 Docker build step, build.yml:108 Trivy scan step) are out of scope. Selftest mode exists (scripts/ci-sarif-guard.py:selftest) and exits 0.
  - What would settle it: not named

## Pipeline Stages

- ✓ **tier1**
  -   ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.014s
- ✗ **tier2**
  - COMPLETE
  — PROOF: the command python3 scripts/ci-sarif-guard.py --selftest exits 0 on the graded tree, demonstrating in-tree that an embedded masked workflow (missing security-job permissions plus a truthy continue-on-error upload step) is rejected and a fixed workflow is accepted; AND the command python3 scripts/ci-sarif-guard.py .github/workflows/build.yml exits 0 on the graded tree printing its OK line. FAILIF: the selftest mode is missing or exits nonzero, or the live-file guard run exits nonzero on the graded tree, or the step whose uses is github/codeql-action/upload-sarif carries a continue-on-error key in .github/workflows/build.yml. The Trivy scan-execution step's continue-on-error is out of scope. [band: pass]: python3 scripts/ci-sarif-guard.py --selftest -> exit_code 0, output 'OK: selftest — masked workflow rejected, fixed workflow accepted'. python3 scripts/ci-sarif-guard.py .github/workflows/build.yml -> exit_code 0, output 'OK: security job permissions grant security-events: write + contents: read; SARIF upload step has no continue-on-error'. The upload-sarif step (build.yml:112-116, uses github/codeql-action/upload-sarif@v3) carries no continue-on-error key; the two continue-on-error:true lines (build.yml:104 Docker build step, build.yml:108 Trivy scan step) are out of scope. Selftest mode exists (scripts/ci-sarif-guard.py:selftest) and exits 0.
  ✗ Coverage FAILED — not verifiable — needs human review: PROOF: the command python3 scripts/ci-sarif-guard.py --selftest exits 0 on the graded tree, demonstrating in-tree that an embedded masked workflow (missing security-job permissions plus a truthy continue-on-error upload step) is rejected and a fixed workflow is accepted; AND the command python3 scripts/ci-sarif-guard.py .github/workflows/build.yml exits 0 on the graded tree printing its OK line. FAILIF: the selftest mode is missing or exits nonzero, or the live-file guard run exits nonzero on the graded tree, or the step whose uses is github/codeql-action/upload-sarif carries a continue-on-error key in .github/workflows/build.yml. The Trivy scan-execution step's continue-on-error is out of scope.
The SARIF guard script exists, its selftest and live-file run both exit 0 with the expected OK lines, and the upload-sarif step in build.yml carries no continue-on-error key, satisfying all FAILIF conditions.

## Summary

Stage tier1: PASS
    ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.014s

Stage tier2: FAIL
  COMPLETE
  — PROOF: the command python3 scripts/ci-sarif-guard.py --selftest exits 0 on the graded tree, demonstrating in-tree that an embedded masked workflow (missing security-job permissions plus a truthy continue-on-error upload step) is rejected and a fixed workflow is accepted; AND the command python3 scripts/ci-sarif-guard.py .github/workflows/build.yml exits 0 on the graded tree printing its OK line. FAILIF: the selftest mode is missing or exits nonzero, or the live-file guard run exits nonzero on the graded tree, or the step whose uses is github/codeql-action/upload-sarif carries a continue-on-error key in .github/workflows/build.yml. The Trivy scan-execution step's continue-on-error is out of scope. [band: pass]: python3 scripts/ci-sarif-guard.py --selftest -> exit_code 0, output 'OK: selftest — masked workflow rejected, fixed workflow accepted'. python3 scripts/ci-sarif-guard.py .github/workflows/build.yml -> exit_code 0, output 'OK: security job permissions grant security-events: write + contents: read; SARIF upload step has no continue-on-error'. The upload-sarif step (build.yml:112-116, uses github/codeql-action/upload-sarif@v3) carries no continue-on-error key; the two continue-on-error:true lines (build.yml:104 Docker build step, build.yml:108 Trivy scan step) are out of scope. Selftest mode exists (scripts/ci-sarif-guard.py:selftest) and exits 0.
  ✗ Coverage FAILED — not verifiable — needs human review: PROOF: the command python3 scripts/ci-sarif-guard.py --selftest exits 0 on the graded tree, demonstrating in-tree that an embedded masked workflow (missing security-job permissions plus a truthy continue-on-error upload step) is rejected and a fixed workflow is accepted; AND the command python3 scripts/ci-sarif-guard.py .github/workflows/build.yml exits 0 on the graded tree printing its OK line. FAILIF: the selftest mode is missing or exits nonzero, or the live-file guard run exits nonzero on the graded tree, or the step whose uses is github/codeql-action/upload-sarif carries a continue-on-error key in .github/workflows/build.yml. The Trivy scan-execution step's continue-on-error is out of scope.
The SARIF guard script exists, its selftest and live-file run both exit 0 with the expected OK lines, and the upload-sarif step in build.yml carries no continue-on-error key, satisfying all FAILIF conditions.

Review scope: repo-read (whole worktree; criteria source: task)

Overall: FAIL ✗
