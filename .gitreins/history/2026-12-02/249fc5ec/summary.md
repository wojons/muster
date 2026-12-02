# Verdict: DOC-23

**Task:** docs(api): rate_limit block documents keys the loader never reads
**Evaluated:** 2026-12-02T06:15:56.924731
**Result:** ✓ PASS

## Criteria

- ✓ **PROOF: docs/api/README.md documents only the rate_limit keys the loader reads: its rate_limit block carries rate_per_sec and burst and carries no requests_per_second key and no algorithm key, consistent with pkg/config/types.go RateLimitConfig mapstructure tags; grep of the tracked docs sources for requests_per_second and token_bucket returns zero hits; the tracked docs/_build/api/README.html is regenerated so it also shows rate_per_sec. FAILIF: any tracked doc source or tracked docs/_build page still shows requests_per_second or algorithm token_bucket under rate_limit, or docs/api/README.md omits rate_per_sec.**
  - docs/api/README.md:383-386 rate_limit block = enabled/rate_per_sec: 10/burst: 100 only (no requests_per_second, no algorithm key); prose at 389-391 explains token-bucket semantics. Contract match: pkg/config/types.go:105-109 RateLimitConfig mapstructure tags are exactly enabled, rate_per_sec, burst. Gate command run fresh: `git grep -n "requests_per_second" -- docs/` and `git grep -n "token_bucket" -- docs/` both returned rc=1 (zero hits). Tracked docs/_build/api/README.html:440-447 shows the same block with rate_per_sec; regeneration verified live: `python3 docs/scripts/generate-docs.py --source docs --output /tmp/docgen_check` then `diff /tmp/docgen_check/api/README.html docs/_build/api/README.html` → IDENTICAL, so the tracked page is genuinely regenerated, not hand-edited. Out-of-scope hits checked and excluded by the criterion's own scope: k8s/overlays/prod/configmap-patch.yaml:37 (a live k8s manifest, not a doc source) and specs/RATE-LIMITING.md:31-47 (a different `rate_limiting:` design schema, not the loader contract); tracked docs sources and all four tracked docs/_build pages are clean. FAILIF conditions all disproven.

## Pipeline Stages

- ✓ **tier1**
  -   ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.014s
- ✓ **tier2**
  - COMPLETE
  ✓ PROOF: docs/api/README.md documents only the rate_limit keys the loader reads: its rate_limit block carries rate_per_sec and burst and carries no requests_per_second key and no algorithm key, consistent with pkg/config/types.go RateLimitConfig mapstructure tags; grep of the tracked docs sources for requests_per_second and token_bucket returns zero hits; the tracked docs/_build/api/README.html is regenerated so it also shows rate_per_sec. FAILIF: any tracked doc source or tracked docs/_build page still shows requests_per_second or algorithm token_bucket under rate_limit, or docs/api/README.md omits rate_per_sec.: docs/api/README.md:383-386 rate_limit block = enabled/rate_per_sec: 10/burst: 100 only (no requests_per_second, no algorithm key); prose at 389-391 explains token-bucket semantics. Contract match: pkg/config/types.go:105-109 RateLimitConfig mapstructure tags are exactly enabled, rate_per_sec, burst. Gate command run fresh: `git grep -n "requests_per_second" -- docs/` and `git grep -n "token_bucket" -- docs/` both returned rc=1 (zero hits). Tracked docs/_build/api/README.html:440-447 shows the same block with rate_per_sec; regeneration verified live: `python3 docs/scripts/generate-docs.py --source docs --output /tmp/docgen_check` then `diff /tmp/docgen_check/api/README.html docs/_build/api/README.html` → IDENTICAL, so the tracked page is genuinely regenerated, not hand-edited. Out-of-scope hits checked and excluded by the criterion's own scope: k8s/overlays/prod/configmap-patch.yaml:37 (a live k8s manifest, not a doc source) and specs/RATE-LIMITING.md:31-47 (a different `rate_limiting:` design schema, not the loader contract); tracked docs sources and all four tracked docs/_build pages are clean. FAILIF conditions all disproven.
The rate_limit docs now document exactly the keys RateLimitConfig reads (rate_per_sec, burst at docs/api/README.md:383-386), tracked docs sources grep clean for the retired keys, and the tracked _build page is byte-identical to fresh generator output — with one adjacent latent issue left open in a k8s manifest, outside the criterion's docs scope.

## Summary

Stage tier1: PASS
    ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.014s

Stage tier2: PASS
  COMPLETE
  ✓ PROOF: docs/api/README.md documents only the rate_limit keys the loader reads: its rate_limit block carries rate_per_sec and burst and carries no requests_per_second key and no algorithm key, consistent with pkg/config/types.go RateLimitConfig mapstructure tags; grep of the tracked docs sources for requests_per_second and token_bucket returns zero hits; the tracked docs/_build/api/README.html is regenerated so it also shows rate_per_sec. FAILIF: any tracked doc source or tracked docs/_build page still shows requests_per_second or algorithm token_bucket under rate_limit, or docs/api/README.md omits rate_per_sec.: docs/api/README.md:383-386 rate_limit block = enabled/rate_per_sec: 10/burst: 100 only (no requests_per_second, no algorithm key); prose at 389-391 explains token-bucket semantics. Contract match: pkg/config/types.go:105-109 RateLimitConfig mapstructure tags are exactly enabled, rate_per_sec, burst. Gate command run fresh: `git grep -n "requests_per_second" -- docs/` and `git grep -n "token_bucket" -- docs/` both returned rc=1 (zero hits). Tracked docs/_build/api/README.html:440-447 shows the same block with rate_per_sec; regeneration verified live: `python3 docs/scripts/generate-docs.py --source docs --output /tmp/docgen_check` then `diff /tmp/docgen_check/api/README.html docs/_build/api/README.html` → IDENTICAL, so the tracked page is genuinely regenerated, not hand-edited. Out-of-scope hits checked and excluded by the criterion's own scope: k8s/overlays/prod/configmap-patch.yaml:37 (a live k8s manifest, not a doc source) and specs/RATE-LIMITING.md:31-47 (a different `rate_limiting:` design schema, not the loader contract); tracked docs sources and all four tracked docs/_build pages are clean. FAILIF conditions all disproven.
The rate_limit docs now document exactly the keys RateLimitConfig reads (rate_per_sec, burst at docs/api/README.md:383-386), tracked docs sources grep clean for the retired keys, and the tracked _build page is byte-identical to fresh generator output — with one adjacent latent issue left open in a k8s manifest, outside the criterion's docs scope.

Review scope: repo-read (whole worktree; criteria source: task)

Overall: PASS ✓
