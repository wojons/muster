# Verdict: RELEASE-039

**Task:** SARIF upload must be authorized and its failure visible
**Evaluated:** 2026-12-11T02:53:30.236688
**Result:** ✓ PASS

## Criteria

- ✓ **PROOF: the command python3 scripts/ci-sarif-guard.py --selftest exits 0 on the graded tree, demonstrating in-tree that an embedded masked workflow (missing security-job permissions plus a truthy continue-on-error upload step) is rejected and a fixed workflow is accepted; AND the command python3 scripts/ci-sarif-guard.py .github/workflows/build.yml exits 0 on the graded tree printing its OK line. FAILIF: the selftest mode is missing or exits nonzero, or the live-file guard run exits nonzero on the graded tree, or the step whose uses is github/codeql-action/upload-sarif carries a continue-on-error key in .github/workflows/build.yml. The Trivy scan-execution step's continue-on-error is out of scope.**
  - python3 scripts/ci-sarif-guard.py --selftest -> exit 0, output 'OK: selftest — masked workflow rejected, continue-on-error-masked workflow rejected, fixed workflow accepted' (proves both red directions and the green direction in-tree). python3 scripts/ci-sarif-guard.py .github/workflows/build.yml -> exit 0, output 'OK: security job permissions grant security-events: write + contents: read; SARIF upload step has no continue-on-error'. build.yml: the 'Upload Trivy scan results to GitHub Security tab' step (uses github/codeql-action/upload-sarif@v3) carries only if: and with: keys, no continue-on-error; the only continue-on-error: true is on the aquasecurity/trivy-action step, which is out of scope.

## Pipeline Stages

- ✓ **tier1**
  -   ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.012s
- ✓ **tier2**
  - COMPLETE
  ✓ PROOF: the command python3 scripts/ci-sarif-guard.py --selftest exits 0 on the graded tree, demonstrating in-tree that an embedded masked workflow (missing security-job permissions plus a truthy continue-on-error upload step) is rejected and a fixed workflow is accepted; AND the command python3 scripts/ci-sarif-guard.py .github/workflows/build.yml exits 0 on the graded tree printing its OK line. FAILIF: the selftest mode is missing or exits nonzero, or the live-file guard run exits nonzero on the graded tree, or the step whose uses is github/codeql-action/upload-sarif carries a continue-on-error key in .github/workflows/build.yml. The Trivy scan-execution step's continue-on-error is out of scope. [band: pass]: python3 scripts/ci-sarif-guard.py --selftest -> exit 0, output 'OK: selftest — masked workflow rejected, continue-on-error-masked workflow rejected, fixed workflow accepted' (proves both red directions and the green direction in-tree). python3 scripts/ci-sarif-guard.py .github/workflows/build.yml -> exit 0, output 'OK: security job permissions grant security-events: write + contents: read; SARIF upload step has no continue-on-error'. build.yml: the 'Upload Trivy scan results to GitHub Security tab' step (uses github/codeql-action/upload-sarif@v3) carries only if: and with: keys, no continue-on-error; the only continue-on-error: true is on the aquasecurity/trivy-action step, which is out of scope.
The SARIF upload guard's selftest and live-file run both exit 0 on the graded tree, and the upload-sarif step carries no continue-on-error key, satisfying the criterion.

## Summary

Stage tier1: PASS
    ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.012s

Stage tier2: PASS
  COMPLETE
  ✓ PROOF: the command python3 scripts/ci-sarif-guard.py --selftest exits 0 on the graded tree, demonstrating in-tree that an embedded masked workflow (missing security-job permissions plus a truthy continue-on-error upload step) is rejected and a fixed workflow is accepted; AND the command python3 scripts/ci-sarif-guard.py .github/workflows/build.yml exits 0 on the graded tree printing its OK line. FAILIF: the selftest mode is missing or exits nonzero, or the live-file guard run exits nonzero on the graded tree, or the step whose uses is github/codeql-action/upload-sarif carries a continue-on-error key in .github/workflows/build.yml. The Trivy scan-execution step's continue-on-error is out of scope. [band: pass]: python3 scripts/ci-sarif-guard.py --selftest -> exit 0, output 'OK: selftest — masked workflow rejected, continue-on-error-masked workflow rejected, fixed workflow accepted' (proves both red directions and the green direction in-tree). python3 scripts/ci-sarif-guard.py .github/workflows/build.yml -> exit 0, output 'OK: security job permissions grant security-events: write + contents: read; SARIF upload step has no continue-on-error'. build.yml: the 'Upload Trivy scan results to GitHub Security tab' step (uses github/codeql-action/upload-sarif@v3) carries only if: and with: keys, no continue-on-error; the only continue-on-error: true is on the aquasecurity/trivy-action step, which is out of scope.
The SARIF upload guard's selftest and live-file run both exit 0 on the graded tree, and the upload-sarif step carries no continue-on-error key, satisfying the criterion.

Tier 2 (Agentic Evaluator): COMPLETE
  ✓ PROOF: the command python3 scripts/ci-sarif-guard.py --selftest exits 0 on the graded tree, demonstrating in-tree that an embedded masked workflow (missing security-job permissions plus a truthy continue-on-error upload step) is rejected and a fixed workflow is accepted; AND the command python3 scripts/ci-sarif-guard.py .github/workflows/build.yml exits 0 on the graded tree printing its OK line. FAILIF: the selftest mode is missing or exits nonzero, or the live-file guard run exits nonzero on the graded tree, or the step whose uses is github/codeql-action/upload-sarif carries a continue-on-error key in .github/workflows/build.yml. The Trivy scan-execution step's continue-on-error is out of scope.: python3 scripts/ci-sarif-guard.py --selftest -> exit 0, output 'OK: selftest — masked workflow rejected, continue-on-error-masked workflow rejected, fixed workflow accepted' (proves both red directions and the green direction in-tree). python3 scripts/ci-sarif-guard.py .github/workflows/build.yml -> exit 0, output 'OK: security job permissions grant security-events: write + contents: read; SARIF upload step has no continue-on-error'. build.yml: the 'Upload Trivy scan results to GitHub Security tab' step (uses github/codeql-action/upload-sarif@v3) carries only if: and with: keys, no continue-on-error; the only continue-on-error: true is on the aquasecurity/trivy-action step, which is out of scope.

Overall: PASS ✓
