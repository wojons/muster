
## Dogfood Findings (2026-09-26) — live peer-API integration: muster → consensus (CONSENSUS-INT-001 angle, run 11)

Verdict: PROMISING-BUT-ROUGH (the CLI data plane is genuinely strong against a foreign live API — full chain proven in minutes; but two of the three non-CLI surfaces cannot reach an authenticated API at all)
Promise: "Point muster at any OpenAPI-described service and use it as CLI, MCP server, and Starlark DSL — no codegen." Reality: CLI leg fully holds against a live harness (consensus, 60-path bearer-auth API): discover (served /openapi.json AND bundled.yaml) → generate (70 commands, zero collisions) → `auth add` bearer → real 201 create / 200 message / 200 list / clean 404 + 401 error paths. MCP leg: initialize + tools/list (70 tools) work, then EVERY authed tools/call 401s — the MCP server has no auth surface at all. DSL leg: HTTP builtins carry no headers, so the authed 3-step workflow is impossible.
Note: dogfood lane does not modify code — DF-036..040 filed to the board for the foreman.

- [P1] DF-036 — openapi-mcp has zero auth mechanism (no flag, no env, no keychain path; pkg/mcp/openapi_integration.go sets Content-Type only; MUSTER_AUTH_TOKEN used by the CLI loader is NOT consulted here). Proven: tools/call createSession/listSessions vs live consensus → upstream "HTTP 401 UNAUTHENTICATED missing API key" every time, while the identical call works from the CLI via `--auth`. Any agent wiring muster's MCP to an authed API is dead at the first authed tool call. Fix + acceptance in board row.
- [P2] DF-037 — Starlark http_get/post/put/delete builtins accept no headers (internal/builtin/dsl.go:98-110); http_post against consensus /api/v1/sessions returns 401 as body text. The workflow shape musterflow needs (create → message → poll) cannot run against a bearer-auth API. Acceptance: optional headers-dict parameter on the builtins + documented authed example.
- [P2] DF-038 — MCP tools/call renders upstream failures as flat isError text ("Error: HTTP 401: {json}") with no distinction between client-side wiring errors (missing credential) and genuine upstream errors; success responses are also dumped as one text blob. The agent-consumer gets no hint that muster dropped the credential. Acceptance: typed/structured error content naming the remedy.
- [P3] DF-039 — `create-session` table output prints the returned session-scoped API key (cs_sk_*) in cleartext; `auth add` masks secrets but the request path does not. Acceptance: mask credential-shaped values in table rendering unless --raw.
- [P2] DF-040 — nothing in docs/ records the "bring your own live API" recipe that CONSENSUS-INT-001 demands: discover URL-or-file → generate --base-url → auth add → per-command --auth/--base-url (or MUSTER_BASE_URL + MUSTER_AUTH_TOKEN). Proven end-to-end in <2 min from a clean HOME; discover handles both the served /openapi.json and the repo's bundled.yaml (85 ops listed). Ship docs/integration-guide.md with the recipe + current MCP/DSL auth caveats.

Install leg: SKIPPED-install-bunker — las-03 (the designated host) tailnet offline 7h (ssh connect timeout to its IP ×1, ssh/tailscale status: "offline, last seen 7h ago"); las-01/04 offline 10h/15h; las-02 reachable but `systemctl is-active bunkerd` = "activating" (crash-loop recovery in progress, matches prior runs) and bunker CLI's registry port 10001 refused. Install surface DID drift since the last proven leg (d9d38a9b bumped kin-openapi 0.148→0.149, sqlite3, seccomp in go.mod/go.sum), so installability at current HEAD is UNPROVEN — next dogfood must re-run the leg when a bunker is healthy.

Measured (perf Step 2b): `hyperfine --warmup 3 --runs 20 'openapi-cli discover <60-path spec>'` → 26.1 ms ± 2.1 ms warm; cold `generate` 27 ms; full authed `list-sessions` round-trip vs live server 106 ms. Nothing a user would notice — no PERF rows filed (5th consecutive run).

## Dogfood Findings (2026-09-25) — MCP server vs the OFFICIAL MCP client + fresh-install leg (run 4)

Verdict: PROMISING-BUT-ROUGH (the MCP data path genuinely works end-to-end through a real client; the client-contract layer — wire conformance, advertised capabilities, tool naming/schema — is where the product breaks for the README's stated audience "Claude Desktop, Cursor, any MCP client")
Promise: "openapi-mcp works with Claude Desktop, Cursor, any MCP client — every OpenAPI operation becomes an MCP tool." Reality: via the official MCP Python SDK, initialize → tools/list → create/read/patch/list/delete all execute correctly (23 ms median full session); but the server emits a spec-invalid JSON-RPC line on connect that CRASHES the official SDK (DF-031), advertises no tools capability while serving 22 tools (DF-032), names 16/22 tools outside the MCP charset (DF-033), omits path parameters from every templated tool's inputSchema (DF-034), and the documented Makefile install dies on tarball-style trees (DF-035).

- [P1] DF-031 — wire violation: after notifications/initialized the server writes {"jsonrpc":"2.0","result":null} (no id, no method — neither response nor notification); the OFFICIAL MCP Python SDK throws 7 pydantic validation errors on connect. Never seen before because all 3 prior MCP runs hand-rolled JSON-RPC requests and never sent the notification. Site: pkg/mcp/server.go handleRequest (~112-130) replies to id-nil messages. Fix + raw-probe evidence in board row.
- [P1] DF-034 — all 16 templated tools omit their path parameters from inputSchema (get_projects_{project_id} advertises ZERO properties; the params work only when the client passes them blind). Schema-validating clients (Claude Desktop strict mode, conformance suites) must reject every call to 16/22 tools. Fix + acceptance in board row.
- [P1] DF-035 — Makefile git-stamp fallback breaks tarball-style installs: zero-commit repo → `git rev-parse --abbrev-ref HEAD` prints "HEAD" AND exits 128 → BRANCH="HEAD unknown" → stray token in -ldflags → linker usage dump, build dead AFTER the full module download (96 s measured on a fresh agent). Same tree without .git builds clean in 3 s. Fix in Makefile ~line 19 + tarball-install CI leg.
- [P2] DF-032 — initialize advertises capabilities:{} (no tools) while tools/list serves 22 tools; serverInfo.version hardcoded "1.0.0" (real: v0.1.1-151-gca30c1c6); protocolVersion pinned 2024-11-05. Strict clients gate on advertised capabilities.
- [P2] DF-033 — 16/22 tool names embed literal {curly} templates (get_tasks_{task_id}, …), outside the MCP Tool.name conventional charset ^[a-zA-Z0-9_-]{1,128}$.

Measured (perf Step 2b): official-SDK full session (spawn+initialize+tools/list) 21-27 ms (n=12, median 23); `hyperfine` openapi-mcp startup 10.7 ms ± 0.6; `openapi-cli request GET /tasks` 9.6 ms ± 0.5 warm. Nothing user-noticeable is slow — no PERF rows filed (4th consecutive run).

Install leg: PROVEN at HEAD (previous run's SKIPPED resolved). Fresh agent on bunker-mvp (las-01/03/04 offline, las-02 bunkerd activating/crash-loop): documented toolchain bootstrap + `make build-cli` → first pass rc=2 (DF-035 reproduced, 96 s), tarball-path retry rc=0 in 3 s; smoke on the fresh install: discover ✓, generate ✓ ("Commands registered and persisted"), typed-command name suggestion ✓ (`get-task`), generic request POST 201 ✓. Agent destroyed, key removed (destroy needed 3 attempts — see board note on bunker board).


Verdict: PROMISING-BUT-ROUGH (product solid, but the "second session" experience — the persisted store a user relies on after the first run — silently drops the `--output` formatting that works in the first)
Promise: "Turn any OpenAPI spec into a CLI, an MCP server, and a Go library — instantly; typed commands persist and reload on subsequent invocations." Reality: generation, discover, typed CRUD, 404 exit codes and the reload of typed commands all work (35.1ms ± 16.4ms warm, 0.03-0.04s cold discover/generate); the reload path's output-formatting is broken (DF-016 confirmed live, now DF-017 with wire evidence).

- [P2] DF-017 — persisted-command loader ignores `-o/--output` and forwards `--raw` as `?raw=true` (live wire evidence; DF-016 confirmation). `get-project 1 -o table` / `-o yaml` reloaded from the store print the raw JSON body; a logging proxy captured `GET /projects/1?raw=true` for `--raw` vs a clean `GET /projects/1` without. Session path (generator.go) formats correctly. Reproduced on a fresh bunker install too. Fix + acceptance criteria in board row.
- [P3] DF-018 — README Quick start never states the Go-toolchain (and CGO C-compiler) prerequisite; fresh Debian 13 has make/curl/git but no go, so the documented `make build-cli` dead-ends. Same gap hit in the 09-04 run; time-to-first-success on a clean box is dominated by the undocumented bootstrap.
- [P3] DF-019 — HTTP 404 prints the server error body followed by the FULL Usage block (exit code correct at 1). Scripting users read a flag-mistake dump where a compact not-found line belongs.
- [P2] QA-HARNESS-DF-020 — (harness, not muster) `~/.hermes/scripts/bunker-qa.sh` emitted a 0-byte qa-run.sh for muster: a comment containing backticked `docker pull` executes inside the unquoted generation heredoc, and `QA_UP_PREV_DIR` is baked while `DETECT_UP_PREV_DIR` is unbound for Go repos → `set -u` kills generation mid-script. Battery never ran; install+smoke legs were executed by hand on an equivalent fresh agent and PASSED (Go bootstrap 4s, documented build 51s, discover/generate/simple-test smoke ok).

Measured: `hyperfine --warmup 3 --runs 20 './bin/openapi-cli get-project 1'` → 35.1 ms ± 16.4 ms (min 16.3, max 75.9); discover/generate cold ≈ 0.03-0.04 s; `make build-cli` warm 5.4 s local / 51 s cold bunker. Nothing user-noticeable is slow — no PERF rows filed.

## Dogfood Findings (2026-09-25) — management-plane surface (same day, angle change per skill)

Verdict: PROMISING-BUT-ROUGH (the data-plane CLI remains solid; the ENTIRE management plane — profiles, credentials, tenants, audit — is largely cosmetic, and the documented recovery paths dead-end)
Promise: "config profiles, keychain-backed credentials, multi-tenant context, completion, inventories, audit, webhooks, mTLS work as documented." Reality: inventory add/list and webhook create/list/delete/test work; auth add/list stores credentials; completion loads; BUT profile switch persists nothing, credentials are never attached to requests, and defining one profile bricks tenant switching.

- [P1] DF-021 — defining ANY config profile bricks every existing tenant: `tenant set`/`tenant switch` fail with `unknown tenant "<id>"` for tenants `tenant list` still shows. internal/builtin/extended.go:322-329 validates against cfg.Profiles only once len(Profiles)>0; list reads tenants.json. Repro: fresh HOME → `tenant set acme` (ok) → add a `profiles:` block per configuration.md → `tenant set acme` → exit 1. Recovery = delete the profiles block. Fix + acceptance in board row.
- [P2] DF-022 — `config profile switch development` prints success but persists NOTHING (no file mtime changes, `config show` still `Default Profile: `); the documented global `--profile` flag does not exist (`unknown flag`, exit 1) and `MUSTER_PROFILE` is ignored. Profiles are write-only config — no activation path exists at all.
- [P2] DF-023 — stored credentials are never USED: `auth add` → 401 on the same request with no way to attach them (no flag/env/auto-wiring on `request` or generated commands; only manual `-H` works). docs troubleshooting 401 remedy loop dead-ends on nonexistent `config show auth`. Proven against the repo's own demo auth-service (:9803, bearer) and task-forge (:9801, X-API-Key).
- [P3] DF-024 — management-plane drift bundle: documented `aliases:` never resolve (`unknown command`); `config validate/check/hierarchy` print generic help (subcommands don't exist); `webhook delete/test` reject the NAME that create/list accept (ID-only); `MUSTER_AUDIT_ENABLED=1` produces zero events (audit.jsonl never created); `auth mtls generate` drops cert.pem+key.pem into CWD — from a repo root that is key material untracked and NOT gitignored (cleaned up this run).

Measured (perf Step 2b): `hyperfine --warmup 3 --runs 20 './bin/openapi-cli tenant current'` (reads config+tenants store) → 31.9 ms ± 21.3 ms warm; 27.9 ms ± 25.4 ms cold fresh-HOME. Nothing user-noticeable is slow — no PERF rows filed (3rd consecutive run with this result).

## Dogfood Findings (2026-09-04)
Verdict: SHIPPABLE (first run to earn it — all 7 surfaces verified working on HEAD; 3 new findings below, all tests/infra/docs, none break the product)
Promise: "Turn any OpenAPI spec into a CLI, an MCP server, and a Go library — instantly." Reality: holds. `./demo/run-all.sh` passed 23/23 checks in ~163s; full CLI CRUD round-trip vs live task-forge mock; MCP tools/list 22/22; daemon start/proxy/restart/status/stop all verified.

- [P1] DF-013 — Running the documented test suite (`go test -short ./...`) DESTROYS the user's persisted command store. demo/test-suites/100-cli-real-integration_test.go exec()s the real CLI `generate` without HOME/XDG isolation; the user's ~/.local/share/openapi-cli/commands.json gets overwritten with test fixtures (spec_path=/tmp/TestRealCLIIntegration…, base_url=127.0.0.1:<random>). Repro + fix in board row.
- [P1] DF-014 — Bunkerd (infra, repo bunker) lost its in-memory agent registry mid-session: fresh spawn failed "port range allocation: pool exhausted (10 ranges)" with 9 orphaned users holding ranges; a second agent was destroyed mid-session by a concurrent E2E battery run. Registry must persist + reconcile on boot. Filed on the bunker board as SPAWN-REG-001; cross-ref here.
- [P2] DF-015 — README quickstart verbatim dies on relative-server specs: petstore `servers[].url` is `/api/v3` (relative), so the generated `get-pet-by-id 1` exits 1 with `unsupported protocol scheme ""` client-side. `--base-url`/`MUSTER_BASE_URL` fix it (verified) but the README never says so for the CLI surface. Doc gap + resolution candidate.

Fix-verification of DF-007..DF-012 (all marked complete): **all six confirmed actually fixed on HEAD 01849718** — operationId-less generate yields 22 ops→21 unique commands, zero mangles, zero collisions (`create-project-task` distinct from `create-project`); daemon start-mode proxies real traffic and restart restarts; typed `--help` examples correct; `--version` present on all binaries. Bunker fresh-install leg: PASS after manual Go install (docs silently assume Go 1.26.6+; recorded in diagnostics).

## Dogfood Findings (2026-09-01)
Verdict: PROMISING-BUT-ROUGH
Promise: {"entry_point":"CLI binary bin/openapi-cli (cmd/openapi-cli); companion binaries openapi-mcp (MCP server, cmd/mcp-server) and openapi-daemon (daemon, cmd/daemon); also importable as Go packages under pkg/","promise":"Muster promises that a user can take any OpenAPI 3.x specification and instantly turn it into a working CLI + MCP server + daemon with zero hand-written code."}

- [P0] MCP surface broken as documented — every tools/call fails without an undocumented --base-url — MCP tools/call errors with 'unsupported protocol scheme ""' because the spec's servers[] field is never consulted; the README's Claude Desktop config (command + --spec only) yields a server whose calls all fail. Half the stated user base (AI agents via MCP) cannot use the product out of the box. Works only once the judge discovered the --base-url / MUSTER_BASE_URL retargeting, which no doc mentions.
- [P1] Documented `go test ./...` hard-fails on HEAD — TestDaemon_Stability_30Minute panics at Go's 10-minute default package timeout, so the documented build-from-source verification command fails after 10 minutes every run. A working escape hatch exists (go test -short / make test-short) but is undocumented in both README and AGENTS.md — a fresh user hits a guaranteed 10-minute failure.
- [P1] Advertised validation gate `make validate` is red — Fails at the lint gate with 8 errcheck issues (unchecked Fprintln/Fprintf/Close in cmd/daemon/main.go and internal/builtin/commands.go). A project that ships a `make validate` gate must be green on HEAD — shipping a red gate breaks the trust contract for contributors.
- [P1] README quick-start is a dead end in two places — `request GET .../pet/1 -o json` returns no data — petstore3.swagger.io 500s server-side (verified via direct curl) despite the README claiming /pet/1 'is stable' — and the documented example command `list-pets` does not exist for the documented spec (real commands: get-pet-by-id, find-pets-by-status). The CLI also prints the error twice. First-run flow fails for reasons the README neither predicts nor explains.
- [P2] 11 frictions from undocumented conventions and API shapes — Typed commands reject -b/--body (body fields become individual flags, path params positional, --help shows only body flags); typed commands generated from the demo spec-provider 404 because the stub spec advertises its own URL as the API server; demo spec-provider takes port as argv[1] (default 9801 collides with Task Forge), not PORT env; Go pkg API shapes undocumented — judge guessed ParseResult.Info/.Paths and []byte body; real API is ParseResult.Document (*openapi3.T) and std *http.Response. All surfaces otherwise functional.

## Dogfood Findings (2026-09-27) — run 12: fix verification of DF-036/037/039/040/042

Verdict: SHIPPABLE — the run-11 walls are down: MCP outbound auth works (real 201s via
`-auth-token-file` AND `MUSTER_AUTH_TOKEN`; no-cred calls surface the upstream 401 as a
typed tool error), Starlark builtins take headers (authed 201 / 401 / 401 contrast arms),
integration-guide §8 re-proved on 3 backends, and `SetHTTPClient` preserves cache/rate-limit
middleware (external Go consumer). Install leg PROVEN on sibling bunker-mvp after las-03
ssh-dead (bundle→clone→README bootstrap→`make build-cli` = 120s cold; discover smoke rc=0).

- [P1] DF-043 — DF-039 credential masking is wired on only ONE of two render paths: persisted (reloaded) typed commands print cs_* session keys and Bearer tokens in FULL via table AND `-o json` (`pkg/cmdstore/loader.go:499` never calls `maskCredentialValues`; the mask lives at `pkg/generator/generator.go:1375` in-session only). Ground truth from files: full `cs_sk_9f2a4c8e11d3SECRETVALUE` rendered both formats; `--raw` is the intended dump. Every user who runs `generate` then invokes the command hits the unmasked path. Fix: single source of truth for masking + regression test rendering a cs_* response through BOTH paths.
- [P3] DF-044 — demo services silently ignore a CLI-arg port (`PORT` env only; inkwell bound its :9803 default while I believed argv), demo READMEs list no service→port→auth mapping, and Flask exists only in the repo `.venv` (system python3 fails `ModuleNotFoundError`).
- [P3] DF-045 — README quickstart `git clone https://github.com/wojons/muster.git` dead-ends for any user without wojons credentials (private repo; verified on a fresh bunker agent). State the audience / supported acquisition path.
- [P2] SKIPPED-install-bunker — designated host bunker-las-03: ssh connect timeout to its tailnet name (2026-09-27, pre-run probe + per skill). Substitution per skill: sibling bunker-mvp online → install leg executed and PASSED there; las-03 stays flagged for infra follow-up.

No PERF rows: typed command 10.9 ms ± 0.7 ms warm / 35.5 ms cold first-run (hyperfine) —
4th consecutive dogfood run finding nothing user-noticeable.

## [ ] Fix CI: macOS jobs red on main — run 46407847370 (head 837bbd55, 2026-11-30T11:16:53Z)

Platform-scoped: "ARM64 Compatibility (macOS Apple Silicon)" exit 1 and "Test macos-latest"
exit 2 fail; ALL Linux + Windows jobs green in the same run. Job logs not retrievable via
annotations (generic "Process completed with exit code 1/2") — reproduce by running the
macOS test targets locally. Acceptance: macOS jobs green on a fresh main push; if it is an
environment fault (gtar/cache restore noise present in job 2 logs), pin or fix the workflow
step instead of the code.
