# Release notes — v0.1.1..v0.2.0

Census: 1049 non-merge commits (feat=26, fix=151, other=872).

## Highlights

- 5b4f1ffa feat(graphql): bounded-collect subscriptions over in-process WS server (PROTO-022)
- 23de9403 feat(cli): make generated commands discoverable — generate hint, listing, completion (DF-061)
- b1505b57 feat(cli): muster_cli_invocations_total + muster_cli_duration_seconds with atomic textfile completion record (OBS-MUSTER-5)
- d1af741a feat(protocol): PROTO-021 asyncapi kafka transport end-to-end
- fd37ce1c feat: standardize Muster metric namespaces. Addresses OBS-MUSTER-4.
- 2160d71a feat(mcp): record MCP tool calls as metrics + audit events
- d4059627 feat(audit): add audit verify verb for hash-chain integrity (DF-059)
- 4e28d297 feat(mcp,daemon): credential-type aware headers and daemon-side credential injection
- 2eac74f1 feat(audit): implement hash chain + redaction per spec (DOC-13)
- 2fe63411 feat: SOAP/WSDL 1.1+2.0 adapter — ingestion, envelope builder, fault mapping. Addresses PROTO-008.
- 87b1e0f4 feat(middleware): caller-context deadline propagation (PROTO-020)
- 9143dcce feat(openapi): support Swagger 2 ingestion. Addresses PROTO-006.
- d16ec319 feat: prove MCP auth end to end and document the credential path. Addresses DF-036.
- 4b231df6 feat: authenticate MCP outbound requests. Addresses DF-036.
- a7aa5079 feat: add optional headers dict to Starlark HTTP builtins. Addresses DF-037.
- c6630bcc feat(PROTO-015): HTTP/3 (QUIC) client transport, opt-in, with HTTP/2 as the reported fallback
- b572ed57 feat(PROTO-014): HTTP/2 client transport with the negotiated version observable
- 81ee6cc2 feat(PROTO-016): .proto support per PROTO-013
- dff344b1 feat(PROTO-016): .proto support per PROTO-013
- 0ad400d9 feat(PROTO-016): .proto support per PROTO-013
- 73c71025 feat(proto-005): graphql ingestion + single-endpoint request builder
- 92f30a4e feat(proto-003): grpc streaming with bounded output contract
- bcf13f44 feat(df-027): add config profile create subcommand
- 5375a106 feat(protocol): gRPC adapter seam — .proto + descriptor-set ingestion, server-reflection discovery, unary invocation (PROTO-002)
- 290b94c8 feat(auth): attach stored credentials to requests via --auth (DF-023)
- fecee3c4 feat(protocol): JSON-RPC 2.0 transport + OpenRPC discovery (PROTO-004)

## Fixes

- 5109be58 fix(release): trivy scans the metadata action primary tag, not ref_name
- 4c513eca fix(release): grant contents: write to the release job — GITHUB_TOKEN 403 creates no release
- f71bb712 fix(cli): serialize cobra Find so concurrent completion records cannot data-race
- 9803b8e0 fix(release): fetch all tags in the release job so the upgrade gate can run
- 434bea1e fix(qa063): derive both dual-stack fixture legs from one binding to survive port collisions
- 05509978 fix(qa061): make TestProxyHandler_CallerCancellationPropagates deterministic under load
- e06b4011 fix(df064): check errcheck on the completion-lock stderr warning
- 012fee9e fix(df064): scope the cross-process exactness tests to platforms with flock
- be5e9460 fix(df064): flock the CLI completion record so concurrent invocations are counted exactly
- 2aad1dcd fix(proto022): clean wall-clock stop for GraphQL subscriptions; wstest earlyStop double-close
- 72eb628b fix(deps): bump gorilla/websocket to the GO-2026-6278 fixed revision
- db127611 fix: accept Go duration form for MUSTER_HTTP_TIMEOUT and warn on invalid values (QA-MUSTER-045)
- e5508a73 fix: enforce requestBody.required correctly in generated write commands (QA-MUSTER-036, fix round 2)
- dd177d55 fix: enforce requestBody.required in generated write commands (QA-MUSTER-036)
- 946d1480 fix(cli): suppress usage block on runtime errors for grpc and protocol graphql; assert all five surfaces (REVIEW-MUSTER-32)
- 24150804 fix(test): synchronize test-harness output capture and pkg/client retry tests under -race. Addresses RELEASE-026.
- f0b97c6c fix(mcp): flush final stdio reply before EOF shutdown. Addresses REVIEW-MUSTER-13.
- b417a203 fix(mcp): flush final stdio reply before EOF shutdown. Addresses REVIEW-MUSTER-13.
- db07ea98 fix(mcp): close error_class gaps — upstream, auth, unobserved tool calls (OBS-MUSTER-008)
- 96af0330 fix(daemon): make metrics bind failure operator-visible (QA-MUSTER-053)
- 582b68d7 fix(qa-harness): QA-MUSTER-13-R2 upgrade cell provisions libseccomp-dev+pkg-config on clean agents — evidence
- 65c34669 fix(generator): QA-MUSTER-041 form-encoded/multipart bodies now generate body flags + MCP schema — no silent drops
- c1932a84 fix(mcp-server): QA-MUSTER-055 TestBinaryExecution_ContextTimeout asserts deterministic teardown property instead of 2s wall clock
- b91741ae fix(client): gate non-idempotent replay behind explicit opt-in
- 413d555f fix(client): never replay non-idempotent requests on retry
- 315143ab fix(openapi): handle writer errors in WriteValidationWarning (CI errcheck)
- bd211246 fix(mcp): warn-and-continue on schema validation errors so real-world specs start
- 56e0332a fix(daemon): keep the Windows start guard attributable while held
- 80ea85b5 fix(config): stop deriving Windows config paths from unset env vars
- 3cf3e2bd fix(builtin): check the close error in the torn-store probe
- e349157f fix: retry transient HTTP failures on request and generated commands
- f057e43b fix(builtin): warn on a torn command store from the meta-command path. Addresses QA-MUSTER-043.
- 8644b0cc fix: refuse a second daemon start on a live socket with a shared pre-bind lock. Addresses QA-MUSTER-035.
- 887c2057 fix(generate): explicit --base-url outranks the spec servers[0]. Addresses REVIEW-MUSTER-28.
- 5c65160f fix(tenant): resolve the active tenant from one store in every reader
- 891c8de1 fix(builtin): mount grpc under protocol so protocol --help lists every adapter
- 7d27689c fix(builtin): mount grpc under protocol and correct the two-level adapter docs
- f194761a fix(cmdstore): report a torn persisted store instead of silently dropping generated commands
- 34432f47 fix(repo): scope the .gitignore SKILL.md rule to the repo root
- 1a760b8f fix(cli): load persisted commands when a word follows the -- separator
- 18d5a54a fix(daemon): single v prefix in usage header. Addresses QA-MUSTER-032.
- b5cddc54 fix: correct OBS-MUSTER-4 documentation residue
- 97645c5c fix(generator): avoid reserved flag collisions
- 39f8ef10 fix: repair atomic release package mapping
- 3c172183 fix: finish cross-platform release gates
- fa03f9fa fix: isolate config tests from shared temp dirs; Addresses QA-MUSTER-031.
- fc6bb55f fix: make cross-platform release gates portable
- 5991dda2 fix: handle daemon readiness response body close errors. Addresses RELEASE-019.
- a3e62c86 fix: finish deterministic table ordering. Addresses DF-MUSTER-6-R3.
- 6528096f fix: stabilize cmdstore table rendering. Addresses DF-MUSTER-6-R2.
- d6206532 fix: stabilize table column ordering. Addresses DF-MUSTER-6.
- 8d8def9b fix: add missing godebug module requirement. Addresses QA-MUSTER-030.
- 22be6496 fix: wire daemon audit events for OBS-MUSTER-2-R3
- fd954d9c fix: wire OBS-MUSTER-2 audit metrics and race-safe test
- 9524f6f2 fix(deployments): hardened stack runs a long-lived daemon and a real healthcheck (QA-MUSTER-029 acceptance)
- 7d09295c fix(deps): remediate called vulnerabilities
- aca03c0a fix: Carter r2 P0/P1/P2 — executable release path, honest readiness, seccomp clone3, lint (RELEASE-015, QA-MUSTER-029, OBS-MUSTER-6)
- 831d19a3 fix(deps): remediate called vulnerabilities
- 14449b1f fix(deploy): CMD-prefix the security-stack healthcheck, gate compose parsing
- 6ed35918 fix(ops): repair hardened compose healthcheck
- 71c44243 fix(makefile): dedupe bench target (REVIEW-MUSTER-BENCH-20261027)
- 625c354f fix: add openapi-daemon to Dockerfile (all three binaries now shipped)
- 50559e62 fix(test): accept proxy errors in DNS failure test under network-cut conditions
- 4e363254 fix(audit): enforce retention and bound newest reads. Addresses DOC-15.
- 5d74a104 fix(audit): resolve the full nested command path on the failure path
- 334c1953 fix(audit): keep retention O(1) so bounded --limit reads stay bounded
- 6e5c0600 fix(audit): enforce retention and bound newest reads. Addresses DOC-15.
- b14e746f fix(build): repair cross-platform script entry points. Addresses QA-MUSTER-20.
- 3a86f855 fix(build): repair cross-platform script entry points. Addresses QA-MUSTER-20.
- 082ee687 fix(daemon): isProcessRunning excludes zombie processes (QA-MUSTER-21)
- e804a785 fix(audit): `audit show --limit N` returns the newest N, not the oldest (DF-050-R2)
- 43752d08 fix(test): split stdout/stderr in TestCLI_VersionCommand (QA-MUSTER-8-R2)
- 5e427c24 fix: redact URL-embedded credentials from audit sink
- 7cb5f306 fix: prevent MCP Run shutdown wedge. Addresses QA-MUSTER-19-R2.
- a086dc00 fix(request): percent-encode query parameter values
- e49c0635 fix(cli): persist spec parameter positions and support authenticated spec URLs
- 9a516992 fix(generator): survive flag-name collisions in generated commands
- f848499a fix(demo): render colors in Summary Passed/Failed lines
- de9f2f9b fix(audit): populate User field from actor.id (DF-055)
- 50f16e08 fix: audit log records actual subcommand path on ExecuteContext failure
- a795cc28 fix: gofmt trailing whitespace on cmd/openapi-cli/main.go (tick 846)
- f803684e fix(audit): remove duplicate LogCommand call and fix success flag
- fe07a783 fix(audit): snake_case audit wire shape + non-blank event_type
- 71bfe915 fix(platform): handle raw keyring 'not found' errors in LinuxKeychain.Retrieve
- 530c58db fix(auth): translate secret-service keyring not-found to ErrNotFound
- a9c7f6e9 fix: SecretServiceKeyring.searchItem uses Service.SearchItems (not Collection)
- c6eca0fd fix(test): skip keychain tests when Secret Service is non-functional (QA-MUSTER-18)
- 68f7d936 fix(audit): audit show/log render newest-first with action+level columns (DF-050)
- ee8fe3ab fix(audit): remove top-level Success field, use nested Result.Success
- b8ba0232 fix(soap): render integer-valued floats as plain decimals, not scientific notation
- 50aea846 fix(soap): qualify payload root with schema namespace + fix integer rendering
- e84fccd1 fix: qualify the SOAP payload root with its schema namespace. Addresses DF-048.
- e31bc228 fix(readme): update demo counts to measured values (README-046)
- 583aba9a fix: eliminate caller-deadline race in stream cancellation (PROTO-009)
- 91a46f4b fix(demo): flask dependency check + requirements.txt (REVIEW-MUSTER-5)
- 9c90c0ef fix(e2e): pass -spec to MCP tests after no-tools boot refusal; pin the contract
- dcaf45ef fix: derive version from embedded build info for unstamped builds (REVIEW-MUSTER-2)
- edaddb9a fix(ci): quarantine live-gRPC windows tests, real-pipe mcp stdin — INT-CI-005 windows residuals
- dc51bf58 fix(mcp): refuse to start openapi-mcp with no tools instead of an empty tools/list
- bcba03e7 fix(ci): deterministic windows tests — INT-CI-004B ratelimit poll + mcp bounded wait
- adb57e4d fix(ci): windows go test crashes — INT-CI-004 windows leg
- 8843cc5b fix(test): skip real-upgrade test in tagless synced trees — QA-MUSTER-17
- ec20cdbc fix(ci): best-effort SARIF upload on private repo — INT-CI-004 docker leg
- 12c21cba fix(ci): transcript caller-stop + golden CRLF for cross-platform tests
- fa37dc58 fix(ci): cross-platform test isolation for Windows/macOS
- 870591ec fix(tests): isolate UserConfigFilePath tests from platform-specific home dirs
- 46414961 fix(tests): per-uid command-cache path + per-run e2e build dirs (QA-MUSTER-10)
- b62fb1cb fix(wasm): make demo transform.wasm a real WASI stdin/stdout command filter
- 0699588b fix(exploits/wasm): drop wasmtime-go CGO dependency — fresh-install build fix (QA-MUSTER-12)
- fd037318 fix(daemon): cross-platform SysProcAttr for Windows build
- 3611eef3 fix: drop the token-file hint from the daemon's start, proxy and status banners. Addresses DF-047.
- e4c5bbd3 fix(mcp): bound stdin message size and survive oversized messages. Addresses DF-046.
- 7890ac1d fix: sanitize MCP tool names to the conventional pattern and preserve path-param mapping. Addresses DF-033.
- 3fa3cf1a fix: structured MCP tools/call error and response content. Addresses DF-038.
- b64c738c fix: preserve protocol version and response headers in cached 2xx responses. Addresses DF-041.
- 7686559f fix(mcp): path-item-level path params reach tool inputSchema (DF-034 round 2)
- 7ca97ecf fix(mcp): advertise path template params in templated tool inputSchema (DF-034)
- 6e44888a fix(build): stamp Docker release images and normalize empty version stamps
- f377600f fix(cmdstore): mask persisted credential output. Addresses DF-043.
- f7541169 fix(deploy): allow compose host port overrides. Addresses QA-MUSTER-5.
- b79506c5 fix(lint): clear unchecked write diagnostics. Addresses QA-MUSTER-7.
- a5e9b2e0 fix(git): ship the repository pre-commit guard. Addresses HOOK-001.
- ca837b2a fix(mcp): advertise tools capability and version. Addresses DF-032.
- d17cabf1 fix: align release metadata with module
- 3e8d1256 fix: suppress MCP notification responses
- e2f987d0 fix: align release metadata with module
- 328ac554 fix: preserve client middleware on replacement. Addresses DF-042.
- a3719bd5 fix: mask session API keys in generated output. Addresses DF-039.
- d8764293 fix(PROTO-019): attach request bodies for any method, not just POST/PUT/PATCH
- ccfb0992 fix(DF-035): make Makefile git stamp fallback safe in zero-commit repos
- 478798c7 fix(df-028): sandbox ambient-HOME store leak in generate_test.go
- e397e7a9 fix(aud-001): unify audit sink path between command hook and audit events
- 73b22fb6 fix(df-024): resolve aliases, webhook name-or-id, audit emit, mtls location
- 8b3f351f fix(df-025): allow endpoint-only jsonrpc invocation without --doc
- 164f5d2a fix(df-026): resolve relative proto file against first declared dir=
- dc36ca9a fix(config): persist profile switch, honor MUSTER_PROFILE, add global --profile flag. Addresses DF-022.
- ec67cf2a fix(tenant): accept persisted tenants when profiles exist (DF-021)
- 7d29a2b7 fix: systemd unit ExecStarts reference binaries and flags that do not exist
- b4ffd160 fix: silence usage on runtime errors in generated and reloaded commands.
- e7728242 fix: persisted-command loader honors --output and consumes --raw locally
- 7f366c9c fix(generate): resolve relative server URLs against the spec fetch URL; document --base-url
- 4bc86b2c fix(platform): make seccomp an opt-in build tag so fresh systems build without libseccomp-dev
- 8e57d048 fix(demo): suites resolve repo-root binaries and fail loudly. Addresses DEMO-1.
- c7c621d1 fix(compose): provide a default service profile.
- 4bf57e31 fix(test): isolate CLI integration test from user's real command store. Addresses DF-013.
- 62cea1ed fix: bump golang.org/x/crypto v0.55.0 -> v0.56.0 (GO-2026-6355/6354 ssh DoS) (DEPS-003)
- 07df9a92 fix: spec-provider advertises its own URL and reads PORT env (DF-MUSTER-5) [ci skip]
- dc3fd363 fix: add --body/-b raw JSON flag to typed generated commands (DF-MUSTER-5) [ci skip]
- 30de4142 fix: README quick-start dead ends + single error print (DF-MUSTER-4) [ci skip]
- 04fc6db2 fix: make validate green — handle 8 errcheck findings (DF-MUSTER-3) [ci skip]
- 905f6f9a fix: MCP server resolves base URL from spec servers[] (DF-MUSTER-1) [ci skip]

## Breaking changes

- db2f4ac3 board(muster): RELEASE-014 pass 28 — NO-GO held, candidate re-anchored to 3b338108
- f0fba661 docs(releng): re-anchor the readiness sweep to tip 188758b4 -> 9d38b44a
- ac44b4f0 releng: record muster pass-8 terminal-CI delta (NO-GO)
- 35cce8f7 releng(muster): pass-2 re-certification — NO-GO for v0.2.0 at fed18fa4

## Other changes

872 other non-merge commits (chore, docs, test, ci, board, qa, ops, evidence, demo and ticket-tagged subjects). Full list: `git log --oneline v0.1.1..v0.2.0`.

## Install

- Scripted: `scripts/install.sh` from this repository downloads the
  release archive for the detected platform from the GitHub release
  (set `VERSION=v0.2.0` to pin; default `latest`).
- Direct, version-pinned:
  `https://github.com/wojons/muster/releases/download/v0.2.0/muster-v0.2.0-<os>-<arch>.tar.gz`
  (`.zip` on Windows) plus `checksums.txt`; verify with
  `sha256sum -c checksums.txt`.
- Build from source per README.md (Go 1.26.11+, `make build`).

## Known issues

None known at publication time.
