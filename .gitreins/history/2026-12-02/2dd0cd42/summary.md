# Verdict: README-065

**Task:** README install and release references name the newest published tag (v0.2.0), not v0.1.1
**Evaluated:** 2026-12-02T07:41:27.547416
**Result:** ✓ PASS (DEGRADED — skipped checks)

## Criteria

- ✓ **PROOF: README.md Quick Start and Build-from-source sections instruct go get github.com/wojons/muster@v0.2.0; git ls-remote --tags origin prints refs/tags/v0.2.0; grep finds no v0.1.1 install pin and no claim that v0.2.0 release assets are absent, because gh release view v0.2.0 lists published assets. FAILIF: any README line still tells a consumer to install v0.1.1/v0.1.0 or states that no v0.2.0 release assets exist.**
  - README.md:74 (Quick Start note) and README.md:353 (Build from source note) both pin `go get github.com/wojons/muster@v0.2.0`; README.md:78-79 states 'Latest release: v0.2.0 (2026-12-01), with prebuilt Linux, macOS, and Windows binaries attached to the GitHub release'. `git ls-remote --tags origin` output includes '8784a5d2f52fa783fe6193edfe44c5813dd7df83	refs/tags/v0.2.0' and peeled '5109be587e8887a8a7c22317ce7c868b81d0b81e	refs/tags/v0.2.0^{}'. grep of README.md for v0.1.1|v0.1.0|release assets returns only line 75 ('proxy.golang.org serves v0.1.0, v0.1.1, and v0.2.0') — an informational proxy version list, not an install pin; the 'No v0.2.0 release assets yet — install v0.1.1 via go get...' known-gap line was deleted (visible in `git show HEAD` diff of README.md). `gh release view v0.2.0` exit_code 0: published: 2026-12-01T03:47:20Z, draft: false, prerelease: false, with 7 assets listed (checksums.txt, muster-v0.2.0-darwin-amd64/arm64.tar.gz, muster-v0.2.0-linux-amd64/arm64.tar.gz, muster-v0.2.0-windows-amd64/arm64.zip). FAILIF condition not met. Tier-1 guards (gitleaks, lint, go test ./...) all passed pre-evaluation; docs-only change. [resolution 0.19; README.md]

## Pipeline Stages

- ✓ **tier1**
  -   ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.013s
- ✓ **tier2**
  - COMPLETE
  ✓ PROOF: README.md Quick Start and Build-from-source sections instruct go get github.com/wojons/muster@v0.2.0; git ls-remote --tags origin prints refs/tags/v0.2.0; grep finds no v0.1.1 install pin and no claim that v0.2.0 release assets are absent, because gh release view v0.2.0 lists published assets. FAILIF: any README line still tells a consumer to install v0.1.1/v0.1.0 or states that no v0.2.0 release assets exist.: README.md:74 (Quick Start note) and README.md:353 (Build from source note) both pin `go get github.com/wojons/muster@v0.2.0`; README.md:78-79 states 'Latest release: v0.2.0 (2026-12-01), with prebuilt Linux, macOS, and Windows binaries attached to the GitHub release'. `git ls-remote --tags origin` output includes '8784a5d2f52fa783fe6193edfe44c5813dd7df83	refs/tags/v0.2.0' and peeled '5109be587e8887a8a7c22317ce7c868b81d0b81e	refs/tags/v0.2.0^{}'. grep of README.md for v0.1.1|v0.1.0|release assets returns only line 75 ('proxy.golang.org serves v0.1.0, v0.1.1, and v0.2.0') — an informational proxy version list, not an install pin; the 'No v0.2.0 release assets yet — install v0.1.1 via go get...' known-gap line was deleted (visible in `git show HEAD` diff of README.md). `gh release view v0.2.0` exit_code 0: published: 2026-12-01T03:47:20Z, draft: false, prerelease: false, with 7 assets listed (checksums.txt, muster-v0.2.0-darwin-amd64/arm64.tar.gz, muster-v0.2.0-linux-amd64/arm64.tar.gz, muster-v0.2.0-windows-amd64/arm64.zip). FAILIF condition not met. Tier-1 guards (gitleaks, lint, go test ./...) all passed pre-evaluation; docs-only change. [resolution 0.19; README.md]
README Quick Start and Build-from-source both pin @v0.2.0, origin's newest tag v0.2.0 exists, no v0.1.1 install pin or missing-assets claim remains, and gh release view v0.2.0 confirms published non-draft release with 7 prebuilt assets — criterion fully satisfied. [uncovered failure paths: failure mode 0 (Version pins in README drift stale again on the next release (v0.2.1+) — this is a hand-maintained string with no CI check binding it to the newest published tag, which is exactly how the v0.1.1 staleness this task fixed arose): detected_by is empty — uncovered failure path]

## Summary

Stage tier1: PASS
    ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.013s

Stage tier2: PASS
  COMPLETE
  ✓ PROOF: README.md Quick Start and Build-from-source sections instruct go get github.com/wojons/muster@v0.2.0; git ls-remote --tags origin prints refs/tags/v0.2.0; grep finds no v0.1.1 install pin and no claim that v0.2.0 release assets are absent, because gh release view v0.2.0 lists published assets. FAILIF: any README line still tells a consumer to install v0.1.1/v0.1.0 or states that no v0.2.0 release assets exist.: README.md:74 (Quick Start note) and README.md:353 (Build from source note) both pin `go get github.com/wojons/muster@v0.2.0`; README.md:78-79 states 'Latest release: v0.2.0 (2026-12-01), with prebuilt Linux, macOS, and Windows binaries attached to the GitHub release'. `git ls-remote --tags origin` output includes '8784a5d2f52fa783fe6193edfe44c5813dd7df83	refs/tags/v0.2.0' and peeled '5109be587e8887a8a7c22317ce7c868b81d0b81e	refs/tags/v0.2.0^{}'. grep of README.md for v0.1.1|v0.1.0|release assets returns only line 75 ('proxy.golang.org serves v0.1.0, v0.1.1, and v0.2.0') — an informational proxy version list, not an install pin; the 'No v0.2.0 release assets yet — install v0.1.1 via go get...' known-gap line was deleted (visible in `git show HEAD` diff of README.md). `gh release view v0.2.0` exit_code 0: published: 2026-12-01T03:47:20Z, draft: false, prerelease: false, with 7 assets listed (checksums.txt, muster-v0.2.0-darwin-amd64/arm64.tar.gz, muster-v0.2.0-linux-amd64/arm64.tar.gz, muster-v0.2.0-windows-amd64/arm64.zip). FAILIF condition not met. Tier-1 guards (gitleaks, lint, go test ./...) all passed pre-evaluation; docs-only change. [resolution 0.19; README.md]
README Quick Start and Build-from-source both pin @v0.2.0, origin's newest tag v0.2.0 exists, no v0.1.1 install pin or missing-assets claim remains, and gh release view v0.2.0 confirms published non-draft release with 7 prebuilt assets — criterion fully satisfied. [uncovered failure paths: failure mode 0 (Version pins in README drift stale again on the next release (v0.2.1+) — this is a hand-maintained string with no CI check binding it to the newest published tag, which is exactly how the v0.1.1 staleness this task fixed arose): detected_by is empty — uncovered failure path]

Review scope: repo-read (whole worktree; criteria source: task)

Overall: PASS ✓
