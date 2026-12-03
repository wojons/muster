# Verdict: DOC-31

**Task:** Match the documented daemon transport to the binary
**Evaluated:** 2026-12-03T10:43:23.874655
**Result:** ✓ PASS (DEGRADED — skipped checks)

## Pipeline Stages

- ✓ **tier1**
  -   ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.019s
- ✓ **tier2**
  - INCOMPLETE
  ✗ Coverage FAILED — ungraded: PROOF: docs/api/README.md contains no --type http invocation, no --port 8080 flag, and no localhost:8080 REST base URL; the Daemon API section documents the Unix socket path flag --socket and proxy mode --backend-url exactly as openapi-cli daemon start --help prints them. FAILIF: docs/api/README.md still documents a TCP API port or an openapi-cli daemon flag that the binary does not define.
Evaluator error: LLM call failed: LLM request failed after 3 attempts (provider=openai model=glm-5.3-flash url=https://api.z.ai/api/coding/paas/v4/chat/completions key=<GITREINS_LLM_API_KEY>) — last error: 429 Client Error: Too Many Requests for url: https://api.z.ai/api/coding/paas/v4/chat/completions

## Summary

Stage tier1: PASS
    ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.019s

Stage tier2: PASS
  INCOMPLETE
  ✗ Coverage FAILED — ungraded: PROOF: docs/api/README.md contains no --type http invocation, no --port 8080 flag, and no localhost:8080 REST base URL; the Daemon API section documents the Unix socket path flag --socket and proxy mode --backend-url exactly as openapi-cli daemon start --help prints them. FAILIF: docs/api/README.md still documents a TCP API port or an openapi-cli daemon flag that the binary does not define.
Evaluator error: LLM call failed: LLM request failed after 3 attempts (provider=openai model=glm-5.3-flash url=https://api.z.ai/api/coding/paas/v4/chat/completions key=<GITREINS_LLM_API_KEY>) — last error: 429 Client Error: Too Many Requests for url: https://api.z.ai/api/coding/paas/v4/chat/completions

Review scope: repo-read (whole worktree; criteria source: task)

Overall: PASS ✓
