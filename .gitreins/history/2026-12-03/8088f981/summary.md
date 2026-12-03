# Verdict: DOC-24-R2

**Task:** Document AsyncAPI protocol adapter
**Evaluated:** 2026-12-03T00:58:33.478102
**Result:** ✓ PASS (DEGRADED — skipped checks)

## Pipeline Stages

- ✓ **tier1**
  -   ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.032s
- ✓ **tier2**
  - INCOMPLETE
  ✗ Coverage FAILED — ungraded: PROOF: docs/guides/asyncapi-adapter.md exists, docs/guides/commands.md contains a protocol asyncapi section, and the page names all 13 flags reported by openapi-cli protocol asyncapi consume --help plus the bounded-collect defaults and exit ladder 0/3/4/1 and the consumer-group limitation. FAILIF: the asyncapi guide is missing, any documented flag is absent from the help output, or the page promises consumer groups, offset commits, or durable subscriptions.
Evaluator error: LLM call failed: LLM request failed after 3 attempts (provider=openai model=glm-5.3-flash url=https://api.z.ai/api/coding/paas/v4/chat/completions key=<GITREINS_LLM_API_KEY>) — last error: 429 Client Error: Too Many Requests for url: https://api.z.ai/api/coding/paas/v4/chat/completions

## Summary

Stage tier1: PASS
    ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.032s

Stage tier2: PASS
  INCOMPLETE
  ✗ Coverage FAILED — ungraded: PROOF: docs/guides/asyncapi-adapter.md exists, docs/guides/commands.md contains a protocol asyncapi section, and the page names all 13 flags reported by openapi-cli protocol asyncapi consume --help plus the bounded-collect defaults and exit ladder 0/3/4/1 and the consumer-group limitation. FAILIF: the asyncapi guide is missing, any documented flag is absent from the help output, or the page promises consumer groups, offset commits, or durable subscriptions.
Evaluator error: LLM call failed: LLM request failed after 3 attempts (provider=openai model=glm-5.3-flash url=https://api.z.ai/api/coding/paas/v4/chat/completions key=<GITREINS_LLM_API_KEY>) — last error: 429 Client Error: Too Many Requests for url: https://api.z.ai/api/coding/paas/v4/chat/completions

Review scope: repo-read (whole worktree; criteria source: task)

Overall: PASS ✓
