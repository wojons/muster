# RELEASE-021 — Backfilled GitHub Releases for v0.1.0 and v0.1.1 (wojons/muster)

Date: 2026-12-01. Branch: wt/RELEASE-021 (base 4e4947e0). This row is external gh api work; the only repo commit is this evidence note.

## Premise drift

The row's premise said the repo had 0 releases; at tick start `gh api repos/wojons/muster/releases --jq 'length'` = **1** (v0.2.0, published by the RELEASE-014 wave on 2026-12-01). The row AC still stands: after backfill the count must be >= 2 for v0.1.0/v0.1.1, which had no release objects. Disclosed here as required. Nothing about v0.2.0 was touched and no tags were created or deleted.

## Tag existence and SHAs (worktree muster-RELEASE-021)

    $ git tag -l 'v0.1*'
    v0.1.0
    v0.1.0-verify
    v0.1.1

(Note: a pre-existing `v0.1.0-verify` tag exists locally/remote from earlier verification work; it was NOT given a release, per row scope.)

    $ git rev-parse v0.1.0^{commit}
    099051c4ca37ef8ba4c5cb5b07f54ca7d65f62a1
    $ git rev-parse v0.1.1^{commit}
    afe5d1281c2026867149ba1730de2d7d708ce6e4

Remote tags confirmed on origin before creation:

    $ git ls-remote origin 'refs/tags/v0.1*'
    9091a849… refs/tags/v0.1.0        → ^{} 099051c4ca37ef8ba4c5cb5b07f54ca7d65f62a1
    fc3b9b8f… refs/tags/v0.1.1        → ^{} afe5d1281c2026867149ba1730de2d7d708ce6e4

## v0.1.0

- Range: full history up to first tag (594 commits; `git log --oneline v0.1.0 | wc -l` = 594), ending at 099051c4.
- Notes source: **CHANGELOG.md @v0.1.0** (2026-08-07) — it has a `## [v0.1.0]` section; used as body basis.
- Create command: `gh release create v0.1.0 --repo wojons/muster --target 099051c4ca37ef8ba4c5cb5b07f54ca7d65f62a1 --title 'v0.1.0' --notes-file /home/kara/.hermes/cache/scratch/rel-v010-notes.md`
- Incident: the first two create attempts (gh release create, then raw `gh api -X POST`) both returned `HTTP 404 ... https://api.github.com/repos/wojons/muster/releases` despite push=true and repo scope — transient (a minute later the identical raw POST returned `HTTP/2.0 201 Created`, release id 465619062, with body `probe` placeholder). The probe body was immediately replaced via `gh release edit v0.1.0 --repo wojons/muster --title 'v0.1.0' --notes-file /home/kara/.hermes/cache/scratch/rel-v010-notes.md` → `https://github.com/wojons/muster/releases/tag/v0.1.0`.
- Published: 2026-12-01T23:51:18Z by totalwindupflightsystems.

## v0.1.1

- Range: `v0.1.0..v0.1.1`, 528 commits (`git log --oneline v0.1.0..v0.1.1 | wc -l`), ending at afe5d128.
- Notes source: **commit log v0.1.0..v0.1.1** — CHANGELOG.md @v0.1.1 has no v0.1.1 section (still "[Unreleased]"); body written from the log summary. Body names both range and source, and names the tag sha.
- Create command: `gh release create v0.1.1 --repo wojons/muster --title 'v0.1.1' --notes-file /home/kara/.hermes/cache/scratch/rel-v011-notes.md` → `https://github.com/wojons/muster/releases/tag/v0.1.1` (tag already existed remote-side, so the release binds to the existing tag commit; no `--target` override needed).
- Published: 2026-12-01T23:52:15Z by totalwindupflightsystems.

## Verification (quoted outputs)

    $ gh api repos/wojons/muster/releases --jq 'length'
    3

    $ gh release view v0.1.1 --repo wojons/muster
    title:  v0.1.1
    tag:    v0.1.1
    published: 2026-12-01T23:52:15Z
    url: https://github.com/wojons/muster/releases/tag/v0.1.1
    -- body -- includes:
      Range: v0.1.0..v0.1.1 (528 commits, ending at afe5d128 / afe5d1281c2026867149ba1730de2d7d708ce6e4).
      Notes source: commit log v0.1.0..v0.1.1 (CHANGELOG.md @v0.1.1 contains no v0.1.1 section ...).
      The v0.1.1 tag (afe5d1281c2026867149ba1730de2d7d708ce6e4) ...

→ succeeds; body names the tag's commit sha afe5d1281c2026867149ba1730de2d7d708ce6e4.

    $ gh release view v0.1.0 --repo wojons/muster | head -25
    title:  v0.1.0
    tag:    v0.1.0
    published: 2026-12-01T23:51:18Z
    url: https://github.com/wojons/muster/releases/tag/v0.1.0
    -- body --
    muster v0.1.0
    Range: full history up to v0.1.0 (first tag — 594 commits, final commit 099051c4ca37ef8ba4c5cb5b07f54ca7d65f62a1).
    Notes source: CHANGELOG.md @v0.1.0 (2026-08-07).
    Added
    - CLI: Dynamic command discovery from OpenAPI specs (discover, request, generate)
    ...

→ succeeds; body non-empty (full CHANGELOG-based section).

Final releases count: **3** (v0.1.0 + v0.1.1 + v0.2.0) — meets the row AC (>= 2 for backfilled versions).

## Constraints honored

- No tags created or deleted; no artifacts uploaded; v0.2.0 untouched; no other repo changes.
- Evidence staged by explicit path only; commit made on wt/RELEASE-021; not pushed.
