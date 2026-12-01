# Verdict: DOC-27

**Task:** Docs README Go version matches go.mod
**Evaluated:** 2026-12-01T19:47:52.429833
**Result:** ✓ PASS (DEGRADED — skipped checks)

## Criteria

- ✓ **PROOF: at HEAD, docs/README.md says Go 1.26.11 matching the go directive in go.mod, verified by grep. FAILIF: docs still claim a Go version that differs from go.mod.**
  - grep -n -i "go 1\." docs/README.md go.mod at HEAD (4a989ae8) returns exactly: `docs/README.md:54:make build-cli # requires Go 1.26.11+ and a C compiler (CGO)` and `go.mod:3:go 1.26.11` — the README's only version claim (grep -E "1\.2[0-9](\.[0-9]+)?" docs/README.md yields just line 54) matches the go directive. Fix landed in commit c0fd9bd6 "DOC-27: docs/README.md Go version matches go.mod" whose message confirms it changed 1.26.10→1.26.11 on line 54; `git diff HEAD -- docs/README.md` is empty so the working tree equals HEAD. Docs-only change; the repo's guard suite already passed (tier1 tests/lint/secrets exit 0), no test criterion applies.

## Pipeline Stages

- ✓ **tier1**
  -   ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.012s
- ✓ **tier2**
  - COMPLETE
  ✓ PROOF: at HEAD, docs/README.md says Go 1.26.11 matching the go directive in go.mod, verified by grep. FAILIF: docs still claim a Go version that differs from go.mod.: grep -n -i "go 1\." docs/README.md go.mod at HEAD (4a989ae8) returns exactly: `docs/README.md:54:make build-cli # requires Go 1.26.11+ and a C compiler (CGO)` and `go.mod:3:go 1.26.11` — the README's only version claim (grep -E "1\.2[0-9](\.[0-9]+)?" docs/README.md yields just line 54) matches the go directive. Fix landed in commit c0fd9bd6 "DOC-27: docs/README.md Go version matches go.mod" whose message confirms it changed 1.26.10→1.26.11 on line 54; `git diff HEAD -- docs/README.md` is empty so the working tree equals HEAD. Docs-only change; the repo's guard suite already passed (tier1 tests/lint/secrets exit 0), no test criterion applies.
docs/README.md:54 now claims Go 1.26.11+, exactly matching the go 1.26.11 directive at go.mod:3 at HEAD, so the sole DOC-27 criterion passes; only out-of-scope docs (installation/integration guides) still carry older 1.26.10 claims.

## Summary

Stage tier1: PASS
    ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.012s

Stage tier2: PASS
  COMPLETE
  ✓ PROOF: at HEAD, docs/README.md says Go 1.26.11 matching the go directive in go.mod, verified by grep. FAILIF: docs still claim a Go version that differs from go.mod.: grep -n -i "go 1\." docs/README.md go.mod at HEAD (4a989ae8) returns exactly: `docs/README.md:54:make build-cli # requires Go 1.26.11+ and a C compiler (CGO)` and `go.mod:3:go 1.26.11` — the README's only version claim (grep -E "1\.2[0-9](\.[0-9]+)?" docs/README.md yields just line 54) matches the go directive. Fix landed in commit c0fd9bd6 "DOC-27: docs/README.md Go version matches go.mod" whose message confirms it changed 1.26.10→1.26.11 on line 54; `git diff HEAD -- docs/README.md` is empty so the working tree equals HEAD. Docs-only change; the repo's guard suite already passed (tier1 tests/lint/secrets exit 0), no test criterion applies.
docs/README.md:54 now claims Go 1.26.11+, exactly matching the go 1.26.11 directive at go.mod:3 at HEAD, so the sole DOC-27 criterion passes; only out-of-scope docs (installation/integration guides) still carry older 1.26.10 claims.

Overall: PASS ✓
