# Changelog

## [Unreleased]

Census since v0.2.0: 138 non-merge commits (feat=2, fix=16, other=120). Rendered
notes for the next release candidate: `scripts/release-notes.sh v0.2.0..HEAD`
(refreshed at 32f0988f by RELEASE-036).

Note: the two items previously listed in this section (MCP zero-tool surface
refusal, Docker version stamping) landed before the v0.2.0 tag and ship in the
v0.2.0 release.

### Added

- **Auth**: client-credentials OAuth2 grant wired to the CLI execution path
  (a7e480bb); the `request` command transport wraps itself in OAuth2Transport
  and self-heals 401 responses with a refreshed token (dc65c6a2).
- **Release**: deterministic, fail-closed release-notes renderer
  (`scripts/release-notes.sh`) wired into the tag job — GitHub release bodies
  render from the tagged range instead of shipping empty (46986cc1).

### Fixed

- **Board**: `tasks.jsonl` truncated by the fb2d156a harvest restored
  (5e44fdd3).
- **Config**: the config watcher stop wait is bounded so `Stop` cannot
  deadlock (7ae44696); config watcher shutdown is deterministic (7e1e73ed).
- **Generate**: the registered command total is reported in `generate` output
  (2b360b04); the command store is namespaced per profile and reports its real
  location (804a24c4); a mismatch between a spec's declared `servers[]` and
  the fetch origin is disclosed instead of silently proxied (1205f3c0).
- **CLI**: the usage block is silenced on protocol/inventory failures
  (4f951d8a); the shell-completion record is opt-in instead of written on
  every invocation (b0703186).
- **Docker**: `pkg/auth` oauth2 source files re-included — `.dockerignore`'s
  secret patterns stripped them and broke Docker builds (d9192db2).
- **DSL**: the shipped `workflow.star` demo workflow repaired and all demo
  scripts guarded against regression (91c9ce65).
- **Daemon**: the `"@"` unix-socket pseudo-host is never emitted in
  `X-Forwarded-For` (e9d45337).
- **Monitoring**: completion-record textfiles published mode 0644 so
  node_exporter can read them (50025e64).
- **Tests**: wave test additions made Windows-safe (6ec5502c); POSIX-mode
  assertions skipped on Windows and demo-leg failures surfaced in the CI
  summary (39a6c804).
- **Install**: `scripts/install.sh` resolves `VERSION=latest` through the
  GitHub releases API, verifies checksums, strips the archive's top-level
  directory, and installs the real binary names (7179acec).

## [v0.2.0] - 2026-11-30

Census since v0.1.1: 1041 non-merge commits (feat=26, fix=145, docs=92, chore=21, test=18, ci=3, perf=2, style=2, refactor=1, other=731).

- **Consumability**: v0.1.1 published to proxy.golang.org; `go get github.com/wojons/muster@v0.1.1` verified exit 0 on a fresh module.

## [v0.1.1] - 2026-08-31

### Changed
- **Module consumability**: released to the public Go proxy (proxy.golang.org serves v0.1.0 and v0.1.1); `go get github.com/wojons/muster@v0.1.1` resolves anonymously — repo no longer private (GAP-032).
- **Version injection**: shipped binaries report `v0.1.1-<n>-g<sha>` instead of `dev (unknown)` (GAP-007).
- **MCP identity**: `openapi-mcp` initialize handshake returns `serverInfo.name == "openapi-mcp"` (GAP-010).

## [v0.1.0] - 2026-08-07

### Added
- **CLI**: Dynamic command discovery from OpenAPI specs (`discover`, `request`, `generate`)
- **MCP Server**: Full MCP protocol — `tools/list`, `tools/call`, stdio transport
- **Daemon**: Unix socket proxy with lifecycle management
- **WASM plugins**: Sandboxed response transformation via wazero runtime
- **Starlark DSL**: Multi-step API workflows with `http_get/post/put/delete` builtins
- **Go library**: 26 public packages under `pkg/` — importable by other Go programs
- **Demo**: 5 mock services, 10 self-verifying demo scripts, one-command runner
- **Auth**: Bearer tokens, OAuth2, mTLS
- **Caching**: Multi-tier with memory and TTL
- **Rate limiting**: Token bucket with configurable limits
- **Cross-platform**: Linux, macOS, Windows

### Changed
- Forked from anomalyco/muster — renamed module to github.com/wojons/muster
- Switched WASM runtime from wasmtime to wazero (pure Go, no CGO)
- Renamed binaries: muster-cli → openapi-cli, muster-mcp → openapi-mcp, muster-daemon → openapi-daemon

### Removed
- Enterprise SaaS features (multi-tenancy, CRDT, 12-language SDK ecosystem)
- Ralph Wiggum Loop infrastructure
- Axiom pipeline traces
