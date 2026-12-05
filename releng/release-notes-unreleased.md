# Release notes — v0.2.0..HEAD

Census: 117 non-merge commits (feat=1, fix=15, other=101).

## Highlights

- a7e480bb feat(auth): wire client-credentials OAuth2 grant to the CLI execution path

## Fixes

- 5e44fdd3 fix(board): restore tasks.jsonl truncated by the fb2d156a harvest
- 7ae44696 fix(config): bound the watcher stop wait so Stop cannot deadlock
- 7e1e73ed Fix config watcher shutdown determinism
- 2b360b04 fix(generate): report the registered command total in generate output
- 6ec5502c fix(tests): make wave test additions Windows-safe
- 804a24c4 fix(generate): namespace the command store per profile and report its real location (DF-060)
- 4f951d8a fix(cli): silence usage block on protocol/inventory failures (REVIEW-MUSTER-25)
- d9192db2 fix(docker): re-include oauth2 source files stripped by .dockerignore secret patterns (INT-CI-16)
- 1205f3c0 fix(generate): disclose spec server vs fetch origin mismatch (REVIEW-MUSTER-15)
- 91c9ce65 fix(dsl): repair shipped workflow.star and guard all demo scripts (QA-MUSTER-042)
- e9d45337 fix(daemon): never emit the "@" unix pseudo-host in X-Forwarded-For
- b0703186 fix(openapi-cli): make the CLI completion record opt-in (DF-066)
- 39a6c804 fix(tests): skip POSIX-mode assertions on Windows; surface demo-leg failures in CI summary
- dc65c6a2 fix(auth): wrap the request command transport in OAuth2Transport for 401 self-heal
- 50025e64 fix(monitoring): publish textfile records 0644 so node_exporter can read them

## Breaking changes

None found in this range.

## Other changes

101 other non-merge commits (chore, docs, test, ci, board, qa, ops, evidence, demo and ticket-tagged subjects). Full list: `git log --oneline v0.2.0..HEAD`.

## Install

- Scripted: `scripts/install.sh` from this repository downloads the
  release archive for the detected platform from the GitHub release
  (set `VERSION=6d865d6d` to pin; default `latest`).
- Direct, version-pinned:
  `https://github.com/wojons/muster/releases/download/6d865d6d/muster-6d865d6d-<os>-<arch>.tar.gz`
  (`.zip` on Windows) plus `checksums.txt`; verify with
  `sha256sum -c checksums.txt`.
- Build from source per README.md (Go 1.26.11+, `make build`).

## Known issues

None known at publication time.
