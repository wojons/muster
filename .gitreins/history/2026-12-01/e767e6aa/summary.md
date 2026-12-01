# Verdict: REVIEW-MUSTER-19

**Task:** Request with a path instead of a URL gets a recovery hint
**Evaluated:** 2026-12-01T20:22:25.956881
**Result:** ✓ PASS (DEGRADED — skipped checks)

## Criteria

- ✓ **PROOF: at HEAD, passing a path instead of a URL to the request command returns an error containing a recovery hint that names the required scheme or host form, asserted by a unit test that runs with go test ./internal/builtin/ -count=1 and passes. FAILIF: the error still gives no recovery hint or the asserting test is absent.**
  - internal/builtin/request.go:156-162: handleRequest detects parsedURL.Scheme == "" and returns `target %q has no URL scheme: a full http(s) URL is required (e.g. https://host%s), or use a generated command (openapi-cli generate)` — names the required scheme/host form. Asserted by TestHandleRequest_SchemelessTargetNamesRecovery in internal/builtin/request_schemeless_hint_test.go (4 subtests: bare path, no leading slash, empty target, ftp back-compat). Ran `go test ./internal/builtin/ -count=1` fresh: exit_code=0, `ok  github.com/wojons/muster/internal/builtin 22.908s`; targeted `-run TestHandleRequest_SchemelessTargetNamesRecovery -v`: all 4 subtests PASS, exit_code=0. E2E: `go run ./cmd/openapi-cli request GET /health` printed `Error: target "/health" has no URL scheme: a full http(s) URL is required (e.g. https://host/health), or use a generated command (openapi-cli generate)` and exited 1.
- ✓ **The new scheme-less branch is reachable from the real CLI entrypoint (the request command the task names), not only from the unit test**
  - cmd/openapi-cli/main.go:150 constructs builtin.NewRootCommandWithAudit; internal/builtin/root.go:121 does root.AddCommand(newRequestCommand(cfg)); internal/builtin/request.go:71-73 RunE delegates to handleRequest. Proven end-to-end by running the actual CLI: `go run ./cmd/openapi-cli request GET /health` returned the new recovery-hint error.
- ✓ **Back-compat: a present-but-unsupported scheme (ftp://) still reports through validateURLScheme with the old diagnostic, and pre-existing tests asserting it keep passing**
  - validateURLScheme (internal/builtin/request.go:105-110) is unchanged by the diff; the new branch only intercepts Scheme == "" (request.go:157). Subtest 'unsupported scheme keeps its own diagnostic' (request_schemeless_hint_test.go:41-48) asserts 'invalid URL scheme' and "ftp"; pre-existing TestHandleRequest_InvalidScheme (request_test.go:77-83) and TestValidateURLScheme (request_test.go:12-70) assert the old text and all pass in the same `go test ./internal/builtin/ -count=1` run (exit_code=0).

## Pipeline Stages

- ✓ **tier1**
  -   ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.022s
- ✓ **tier2**
  - COMPLETE
  ✓ PROOF: at HEAD, passing a path instead of a URL to the request command returns an error containing a recovery hint that names the required scheme or host form, asserted by a unit test that runs with go test ./internal/builtin/ -count=1 and passes. FAILIF: the error still gives no recovery hint or the asserting test is absent.: internal/builtin/request.go:156-162: handleRequest detects parsedURL.Scheme == "" and returns `target %q has no URL scheme: a full http(s) URL is required (e.g. https://host%s), or use a generated command (openapi-cli generate)` — names the required scheme/host form. Asserted by TestHandleRequest_SchemelessTargetNamesRecovery in internal/builtin/request_schemeless_hint_test.go (4 subtests: bare path, no leading slash, empty target, ftp back-compat). Ran `go test ./internal/builtin/ -count=1` fresh: exit_code=0, `ok  github.com/wojons/muster/internal/builtin 22.908s`; targeted `-run TestHandleRequest_SchemelessTargetNamesRecovery -v`: all 4 subtests PASS, exit_code=0. E2E: `go run ./cmd/openapi-cli request GET /health` printed `Error: target "/health" has no URL scheme: a full http(s) URL is required (e.g. https://host/health), or use a generated command (openapi-cli generate)` and exited 1.
  ✓ The new scheme-less branch is reachable from the real CLI entrypoint (the request command the task names), not only from the unit test: cmd/openapi-cli/main.go:150 constructs builtin.NewRootCommandWithAudit; internal/builtin/root.go:121 does root.AddCommand(newRequestCommand(cfg)); internal/builtin/request.go:71-73 RunE delegates to handleRequest. Proven end-to-end by running the actual CLI: `go run ./cmd/openapi-cli request GET /health` returned the new recovery-hint error.
  ✓ Back-compat: a present-but-unsupported scheme (ftp://) still reports through validateURLScheme with the old diagnostic, and pre-existing tests asserting it keep passing: validateURLScheme (internal/builtin/request.go:105-110) is unchanged by the diff; the new branch only intercepts Scheme == "" (request.go:157). Subtest 'unsupported scheme keeps its own diagnostic' (request_schemeless_hint_test.go:41-48) asserts 'invalid URL scheme' and "ftp"; pre-existing TestHandleRequest_InvalidScheme (request_test.go:77-83) and TestValidateURLScheme (request_test.go:12-70) assert the old text and all pass in the same `go test ./internal/builtin/ -count=1` run (exit_code=0).
The scheme-less request target now fails with a recovery hint naming the required http(s) URL form and the generate alternative, asserted by a passing unit test (go test ./internal/builtin/ -count=1, exit 0), verified end-to-end through the real CLI entrypoint, with the ftp:// diagnostic back-compat preserved.

## Summary

Stage tier1: PASS
    ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.022s

Stage tier2: PASS
  COMPLETE
  ✓ PROOF: at HEAD, passing a path instead of a URL to the request command returns an error containing a recovery hint that names the required scheme or host form, asserted by a unit test that runs with go test ./internal/builtin/ -count=1 and passes. FAILIF: the error still gives no recovery hint or the asserting test is absent.: internal/builtin/request.go:156-162: handleRequest detects parsedURL.Scheme == "" and returns `target %q has no URL scheme: a full http(s) URL is required (e.g. https://host%s), or use a generated command (openapi-cli generate)` — names the required scheme/host form. Asserted by TestHandleRequest_SchemelessTargetNamesRecovery in internal/builtin/request_schemeless_hint_test.go (4 subtests: bare path, no leading slash, empty target, ftp back-compat). Ran `go test ./internal/builtin/ -count=1` fresh: exit_code=0, `ok  github.com/wojons/muster/internal/builtin 22.908s`; targeted `-run TestHandleRequest_SchemelessTargetNamesRecovery -v`: all 4 subtests PASS, exit_code=0. E2E: `go run ./cmd/openapi-cli request GET /health` printed `Error: target "/health" has no URL scheme: a full http(s) URL is required (e.g. https://host/health), or use a generated command (openapi-cli generate)` and exited 1.
  ✓ The new scheme-less branch is reachable from the real CLI entrypoint (the request command the task names), not only from the unit test: cmd/openapi-cli/main.go:150 constructs builtin.NewRootCommandWithAudit; internal/builtin/root.go:121 does root.AddCommand(newRequestCommand(cfg)); internal/builtin/request.go:71-73 RunE delegates to handleRequest. Proven end-to-end by running the actual CLI: `go run ./cmd/openapi-cli request GET /health` returned the new recovery-hint error.
  ✓ Back-compat: a present-but-unsupported scheme (ftp://) still reports through validateURLScheme with the old diagnostic, and pre-existing tests asserting it keep passing: validateURLScheme (internal/builtin/request.go:105-110) is unchanged by the diff; the new branch only intercepts Scheme == "" (request.go:157). Subtest 'unsupported scheme keeps its own diagnostic' (request_schemeless_hint_test.go:41-48) asserts 'invalid URL scheme' and "ftp"; pre-existing TestHandleRequest_InvalidScheme (request_test.go:77-83) and TestValidateURLScheme (request_test.go:12-70) assert the old text and all pass in the same `go test ./internal/builtin/ -count=1` run (exit_code=0).
The scheme-less request target now fails with a recovery hint naming the required http(s) URL form and the generate alternative, asserted by a passing unit test (go test ./internal/builtin/ -count=1, exit 0), verified end-to-end through the real CLI entrypoint, with the ftp:// diagnostic back-compat preserved.

Overall: PASS ✓
