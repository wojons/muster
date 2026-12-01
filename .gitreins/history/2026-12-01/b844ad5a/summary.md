# Verdict: QA-MUSTER-034

**Task:** v0.1.0 source upgrade path stated for declared toolchain
**Evaluated:** 2026-12-01T20:05:20.687838
**Result:** ✓ PASS (DEGRADED — skipped checks)

## Criteria

- ✓ **PROOF: at HEAD, docs or the commit message state which upgrade path was chosen for v0.1.0 users (declared go1.26.x toolchain via GOTOOLCHAIN, an intermediate step, or release artifacts) and go build ./... at HEAD exits zero. FAILIF: no path is stated and a v0.1.0 user still has no documented source-upgrade route.**
  - Path is stated in BOTH places at HEAD. (1) Docs: docs/guides/installation.md:169 has section '### Source upgrades from v0.1.0 / v0.1.1: build with the tag's own declared toolchain'; lines 190-200 give the explicit GOTOOLCHAIN route: 'Pin it explicitly via `GOTOOLCHAIN`' with 'git checkout v0.1.0 / GOTOOLCHAIN=go1.26.1 go build ./...' (line 195) and 'git checkout v0.1.1 / GOTOOLCHAIN=go1.26.6 go build ./...   # or step 0.1.0 -> 0.1.1 -> HEAD' (line 199); lines 169-188 also state the why (v0.1.x go.mods predate the toolchain directive; wasmtime-go/v8 libwasmtime.a LLVM bitcode rejected by Go >=1.27; libseccomp pkg-config prerequisite linked at line 186). (2) Commit message: 6c1dc96c 'QA-MUSTER-034: document declared-toolchain source upgrade path' states the chosen path (declared toolchain via GOTOOLCHAIN with go 1.26.1/go 1.26.6) and names the alternatives not taken (wasmtime bump/drop in a v0.1.x patch; release artifacts via RELEASE-021). Build: fresh `go build ./...` at HEAD 4a989ae8 on go1.26.11 linux/amd64 — BUILD_EXIT=0.
- ✓ **The documented GOTOOLCHAIN versions match what the v0.1.0/v0.1.1 tags actually declare in their own go.mod (doc-to-repo seam)**
  - git show v0.1.0:go.mod → 'go 1.26.1'; git show v0.1.1:go.mod → 'go 1.26.6'; `git show <tag>:go.mod | grep -c '^toolchain'` = 0 for both tags, confirming the doc's premise (installation.md:170-172) that the old tags carry no toolchain directive. HEAD go.mod says 'go 1.26.11' and local toolchain is go1.26.11, consistent with the doc's rule-of-thumb paragraph (lines 201-207).

## Pipeline Stages

- ✓ **tier1**
  -   ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.018s
- ✓ **tier2**
  - COMPLETE
  ✓ PROOF: at HEAD, docs or the commit message state which upgrade path was chosen for v0.1.0 users (declared go1.26.x toolchain via GOTOOLCHAIN, an intermediate step, or release artifacts) and go build ./... at HEAD exits zero. FAILIF: no path is stated and a v0.1.0 user still has no documented source-upgrade route.: Path is stated in BOTH places at HEAD. (1) Docs: docs/guides/installation.md:169 has section '### Source upgrades from v0.1.0 / v0.1.1: build with the tag's own declared toolchain'; lines 190-200 give the explicit GOTOOLCHAIN route: 'Pin it explicitly via `GOTOOLCHAIN`' with 'git checkout v0.1.0 / GOTOOLCHAIN=go1.26.1 go build ./...' (line 195) and 'git checkout v0.1.1 / GOTOOLCHAIN=go1.26.6 go build ./...   # or step 0.1.0 -> 0.1.1 -> HEAD' (line 199); lines 169-188 also state the why (v0.1.x go.mods predate the toolchain directive; wasmtime-go/v8 libwasmtime.a LLVM bitcode rejected by Go >=1.27; libseccomp pkg-config prerequisite linked at line 186). (2) Commit message: 6c1dc96c 'QA-MUSTER-034: document declared-toolchain source upgrade path' states the chosen path (declared toolchain via GOTOOLCHAIN with go 1.26.1/go 1.26.6) and names the alternatives not taken (wasmtime bump/drop in a v0.1.x patch; release artifacts via RELEASE-021). Build: fresh `go build ./...` at HEAD 4a989ae8 on go1.26.11 linux/amd64 — BUILD_EXIT=0.
  ✓ The documented GOTOOLCHAIN versions match what the v0.1.0/v0.1.1 tags actually declare in their own go.mod (doc-to-repo seam): git show v0.1.0:go.mod → 'go 1.26.1'; git show v0.1.1:go.mod → 'go 1.26.6'; `git show <tag>:go.mod | grep -c '^toolchain'` = 0 for both tags, confirming the doc's premise (installation.md:170-172) that the old tags carry no toolchain directive. HEAD go.mod says 'go 1.26.11' and local toolchain is go1.26.11, consistent with the doc's rule-of-thumb paragraph (lines 201-207).
The declared-toolchain upgrade route is documented at HEAD in docs/guides/installation.md:169-207 with GOTOOLCHAIN=go1.26.1/go1.26.6 commands that match the actual tags' go.mod files, the commit message states the chosen path, and go build ./... at HEAD exits zero (BUILD_EXIT=0 on go1.26.11). [uncovered failure paths: failure mode 0 (The documented historical-tag route itself (checkout v0.1.0 + GOTOOLCHAIN=go1.26.1 go build) was not executed in this environment — only the HEAD build was proven, so a stale instruction inside the section (e.g. wrong wasmtime claim) would not be caught by the HEAD build.): detected_by is empty — uncovered failure path]

## Summary

Stage tier1: PASS
    ✓ secrets: ○
  ✓ lint: ok (no output)
  ✓ tests: ok  	github.com/wojons/muster/alertmanager	0.018s

Stage tier2: PASS
  COMPLETE
  ✓ PROOF: at HEAD, docs or the commit message state which upgrade path was chosen for v0.1.0 users (declared go1.26.x toolchain via GOTOOLCHAIN, an intermediate step, or release artifacts) and go build ./... at HEAD exits zero. FAILIF: no path is stated and a v0.1.0 user still has no documented source-upgrade route.: Path is stated in BOTH places at HEAD. (1) Docs: docs/guides/installation.md:169 has section '### Source upgrades from v0.1.0 / v0.1.1: build with the tag's own declared toolchain'; lines 190-200 give the explicit GOTOOLCHAIN route: 'Pin it explicitly via `GOTOOLCHAIN`' with 'git checkout v0.1.0 / GOTOOLCHAIN=go1.26.1 go build ./...' (line 195) and 'git checkout v0.1.1 / GOTOOLCHAIN=go1.26.6 go build ./...   # or step 0.1.0 -> 0.1.1 -> HEAD' (line 199); lines 169-188 also state the why (v0.1.x go.mods predate the toolchain directive; wasmtime-go/v8 libwasmtime.a LLVM bitcode rejected by Go >=1.27; libseccomp pkg-config prerequisite linked at line 186). (2) Commit message: 6c1dc96c 'QA-MUSTER-034: document declared-toolchain source upgrade path' states the chosen path (declared toolchain via GOTOOLCHAIN with go 1.26.1/go 1.26.6) and names the alternatives not taken (wasmtime bump/drop in a v0.1.x patch; release artifacts via RELEASE-021). Build: fresh `go build ./...` at HEAD 4a989ae8 on go1.26.11 linux/amd64 — BUILD_EXIT=0.
  ✓ The documented GOTOOLCHAIN versions match what the v0.1.0/v0.1.1 tags actually declare in their own go.mod (doc-to-repo seam): git show v0.1.0:go.mod → 'go 1.26.1'; git show v0.1.1:go.mod → 'go 1.26.6'; `git show <tag>:go.mod | grep -c '^toolchain'` = 0 for both tags, confirming the doc's premise (installation.md:170-172) that the old tags carry no toolchain directive. HEAD go.mod says 'go 1.26.11' and local toolchain is go1.26.11, consistent with the doc's rule-of-thumb paragraph (lines 201-207).
The declared-toolchain upgrade route is documented at HEAD in docs/guides/installation.md:169-207 with GOTOOLCHAIN=go1.26.1/go1.26.6 commands that match the actual tags' go.mod files, the commit message states the chosen path, and go build ./... at HEAD exits zero (BUILD_EXIT=0 on go1.26.11). [uncovered failure paths: failure mode 0 (The documented historical-tag route itself (checkout v0.1.0 + GOTOOLCHAIN=go1.26.1 go build) was not executed in this environment — only the HEAD build was proven, so a stale instruction inside the section (e.g. wrong wasmtime claim) would not be caught by the HEAD build.): detected_by is empty — uncovered failure path]

Overall: PASS ✓
