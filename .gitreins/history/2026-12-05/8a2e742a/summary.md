# Verdict: RELEASE-033

**Task:** P1 fix the release latest/install surface: install.sh owner/asset/extract/binary and troubleshooting bare-asset docs
**Evaluated:** 2026-12-05T14:52:09.489271
**Result:** ✓ PASS

## Criteria

- ✓ **PROOF: bash -n scripts/install.sh passes at HEAD; scripts/install.sh uses owner wojons/muster and downloads an asset name that exists for the requested version (muster-v<VERSION>-<os>-<arch>.tar.gz plus checksums.txt), extracts handling the archive top-level directory, and installs openapi-cli; a smoke log at releng/install-smoke-RELEASE-033.log shows VERSION=v0.2.0 download plus checksum verification plus the extracted openapi-cli --version printing v0.2.0; docs/guides/troubleshooting.md and docs/_build/guides/troubleshooting.html contain no bare releases/latest/download asset URL; gh api repos/wojons/muster/releases/latest --jq .tag_name returns v0.2.0 or newer. FAILIF: grep anomalyco scripts/install.sh finds a match, grep 'releases/latest/download/openapi-cli-linux' docs/guides/troubleshooting.md finds a match, or the latest release still has zero assets.**
  - bash -n scripts/install.sh exit=0 (SYNTAX_OK). scripts/install.sh:20 sets REPO="wojons/muster"; line 151 builds ASSET="muster-${VERSION}-${PLATFORM}.tar.gz" and line 152 downloads checksums.txt; line 166 uses tar --strip-components=1 to strip the top-level dir (verified archive contains muster-v0.2.0-linux-amd64/openapi-cli); COMPONENTS defaults to openapi-cli (line 23). Smoke log releng/install-smoke-RELEASE-033.log (committed at HEAD 7179acec) shows VERSION=v0.2.0 download, 'Checksum verified: muster-v0.2.0-linux-amd64.tar.gz matches 4b7d56519dc2c41af0f4c1c238671ebe43b1c4a89088990a4fced4ac1da652d3' (matches the live published checksums.txt value I fetched), and 'openapi-cli version v0.2.0 (5109be58)'. grep 'releases/latest/download' on both docs files returns exit=1 (no bare asset URL). gh api repos/wojons/muster/releases/latest --jq .tag_name returns v0.2.0. FAILIF all clear: grep anomalyco scripts/install.sh exit=1; grep 'releases/latest/download/openapi-cli-linux' docs/guides/troubleshooting.md exit=1; latest release has 7 assets (checksums.txt + 6 tarballs/zips), not zero.

## Pipeline Stages

- ✓ **tier1**
  -   ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.009s
- ✓ **tier2**
  - COMPLETE
  ✓ PROOF: bash -n scripts/install.sh passes at HEAD; scripts/install.sh uses owner wojons/muster and downloads an asset name that exists for the requested version (muster-v<VERSION>-<os>-<arch>.tar.gz plus checksums.txt), extracts handling the archive top-level directory, and installs openapi-cli; a smoke log at releng/install-smoke-RELEASE-033.log shows VERSION=v0.2.0 download plus checksum verification plus the extracted openapi-cli --version printing v0.2.0; docs/guides/troubleshooting.md and docs/_build/guides/troubleshooting.html contain no bare releases/latest/download asset URL; gh api repos/wojons/muster/releases/latest --jq .tag_name returns v0.2.0 or newer. FAILIF: grep anomalyco scripts/install.sh finds a match, grep 'releases/latest/download/openapi-cli-linux' docs/guides/troubleshooting.md finds a match, or the latest release still has zero assets.: bash -n scripts/install.sh exit=0 (SYNTAX_OK). scripts/install.sh:20 sets REPO="wojons/muster"; line 151 builds ASSET="muster-${VERSION}-${PLATFORM}.tar.gz" and line 152 downloads checksums.txt; line 166 uses tar --strip-components=1 to strip the top-level dir (verified archive contains muster-v0.2.0-linux-amd64/openapi-cli); COMPONENTS defaults to openapi-cli (line 23). Smoke log releng/install-smoke-RELEASE-033.log (committed at HEAD 7179acec) shows VERSION=v0.2.0 download, 'Checksum verified: muster-v0.2.0-linux-amd64.tar.gz matches 4b7d56519dc2c41af0f4c1c238671ebe43b1c4a89088990a4fced4ac1da652d3' (matches the live published checksums.txt value I fetched), and 'openapi-cli version v0.2.0 (5109be58)'. grep 'releases/latest/download' on both docs files returns exit=1 (no bare asset URL). gh api repos/wojons/muster/releases/latest --jq .tag_name returns v0.2.0. FAILIF all clear: grep anomalyco scripts/install.sh exit=1; grep 'releases/latest/download/openapi-cli-linux' docs/guides/troubleshooting.md exit=1; latest release has 7 assets (checksums.txt + 6 tarballs/zips), not zero.
The install.sh owner/asset/extract/binary surface and troubleshooting bare-asset docs are correctly repaired: syntax passes, owner is wojons/muster, asset naming matches the published v0.2.0 release, extraction strips the top-level dir, openapi-cli installs and reports v0.2.0, docs contain no bare asset URLs, and the latest release ships 7 assets.

## Summary

Stage tier1: PASS
    ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.009s

Stage tier2: PASS
  COMPLETE
  ✓ PROOF: bash -n scripts/install.sh passes at HEAD; scripts/install.sh uses owner wojons/muster and downloads an asset name that exists for the requested version (muster-v<VERSION>-<os>-<arch>.tar.gz plus checksums.txt), extracts handling the archive top-level directory, and installs openapi-cli; a smoke log at releng/install-smoke-RELEASE-033.log shows VERSION=v0.2.0 download plus checksum verification plus the extracted openapi-cli --version printing v0.2.0; docs/guides/troubleshooting.md and docs/_build/guides/troubleshooting.html contain no bare releases/latest/download asset URL; gh api repos/wojons/muster/releases/latest --jq .tag_name returns v0.2.0 or newer. FAILIF: grep anomalyco scripts/install.sh finds a match, grep 'releases/latest/download/openapi-cli-linux' docs/guides/troubleshooting.md finds a match, or the latest release still has zero assets.: bash -n scripts/install.sh exit=0 (SYNTAX_OK). scripts/install.sh:20 sets REPO="wojons/muster"; line 151 builds ASSET="muster-${VERSION}-${PLATFORM}.tar.gz" and line 152 downloads checksums.txt; line 166 uses tar --strip-components=1 to strip the top-level dir (verified archive contains muster-v0.2.0-linux-amd64/openapi-cli); COMPONENTS defaults to openapi-cli (line 23). Smoke log releng/install-smoke-RELEASE-033.log (committed at HEAD 7179acec) shows VERSION=v0.2.0 download, 'Checksum verified: muster-v0.2.0-linux-amd64.tar.gz matches 4b7d56519dc2c41af0f4c1c238671ebe43b1c4a89088990a4fced4ac1da652d3' (matches the live published checksums.txt value I fetched), and 'openapi-cli version v0.2.0 (5109be58)'. grep 'releases/latest/download' on both docs files returns exit=1 (no bare asset URL). gh api repos/wojons/muster/releases/latest --jq .tag_name returns v0.2.0. FAILIF all clear: grep anomalyco scripts/install.sh exit=1; grep 'releases/latest/download/openapi-cli-linux' docs/guides/troubleshooting.md exit=1; latest release has 7 assets (checksums.txt + 6 tarballs/zips), not zero.
The install.sh owner/asset/extract/binary surface and troubleshooting bare-asset docs are correctly repaired: syntax passes, owner is wojons/muster, asset naming matches the published v0.2.0 release, extraction strips the top-level dir, openapi-cli installs and reports v0.2.0, docs contain no bare asset URLs, and the latest release ships 7 assets.

Review scope: repo-read (whole worktree; criteria source: task)

Overall: PASS ✓
