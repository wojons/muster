# Verdict: RELEASE-040

**Task:** Cross-Platform Linux-SELinux arm fails non-deterministically on ubuntu-latest (apt cannot resolve libseccomp-dev)
**Evaluated:** 2026-12-11T01:14:26.370058
**Result:** ✗ FAIL

## Criteria

- — **PROOF: in .github/workflows/build.yml and .github/workflows/cross-platform.yml, every job whose body provisions libseccomp names a fixed runner image on its runs-on line or carries an explicit package-resolution fallback step, the seven libseccomp provisioning sites remain (grep -c libseccomp prints 4 for build.yml and 3 for cross-platform.yml), both files parse with python3 yaml.safe_load, and go build ./... plus go vet ./... exit 0. FAILIF: any job that provisions libseccomp still has runs-on ubuntu-latest with no fallback, or any of the seven libseccomp provisioning sites was deleted (count below 7 total), or either workflow file fails YAML parse.**
  - grep -c libseccomp prints 4 for build.yml and 3 for cross-platform.yml (7 total, none deleted). All 7 provisioning jobs pin a fixed runner: build.yml test/integration/security/build all runs-on ubuntu-24.04 (lines 12, 45, 74, 124); cross-platform.yml test-matrix matrix os ubuntu-latest→ubuntu-24.04 (line 17), platform-specific-tests Linux-SELinux os→ubuntu-24.04 (line 81), socket-permission-tests runs-on ubuntu-24.04 (line 147). The only remaining ubuntu-latest is the release job (build.yml:164) which does NOT provision libseccomp (its steps are checkout/setup-go/release scripts only), so it is out of FAILIF scope. python3 yaml.safe_load on both files printed 'YAML OK' (exit 0). go build ./... exit 0 (BUILD_EXIT=0); go vet ./... exit 0 (VET_EXIT=0).

## Could NOT verify — needs human review

- **PROOF: in .github/workflows/build.yml and .github/workflows/cross-platform.yml, every job whose body provisions libseccomp names a fixed runner image on its runs-on line or carries an explicit package-resolution fallback step, the seven libseccomp provisioning sites remain (grep -c libseccomp prints 4 for build.yml and 3 for cross-platform.yml), both files parse with python3 yaml.safe_load, and go build ./... plus go vet ./... exit 0. FAILIF: any job that provisions libseccomp still has runs-on ubuntu-latest with no fallback, or any of the seven libseccomp provisioning sites was deleted (count below 7 total), or either workflow file fails YAML parse.** — grep -c libseccomp prints 4 for build.yml and 3 for cross-platform.yml (7 total, none deleted). All 7 provisioning jobs pin a fixed runner: build.yml test/integration/security/build all runs-on ubuntu-24.04 (lines 12, 45, 74, 124); cross-platform.yml test-matrix matrix os ubuntu-latest→ubuntu-24.04 (line 17), platform-specific-tests Linux-SELinux os→ubuntu-24.04 (line 81), socket-permission-tests runs-on ubuntu-24.04 (line 147). The only remaining ubuntu-latest is the release job (build.yml:164) which does NOT provision libseccomp (its steps are checkout/setup-go/release scripts only), so it is out of FAILIF scope. python3 yaml.safe_load on both files printed 'YAML OK' (exit 0). go build ./... exit 0 (BUILD_EXIT=0); go vet ./... exit 0 (VET_EXIT=0).
  - What would settle it: not named

## Pipeline Stages

- ✓ **tier1**
  -   ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.014s
- ✗ **tier2**
  - COMPLETE
  — PROOF: in .github/workflows/build.yml and .github/workflows/cross-platform.yml, every job whose body provisions libseccomp names a fixed runner image on its runs-on line or carries an explicit package-resolution fallback step, the seven libseccomp provisioning sites remain (grep -c libseccomp prints 4 for build.yml and 3 for cross-platform.yml), both files parse with python3 yaml.safe_load, and go build ./... plus go vet ./... exit 0. FAILIF: any job that provisions libseccomp still has runs-on ubuntu-latest with no fallback, or any of the seven libseccomp provisioning sites was deleted (count below 7 total), or either workflow file fails YAML parse. [band: pass]: grep -c libseccomp prints 4 for build.yml and 3 for cross-platform.yml (7 total, none deleted). All 7 provisioning jobs pin a fixed runner: build.yml test/integration/security/build all runs-on ubuntu-24.04 (lines 12, 45, 74, 124); cross-platform.yml test-matrix matrix os ubuntu-latest→ubuntu-24.04 (line 17), platform-specific-tests Linux-SELinux os→ubuntu-24.04 (line 81), socket-permission-tests runs-on ubuntu-24.04 (line 147). The only remaining ubuntu-latest is the release job (build.yml:164) which does NOT provision libseccomp (its steps are checkout/setup-go/release scripts only), so it is out of FAILIF scope. python3 yaml.safe_load on both files printed 'YAML OK' (exit 0). go build ./... exit 0 (BUILD_EXIT=0); go vet ./... exit 0 (VET_EXIT=0).
  ✗ Coverage FAILED — not verifiable — needs human review: PROOF: in .github/workflows/build.yml and .github/workflows/cross-platform.yml, every job whose body provisions libseccomp names a fixed runner image on its runs-on line or carries an explicit package-resolution fallback step, the seven libseccomp provisioning sites remain (grep -c libseccomp prints 4 for build.yml and 3 for cross-platform.yml), both files parse with python3 yaml.safe_load, and go build ./... plus go vet ./... exit 0. FAILIF: any job that provisions libseccomp still has runs-on ubuntu-latest with no fallback, or any of the seven libseccomp provisioning sites was deleted (count below 7 total), or either workflow file fails YAML parse.
The change correctly pins all seven libseccomp-provisioning jobs to the fixed ubuntu-24.04 runner image, preserving all seven provisioning sites, with both workflow files parsing and go build/vet passing.

## Summary

Stage tier1: PASS
    ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.014s

Stage tier2: FAIL
  COMPLETE
  — PROOF: in .github/workflows/build.yml and .github/workflows/cross-platform.yml, every job whose body provisions libseccomp names a fixed runner image on its runs-on line or carries an explicit package-resolution fallback step, the seven libseccomp provisioning sites remain (grep -c libseccomp prints 4 for build.yml and 3 for cross-platform.yml), both files parse with python3 yaml.safe_load, and go build ./... plus go vet ./... exit 0. FAILIF: any job that provisions libseccomp still has runs-on ubuntu-latest with no fallback, or any of the seven libseccomp provisioning sites was deleted (count below 7 total), or either workflow file fails YAML parse. [band: pass]: grep -c libseccomp prints 4 for build.yml and 3 for cross-platform.yml (7 total, none deleted). All 7 provisioning jobs pin a fixed runner: build.yml test/integration/security/build all runs-on ubuntu-24.04 (lines 12, 45, 74, 124); cross-platform.yml test-matrix matrix os ubuntu-latest→ubuntu-24.04 (line 17), platform-specific-tests Linux-SELinux os→ubuntu-24.04 (line 81), socket-permission-tests runs-on ubuntu-24.04 (line 147). The only remaining ubuntu-latest is the release job (build.yml:164) which does NOT provision libseccomp (its steps are checkout/setup-go/release scripts only), so it is out of FAILIF scope. python3 yaml.safe_load on both files printed 'YAML OK' (exit 0). go build ./... exit 0 (BUILD_EXIT=0); go vet ./... exit 0 (VET_EXIT=0).
  ✗ Coverage FAILED — not verifiable — needs human review: PROOF: in .github/workflows/build.yml and .github/workflows/cross-platform.yml, every job whose body provisions libseccomp names a fixed runner image on its runs-on line or carries an explicit package-resolution fallback step, the seven libseccomp provisioning sites remain (grep -c libseccomp prints 4 for build.yml and 3 for cross-platform.yml), both files parse with python3 yaml.safe_load, and go build ./... plus go vet ./... exit 0. FAILIF: any job that provisions libseccomp still has runs-on ubuntu-latest with no fallback, or any of the seven libseccomp provisioning sites was deleted (count below 7 total), or either workflow file fails YAML parse.
The change correctly pins all seven libseccomp-provisioning jobs to the fixed ubuntu-24.04 runner image, preserving all seven provisioning sites, with both workflow files parsing and go build/vet passing.

Review scope: repo-read (whole worktree; criteria source: task)

Overall: FAIL ✗
