# Verdict: DF-063

**Task:** Document the published prebuilt v0.2.0 install path so a clean host without Go can install Muster
**Evaluated:** 2026-12-02T07:59:40.518757
**Result:** ✓ PASS

## Criteria

- ✓ **PROOF: docs/guides/installation.md documents the v0.2.0 prebuilt archives for Linux, macOS and Windows with checksum verification and a version check, and docs/_build/guides/installation.html carries the same prebuilt path. Downloading muster-v0.2.0-linux-amd64.tar.gz must match its checksums.txt sha256 and the extracted openapi-cli must print v0.2.0. FAILIF: installation.md or its generated page still says no prebuilt release binaries exist, still calls the repository private, or omits checksum and version verification.**
  - docs/guides/installation.md adds 'Install a prebuilt release (recommended)' listing muster-v0.2.0-{linux,darwin}-{amd64,arm64}.tar.gz + muster-v0.2.0-windows-{amd64,arm64}.zip + checksums.txt, with an install snippet using `grep " muster-${VERSION}-${OS}-${ARCH}.tar.gz$" checksums.txt | sha256sum -c -` and `openapi-cli --version` with expected output 'openapi-cli version v0.2.0 (<commit>)'; docs/_build/guides/installation.html renders the identical archive list, bash snippet (sha256sum -c) and expected-version line. LIVE PROOF executed: downloaded https://github.com/wojons/muster/releases/download/v0.2.0/muster-v0.2.0-linux-amd64.tar.gz (22157302 bytes) and checksums.txt (lists exactly those 6 archives); the doc's exact command output 'muster-v0.2.0-linux-amd64.tar.gz: OK' (exit 0); tar extraction yielded openapi-cli, openapi-mcp, openapi-daemon, README.md, LICENSE as documented; './openapi-cli --version' printed 'openapi-cli version v0.2.0 (5109be58)' (exit 0). FAILIF clear: grep for no-prebuilt/published-binaries phrasing and for 'private' returns no match (exit 1) in both files; installation.md now states 'public repository'. Tests: change is docs-only; prior-stage guard ran go test -short -count=1 with exit 0 and all packages ok.

## Pipeline Stages

- ✓ **tier1**
  -   ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.008s
- ✓ **tier2**
  - COMPLETE
  ✓ PROOF: docs/guides/installation.md documents the v0.2.0 prebuilt archives for Linux, macOS and Windows with checksum verification and a version check, and docs/_build/guides/installation.html carries the same prebuilt path. Downloading muster-v0.2.0-linux-amd64.tar.gz must match its checksums.txt sha256 and the extracted openapi-cli must print v0.2.0. FAILIF: installation.md or its generated page still says no prebuilt release binaries exist, still calls the repository private, or omits checksum and version verification.: docs/guides/installation.md adds 'Install a prebuilt release (recommended)' listing muster-v0.2.0-{linux,darwin}-{amd64,arm64}.tar.gz + muster-v0.2.0-windows-{amd64,arm64}.zip + checksums.txt, with an install snippet using `grep " muster-${VERSION}-${OS}-${ARCH}.tar.gz$" checksums.txt | sha256sum -c -` and `openapi-cli --version` with expected output 'openapi-cli version v0.2.0 (<commit>)'; docs/_build/guides/installation.html renders the identical archive list, bash snippet (sha256sum -c) and expected-version line. LIVE PROOF executed: downloaded https://github.com/wojons/muster/releases/download/v0.2.0/muster-v0.2.0-linux-amd64.tar.gz (22157302 bytes) and checksums.txt (lists exactly those 6 archives); the doc's exact command output 'muster-v0.2.0-linux-amd64.tar.gz: OK' (exit 0); tar extraction yielded openapi-cli, openapi-mcp, openapi-daemon, README.md, LICENSE as documented; './openapi-cli --version' printed 'openapi-cli version v0.2.0 (5109be58)' (exit 0). FAILIF clear: grep for no-prebuilt/published-binaries phrasing and for 'private' returns no match (exit 1) in both files; installation.md now states 'public repository'. Tests: change is docs-only; prior-stage guard ran go test -short -count=1 with exit 0 and all packages ok.
Both changed files document the v0.2.0 prebuilt install path with checksum and version verification, and the proof was executed live: the linux-amd64 archive downloaded from the GitHub release verified OK against checksums.txt and its extracted openapi-cli printed 'openapi-cli version v0.2.0 (5109be58)'.

## Summary

Stage tier1: PASS
    ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.008s

Stage tier2: PASS
  COMPLETE
  ✓ PROOF: docs/guides/installation.md documents the v0.2.0 prebuilt archives for Linux, macOS and Windows with checksum verification and a version check, and docs/_build/guides/installation.html carries the same prebuilt path. Downloading muster-v0.2.0-linux-amd64.tar.gz must match its checksums.txt sha256 and the extracted openapi-cli must print v0.2.0. FAILIF: installation.md or its generated page still says no prebuilt release binaries exist, still calls the repository private, or omits checksum and version verification.: docs/guides/installation.md adds 'Install a prebuilt release (recommended)' listing muster-v0.2.0-{linux,darwin}-{amd64,arm64}.tar.gz + muster-v0.2.0-windows-{amd64,arm64}.zip + checksums.txt, with an install snippet using `grep " muster-${VERSION}-${OS}-${ARCH}.tar.gz$" checksums.txt | sha256sum -c -` and `openapi-cli --version` with expected output 'openapi-cli version v0.2.0 (<commit>)'; docs/_build/guides/installation.html renders the identical archive list, bash snippet (sha256sum -c) and expected-version line. LIVE PROOF executed: downloaded https://github.com/wojons/muster/releases/download/v0.2.0/muster-v0.2.0-linux-amd64.tar.gz (22157302 bytes) and checksums.txt (lists exactly those 6 archives); the doc's exact command output 'muster-v0.2.0-linux-amd64.tar.gz: OK' (exit 0); tar extraction yielded openapi-cli, openapi-mcp, openapi-daemon, README.md, LICENSE as documented; './openapi-cli --version' printed 'openapi-cli version v0.2.0 (5109be58)' (exit 0). FAILIF clear: grep for no-prebuilt/published-binaries phrasing and for 'private' returns no match (exit 1) in both files; installation.md now states 'public repository'. Tests: change is docs-only; prior-stage guard ran go test -short -count=1 with exit 0 and all packages ok.
Both changed files document the v0.2.0 prebuilt install path with checksum and version verification, and the proof was executed live: the linux-amd64 archive downloaded from the GitHub release verified OK against checksums.txt and its extracted openapi-cli printed 'openapi-cli version v0.2.0 (5109be58)'.

Review scope: repo-read (whole worktree; criteria source: task)

Overall: PASS ✓
