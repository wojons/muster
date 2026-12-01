# Verdict: RELEASE-031

**Task:** Trivy must scan a tag the metadata-action actually pushed
**Evaluated:** 2026-12-01T04:33:35.872148
**Result:** ✓ PASS (DEGRADED — skipped checks)

## Criteria

- ✓ **docker-build.yml Scan image image-ref is derived from the docker/metadata-action metadata output so the scanned ref is always a pushed tag; a tag-triggered Docker Build run concludes success; no product code change.**
  - (a) Derivation: .github/workflows/docker-build.yml:93 sets `image-ref: ${{ fromJSON(steps.meta.outputs.json).tags[0] }}` in the Scan image step (aquasecurity/trivy-action@v0.36.0); the old `ghcr.io/...:${{ github.ref_name }}` line was removed (git show HEAD diff). Same-source seam: Build and push uses `tags: ${{ steps.meta.outputs.tags }}` / `labels: ${{ steps.meta.outputs.labels }}` from the same `meta` step. (b) Tag-triggered success at HEAD: `gh run view 46568448074` → headSha 5109be587e8887a8a7c22317ce7c868b81d0b81e (= HEAD), conclusion success, and the Scan image step itself conclusion success; trigger is push of tag v0.2.0 (gh run list). (c) Scanned ref is a pushed tag: job log of 46568448074 shows `image-ref: ghcr.io/wojons/muster:0.2.0` and `Running Trivy with options: trivy image ghcr.io/wojons/muster:0.2.0`, while the same run's push log shows `pushing manifest for ghcr.io/wojons/muster:0.2.0@sha256:02d74b7ef8...` — identical ref, so the v-prefix/stripping bug (MANIFEST_UNKNOWN on run 46550139486) is gone. Back-compat: main push run 46563802786 of the same commit also success. (d) No product code change: `git show HEAD --name-only` lists only .github/workflows/docker-build.yml plus .coding-hermes board bookkeeping. (e) Fresh tests per .gitreins/config.yaml test_command (`go test -short -count=1 $(go list ./... | grep -v -e test/stability -e pkg/platform -e test/security)`) → EXITCODE=0 in /tmp/gotest.log. [resolution 0.08; docker-build.yml]

## Pipeline Stages

- ✓ **tier1**
  -   ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.021s
- ✓ **tier2**
  - COMPLETE
  ✓ docker-build.yml Scan image image-ref is derived from the docker/metadata-action metadata output so the scanned ref is always a pushed tag; a tag-triggered Docker Build run concludes success; no product code change.: (a) Derivation: .github/workflows/docker-build.yml:93 sets `image-ref: ${{ fromJSON(steps.meta.outputs.json).tags[0] }}` in the Scan image step (aquasecurity/trivy-action@v0.36.0); the old `ghcr.io/...:${{ github.ref_name }}` line was removed (git show HEAD diff). Same-source seam: Build and push uses `tags: ${{ steps.meta.outputs.tags }}` / `labels: ${{ steps.meta.outputs.labels }}` from the same `meta` step. (b) Tag-triggered success at HEAD: `gh run view 46568448074` → headSha 5109be587e8887a8a7c22317ce7c868b81d0b81e (= HEAD), conclusion success, and the Scan image step itself conclusion success; trigger is push of tag v0.2.0 (gh run list). (c) Scanned ref is a pushed tag: job log of 46568448074 shows `image-ref: ghcr.io/wojons/muster:0.2.0` and `Running Trivy with options: trivy image ghcr.io/wojons/muster:0.2.0`, while the same run's push log shows `pushing manifest for ghcr.io/wojons/muster:0.2.0@sha256:02d74b7ef8...` — identical ref, so the v-prefix/stripping bug (MANIFEST_UNKNOWN on run 46550139486) is gone. Back-compat: main push run 46563802786 of the same commit also success. (d) No product code change: `git show HEAD --name-only` lists only .github/workflows/docker-build.yml plus .coding-hermes board bookkeeping. (e) Fresh tests per .gitreins/config.yaml test_command (`go test -short -count=1 $(go list ./... | grep -v -e test/stability -e pkg/platform -e test/security)`) → EXITCODE=0 in /tmp/gotest.log. [resolution 0.08; docker-build.yml]
The Scan image ref now comes from the metadata-action output the push step used, and the tag-triggered run at this exact commit pushed and scanned ghcr.io/wojons/muster:0.2.0 and concluded success with only workflow/board files changed and the Go suite green (exit 0).

## Summary

Stage tier1: PASS
    ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.021s

Stage tier2: PASS
  COMPLETE
  ✓ docker-build.yml Scan image image-ref is derived from the docker/metadata-action metadata output so the scanned ref is always a pushed tag; a tag-triggered Docker Build run concludes success; no product code change.: (a) Derivation: .github/workflows/docker-build.yml:93 sets `image-ref: ${{ fromJSON(steps.meta.outputs.json).tags[0] }}` in the Scan image step (aquasecurity/trivy-action@v0.36.0); the old `ghcr.io/...:${{ github.ref_name }}` line was removed (git show HEAD diff). Same-source seam: Build and push uses `tags: ${{ steps.meta.outputs.tags }}` / `labels: ${{ steps.meta.outputs.labels }}` from the same `meta` step. (b) Tag-triggered success at HEAD: `gh run view 46568448074` → headSha 5109be587e8887a8a7c22317ce7c868b81d0b81e (= HEAD), conclusion success, and the Scan image step itself conclusion success; trigger is push of tag v0.2.0 (gh run list). (c) Scanned ref is a pushed tag: job log of 46568448074 shows `image-ref: ghcr.io/wojons/muster:0.2.0` and `Running Trivy with options: trivy image ghcr.io/wojons/muster:0.2.0`, while the same run's push log shows `pushing manifest for ghcr.io/wojons/muster:0.2.0@sha256:02d74b7ef8...` — identical ref, so the v-prefix/stripping bug (MANIFEST_UNKNOWN on run 46550139486) is gone. Back-compat: main push run 46563802786 of the same commit also success. (d) No product code change: `git show HEAD --name-only` lists only .github/workflows/docker-build.yml plus .coding-hermes board bookkeeping. (e) Fresh tests per .gitreins/config.yaml test_command (`go test -short -count=1 $(go list ./... | grep -v -e test/stability -e pkg/platform -e test/security)`) → EXITCODE=0 in /tmp/gotest.log. [resolution 0.08; docker-build.yml]
The Scan image ref now comes from the metadata-action output the push step used, and the tag-triggered run at this exact commit pushed and scanned ghcr.io/wojons/muster:0.2.0 and concluded success with only workflow/board files changed and the Go suite green (exit 0).

Overall: PASS ✓
