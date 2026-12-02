# Verdict: README-065

**Task:** README install and release references name the newest published tag (v0.2.0), not v0.1.1
**Evaluated:** 2026-12-02T07:35:07.254077
**Result:** ✓ PASS

## Criteria

- ✓ **PROOF: README.md Quick Start and Build-from-source sections instruct go get github.com/wojons/muster@v0.2.0; git ls-remote --tags origin prints refs/tags/v0.2.0; grep finds no v0.1.1 install pin and no claim that v0.2.0 release assets are absent, because gh release view v0.2.0 lists published assets. FAILIF: any README line still tells a consumer to install v0.1.1/v0.1.0 or states that no v0.2.0 release assets exist.**
  - README.md:74 (Quick Start) and README.md:353 (Build from source) both instruct `go get github.com/wojons/muster@v0.2.0`; git show 99fded5 confirms the edit replaced the v0.1.1 pin and deleted the 'No v0.2.0 release assets yet — install v0.1.1' known-gap line. `git ls-remote --tags origin` (exit 0) printed `8784a5d2f52fa783fe6193edfe44c5813dd7df83	refs/tags/v0.2.0`. `gh release view v0.2.0` (exit 0) lists draft:false, published 2026-12-01T03:47:20Z, and assets checksums.txt + muster-v0.2.0-{darwin,linux,windows}-{amd64,arm64} archives, matching README.md:78-79. Grep for `@v0.1.[01]`/`go get.*v0.1.[01]` exit 1 (no install pins); grep for negative-asset claims (no prebuilt|assets absent|not published|unreleased|coming soon) exit 1 (no matches). Remaining old-version mentions (README.md:75 proxy list, README.md:370 version-stamp example) are factual, not install instructions — FAILIF not triggered. [resolution 0.21; README.md]
- ✓ **The pinned install instruction names a version that actually resolves on the public Go module proxy (the pin is not aspirational)**
  - `go list -m -versions github.com/wojons/muster` (exit 0) output: `github.com/wojons/muster v0.1.0 v0.1.1 v0.2.0` — v0.2.0 resolves through the public proxy, matching README.md:75's claim and making the README.md:74/353 install pins live rather than speculative.

## Pipeline Stages

- ✓ **tier1**
  -   ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.022s
- ✓ **tier2**
  - COMPLETE
  ✓ PROOF: README.md Quick Start and Build-from-source sections instruct go get github.com/wojons/muster@v0.2.0; git ls-remote --tags origin prints refs/tags/v0.2.0; grep finds no v0.1.1 install pin and no claim that v0.2.0 release assets are absent, because gh release view v0.2.0 lists published assets. FAILIF: any README line still tells a consumer to install v0.1.1/v0.1.0 or states that no v0.2.0 release assets exist.: README.md:74 (Quick Start) and README.md:353 (Build from source) both instruct `go get github.com/wojons/muster@v0.2.0`; git show 99fded5 confirms the edit replaced the v0.1.1 pin and deleted the 'No v0.2.0 release assets yet — install v0.1.1' known-gap line. `git ls-remote --tags origin` (exit 0) printed `8784a5d2f52fa783fe6193edfe44c5813dd7df83	refs/tags/v0.2.0`. `gh release view v0.2.0` (exit 0) lists draft:false, published 2026-12-01T03:47:20Z, and assets checksums.txt + muster-v0.2.0-{darwin,linux,windows}-{amd64,arm64} archives, matching README.md:78-79. Grep for `@v0.1.[01]`/`go get.*v0.1.[01]` exit 1 (no install pins); grep for negative-asset claims (no prebuilt|assets absent|not published|unreleased|coming soon) exit 1 (no matches). Remaining old-version mentions (README.md:75 proxy list, README.md:370 version-stamp example) are factual, not install instructions — FAILIF not triggered. [resolution 0.21; README.md]
  ✓ The pinned install instruction names a version that actually resolves on the public Go module proxy (the pin is not aspirational): `go list -m -versions github.com/wojons/muster` (exit 0) output: `github.com/wojons/muster v0.1.0 v0.1.1 v0.2.0` — v0.2.0 resolves through the public proxy, matching README.md:75's claim and making the README.md:74/353 install pins live rather than speculative.
README Quick Start and Build-from-source both pin go get @v0.2.0, origin carries refs/tags/v0.2.0, gh release view v0.2.0 lists published binary assets, no v0.1.x install pin or absent-assets claim remains, and v0.2.0 verifiably resolves on proxy.golang.org.

## Summary

Stage tier1: PASS
    ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.022s

Stage tier2: PASS
  COMPLETE
  ✓ PROOF: README.md Quick Start and Build-from-source sections instruct go get github.com/wojons/muster@v0.2.0; git ls-remote --tags origin prints refs/tags/v0.2.0; grep finds no v0.1.1 install pin and no claim that v0.2.0 release assets are absent, because gh release view v0.2.0 lists published assets. FAILIF: any README line still tells a consumer to install v0.1.1/v0.1.0 or states that no v0.2.0 release assets exist.: README.md:74 (Quick Start) and README.md:353 (Build from source) both instruct `go get github.com/wojons/muster@v0.2.0`; git show 99fded5 confirms the edit replaced the v0.1.1 pin and deleted the 'No v0.2.0 release assets yet — install v0.1.1' known-gap line. `git ls-remote --tags origin` (exit 0) printed `8784a5d2f52fa783fe6193edfe44c5813dd7df83	refs/tags/v0.2.0`. `gh release view v0.2.0` (exit 0) lists draft:false, published 2026-12-01T03:47:20Z, and assets checksums.txt + muster-v0.2.0-{darwin,linux,windows}-{amd64,arm64} archives, matching README.md:78-79. Grep for `@v0.1.[01]`/`go get.*v0.1.[01]` exit 1 (no install pins); grep for negative-asset claims (no prebuilt|assets absent|not published|unreleased|coming soon) exit 1 (no matches). Remaining old-version mentions (README.md:75 proxy list, README.md:370 version-stamp example) are factual, not install instructions — FAILIF not triggered. [resolution 0.21; README.md]
  ✓ The pinned install instruction names a version that actually resolves on the public Go module proxy (the pin is not aspirational): `go list -m -versions github.com/wojons/muster` (exit 0) output: `github.com/wojons/muster v0.1.0 v0.1.1 v0.2.0` — v0.2.0 resolves through the public proxy, matching README.md:75's claim and making the README.md:74/353 install pins live rather than speculative.
README Quick Start and Build-from-source both pin go get @v0.2.0, origin carries refs/tags/v0.2.0, gh release view v0.2.0 lists published binary assets, no v0.1.x install pin or absent-assets claim remains, and v0.2.0 verifiably resolves on proxy.golang.org.

Review scope: repo-read (whole worktree; criteria source: task+derived)

Overall: PASS ✓
