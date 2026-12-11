# Verdict: RELEASE-040

**Task:** Cross-Platform Linux-SELinux arm fails non-deterministically on ubuntu-latest (apt cannot resolve libseccomp-dev)
**Evaluated:** 2026-12-11T01:13:05.242259
**Result:** ✗ FAIL

## Criteria

- — **PROOF: in .github/workflows/build.yml and .github/workflows/cross-platform.yml, every job whose body provisions libseccomp names a fixed runner image on its runs-on line or carries an explicit package-resolution fallback step, the seven libseccomp provisioning sites remain (grep -c libseccomp prints 4 for build.yml and 3 for cross-platform.yml), both files parse with python3 yaml.safe_load, and go build ./... plus go vet ./... exit 0. FAILIF: any job that provisions libseccomp still has runs-on ubuntu-latest with no fallback, or any of the seven libseccomp provisioning sites was deleted (count below 7 total), or either workflow file fails YAML parse.**
  - grep -c libseccomp = 4 (build.yml) and 3 (cross-platform.yml), total 7 sites preserved. All 7 libseccomp-provisioning jobs now pin ubuntu-24.04: build.yml test/integration/security/build (runs-on: ubuntu-24.04 at lines 12, 45, 74, 124); cross-platform.yml test-matrix (matrix.os ubuntu-24.04 at line 17), platform-specific-tests Linux-SELinux (matrix.platform.os ubuntu-24.04 at line 80), socket-permission-tests (runs-on: ubuntu-24.04 at line 147). Only remaining ubuntu-latest is build.yml:164 (release job), which does NOT provision libseccomp (verified: no libseccomp/apt-get in its body). python3 yaml.safe_load prints 'YAML OK' for both files. go build ./... exit 0, go vet ./... exit 0.

## Could NOT verify — needs human review

- **PROOF: in .github/workflows/build.yml and .github/workflows/cross-platform.yml, every job whose body provisions libseccomp names a fixed runner image on its runs-on line or carries an explicit package-resolution fallback step, the seven libseccomp provisioning sites remain (grep -c libseccomp prints 4 for build.yml and 3 for cross-platform.yml), both files parse with python3 yaml.safe_load, and go build ./... plus go vet ./... exit 0. FAILIF: any job that provisions libseccomp still has runs-on ubuntu-latest with no fallback, or any of the seven libseccomp provisioning sites was deleted (count below 7 total), or either workflow file fails YAML parse.** — grep -c libseccomp = 4 (build.yml) and 3 (cross-platform.yml), total 7 sites preserved. All 7 libseccomp-provisioning jobs now pin ubuntu-24.04: build.yml test/integration/security/build (runs-on: ubuntu-24.04 at lines 12, 45, 74, 124); cross-platform.yml test-matrix (matrix.os ubuntu-24.04 at line 17), platform-specific-tests Linux-SELinux (matrix.platform.os ubuntu-24.04 at line 80), socket-permission-tests (runs-on: ubuntu-24.04 at line 147). Only remaining ubuntu-latest is build.yml:164 (release job), which does NOT provision libseccomp (verified: no libseccomp/apt-get in its body). python3 yaml.safe_load prints 'YAML OK' for both files. go build ./... exit 0, go vet ./... exit 0.
  - What would settle it: not named

## Pipeline Stages

- ✗ **tier1**
  -   ✓ secrets: ○
  ✓ lint: ok (no output)
  ✗ tests: ok  	github.com/wojons/muster/alertmanager	0.013s
- ✗ **tier2**
  - COMPLETE
  — PROOF: in .github/workflows/build.yml and .github/workflows/cross-platform.yml, every job whose body provisions libseccomp names a fixed runner image on its runs-on line or carries an explicit package-resolution fallback step, the seven libseccomp provisioning sites remain (grep -c libseccomp prints 4 for build.yml and 3 for cross-platform.yml), both files parse with python3 yaml.safe_load, and go build ./... plus go vet ./... exit 0. FAILIF: any job that provisions libseccomp still has runs-on ubuntu-latest with no fallback, or any of the seven libseccomp provisioning sites was deleted (count below 7 total), or either workflow file fails YAML parse. [band: pass]: grep -c libseccomp = 4 (build.yml) and 3 (cross-platform.yml), total 7 sites preserved. All 7 libseccomp-provisioning jobs now pin ubuntu-24.04: build.yml test/integration/security/build (runs-on: ubuntu-24.04 at lines 12, 45, 74, 124); cross-platform.yml test-matrix (matrix.os ubuntu-24.04 at line 17), platform-specific-tests Linux-SELinux (matrix.platform.os ubuntu-24.04 at line 80), socket-permission-tests (runs-on: ubuntu-24.04 at line 147). Only remaining ubuntu-latest is build.yml:164 (release job), which does NOT provision libseccomp (verified: no libseccomp/apt-get in its body). python3 yaml.safe_load prints 'YAML OK' for both files. go build ./... exit 0, go vet ./... exit 0.
  ✗ Coverage FAILED — not verifiable — needs human review: PROOF: in .github/workflows/build.yml and .github/workflows/cross-platform.yml, every job whose body provisions libseccomp names a fixed runner image on its runs-on line or carries an explicit package-resolution fallback step, the seven libseccomp provisioning sites remain (grep -c libseccomp prints 4 for build.yml and 3 for cross-platform.yml), both files parse with python3 yaml.safe_load, and go build ./... plus go vet ./... exit 0. FAILIF: any job that provisions libseccomp still has runs-on ubuntu-latest with no fallback, or any of the seven libseccomp provisioning sites was deleted (count below 7 total), or either workflow file fails YAML parse.
The change correctly pins all seven libseccomp-provisioning jobs to the fixed ubuntu-24.04 runner image, preserving all provisioning sites and leaving only the non-seccomp release job on ubuntu-latest.

## Summary

Stage tier1: FAIL
    ✓ secrets: ○
  ✓ lint: ok (no output)
  ✗ tests: ok  	github.com/wojons/muster/alertmanager	0.013s

Stage tier2: FAIL
  COMPLETE
  — PROOF: in .github/workflows/build.yml and .github/workflows/cross-platform.yml, every job whose body provisions libseccomp names a fixed runner image on its runs-on line or carries an explicit package-resolution fallback step, the seven libseccomp provisioning sites remain (grep -c libseccomp prints 4 for build.yml and 3 for cross-platform.yml), both files parse with python3 yaml.safe_load, and go build ./... plus go vet ./... exit 0. FAILIF: any job that provisions libseccomp still has runs-on ubuntu-latest with no fallback, or any of the seven libseccomp provisioning sites was deleted (count below 7 total), or either workflow file fails YAML parse. [band: pass]: grep -c libseccomp = 4 (build.yml) and 3 (cross-platform.yml), total 7 sites preserved. All 7 libseccomp-provisioning jobs now pin ubuntu-24.04: build.yml test/integration/security/build (runs-on: ubuntu-24.04 at lines 12, 45, 74, 124); cross-platform.yml test-matrix (matrix.os ubuntu-24.04 at line 17), platform-specific-tests Linux-SELinux (matrix.platform.os ubuntu-24.04 at line 80), socket-permission-tests (runs-on: ubuntu-24.04 at line 147). Only remaining ubuntu-latest is build.yml:164 (release job), which does NOT provision libseccomp (verified: no libseccomp/apt-get in its body). python3 yaml.safe_load prints 'YAML OK' for both files. go build ./... exit 0, go vet ./... exit 0.
  ✗ Coverage FAILED — not verifiable — needs human review: PROOF: in .github/workflows/build.yml and .github/workflows/cross-platform.yml, every job whose body provisions libseccomp names a fixed runner image on its runs-on line or carries an explicit package-resolution fallback step, the seven libseccomp provisioning sites remain (grep -c libseccomp prints 4 for build.yml and 3 for cross-platform.yml), both files parse with python3 yaml.safe_load, and go build ./... plus go vet ./... exit 0. FAILIF: any job that provisions libseccomp still has runs-on ubuntu-latest with no fallback, or any of the seven libseccomp provisioning sites was deleted (count below 7 total), or either workflow file fails YAML parse.
The change correctly pins all seven libseccomp-provisioning jobs to the fixed ubuntu-24.04 runner image, preserving all provisioning sites and leaving only the non-seccomp release job on ubuntu-latest.

Review scope: repo-read (whole worktree; criteria source: task)

Overall: FAIL ✗
