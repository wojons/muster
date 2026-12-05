# Verdict: RELEASE-034

**Task:** P2 give the tag release job a deterministic notes source and backfill v0.2.0 notes
**Evaluated:** 2026-12-05T14:53:53.187917
**Result:** ✓ PASS

## Criteria

- ✓ **PROOF: the release job in .github/workflows/build.yml supplies non-empty release notes from a deterministic source (body_path pointing at a rendered notes file or generate_release_notes) and fails closed when the rendered notes are empty or placeholder-only; a renderer script in the repo, when run, produces a categorized notes file covering the feat and fix commits since v0.2.0; CHANGELOG.md Unreleased contains categorized entries or links the notes artifact; gh release view v0.2.0 --json body --jq '.body|length' is greater than 0. FAILIF: a tag would publish an empty body because the release job has no notes source, or the v0.2.0 body remains length 0.**
  - (1) Deterministic source + body_path: .github/workflows/build.yml release job renders notes via `./scripts/release-notes.sh "$RANGE" > dist/release-notes.md` (lines 190-199) and passes `body_path: dist/release-notes.md` to softprops/action-gh-release (line 224). (2) Fail-closed: a guard step (lines 201-213) exits 1 when the file is missing/empty (`[ ! -s "$f" ]`) or placeholder-only (`! grep -qE '^- [0-9a-f]{7,} '`), and the renderer itself exits nonzero (5) with zero stdout when the range is empty or has no feat/fix commits — verified by running `bash scripts/release-notes.sh v0.2.0..v0.2.0` → exit=5, 0 bytes. (3) Renderer produces categorized notes: ran `bash scripts/release-notes.sh v0.2.0..HEAD` → exit=0, 2513 bytes, sections Highlights/Fixes/Breaking/Other/Install/Known issues, feat=2 fix=16; deterministic (two runs byte-identical via cmp). (4) CHANGELOG.md Unreleased has categorized `### Added` and `### Fixed` entries plus a renderer link (`scripts/release-notes.sh v0.2.0..HEAD`). (5) Backfill: `gh release view v0.2.0 --json body --jq '.body|length'` returned 16421 (>0), and the published body matches releng/release-notes-v0.2.0.md (16457 bytes, 26 feat + 151 fix bullets; only a trailing-newline diff).

## Pipeline Stages

- ✓ **tier1**
  -   ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.013s
- ✓ **tier2**
  - COMPLETE
  ✓ PROOF: the release job in .github/workflows/build.yml supplies non-empty release notes from a deterministic source (body_path pointing at a rendered notes file or generate_release_notes) and fails closed when the rendered notes are empty or placeholder-only; a renderer script in the repo, when run, produces a categorized notes file covering the feat and fix commits since v0.2.0; CHANGELOG.md Unreleased contains categorized entries or links the notes artifact; gh release view v0.2.0 --json body --jq '.body|length' is greater than 0. FAILIF: a tag would publish an empty body because the release job has no notes source, or the v0.2.0 body remains length 0.: (1) Deterministic source + body_path: .github/workflows/build.yml release job renders notes via `./scripts/release-notes.sh "$RANGE" > dist/release-notes.md` (lines 190-199) and passes `body_path: dist/release-notes.md` to softprops/action-gh-release (line 224). (2) Fail-closed: a guard step (lines 201-213) exits 1 when the file is missing/empty (`[ ! -s "$f" ]`) or placeholder-only (`! grep -qE '^- [0-9a-f]{7,} '`), and the renderer itself exits nonzero (5) with zero stdout when the range is empty or has no feat/fix commits — verified by running `bash scripts/release-notes.sh v0.2.0..v0.2.0` → exit=5, 0 bytes. (3) Renderer produces categorized notes: ran `bash scripts/release-notes.sh v0.2.0..HEAD` → exit=0, 2513 bytes, sections Highlights/Fixes/Breaking/Other/Install/Known issues, feat=2 fix=16; deterministic (two runs byte-identical via cmp). (4) CHANGELOG.md Unreleased has categorized `### Added` and `### Fixed` entries plus a renderer link (`scripts/release-notes.sh v0.2.0..HEAD`). (5) Backfill: `gh release view v0.2.0 --json body --jq '.body|length'` returned 16421 (>0), and the published body matches releng/release-notes-v0.2.0.md (16457 bytes, 26 feat + 151 fix bullets; only a trailing-newline diff).
The tag release job now sources deterministic, fail-closed release notes via body_path, the renderer produces categorized feat/fix notes since v0.2.0, CHANGELOG Unreleased is categorized, and the v0.2.0 GitHub release body is backfilled to length 16421.

## Summary

Stage tier1: PASS
    ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.013s

Stage tier2: PASS
  COMPLETE
  ✓ PROOF: the release job in .github/workflows/build.yml supplies non-empty release notes from a deterministic source (body_path pointing at a rendered notes file or generate_release_notes) and fails closed when the rendered notes are empty or placeholder-only; a renderer script in the repo, when run, produces a categorized notes file covering the feat and fix commits since v0.2.0; CHANGELOG.md Unreleased contains categorized entries or links the notes artifact; gh release view v0.2.0 --json body --jq '.body|length' is greater than 0. FAILIF: a tag would publish an empty body because the release job has no notes source, or the v0.2.0 body remains length 0.: (1) Deterministic source + body_path: .github/workflows/build.yml release job renders notes via `./scripts/release-notes.sh "$RANGE" > dist/release-notes.md` (lines 190-199) and passes `body_path: dist/release-notes.md` to softprops/action-gh-release (line 224). (2) Fail-closed: a guard step (lines 201-213) exits 1 when the file is missing/empty (`[ ! -s "$f" ]`) or placeholder-only (`! grep -qE '^- [0-9a-f]{7,} '`), and the renderer itself exits nonzero (5) with zero stdout when the range is empty or has no feat/fix commits — verified by running `bash scripts/release-notes.sh v0.2.0..v0.2.0` → exit=5, 0 bytes. (3) Renderer produces categorized notes: ran `bash scripts/release-notes.sh v0.2.0..HEAD` → exit=0, 2513 bytes, sections Highlights/Fixes/Breaking/Other/Install/Known issues, feat=2 fix=16; deterministic (two runs byte-identical via cmp). (4) CHANGELOG.md Unreleased has categorized `### Added` and `### Fixed` entries plus a renderer link (`scripts/release-notes.sh v0.2.0..HEAD`). (5) Backfill: `gh release view v0.2.0 --json body --jq '.body|length'` returned 16421 (>0), and the published body matches releng/release-notes-v0.2.0.md (16457 bytes, 26 feat + 151 fix bullets; only a trailing-newline diff).
The tag release job now sources deterministic, fail-closed release notes via body_path, the renderer produces categorized feat/fix notes since v0.2.0, CHANGELOG Unreleased is categorized, and the v0.2.0 GitHub release body is backfilled to length 16421.

Review scope: repo-read (whole worktree; criteria source: task)

Overall: PASS ✓
