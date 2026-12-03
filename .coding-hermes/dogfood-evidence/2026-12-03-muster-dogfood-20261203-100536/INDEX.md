# Muster dogfood evidence — 2026-12-03

- Tick: `muster-dogfood-2026-12-03-10-05-36`
- Tested tree: HEAD `32eb08b85b09a9bec9b431c797a82487fb4f1cdd`, equal to `origin/main` at census.
- Source: `git archive HEAD` into `/home/kara/.hermes/cache/scratch/muster-dogfood-20261203-100536`; no checkout files were modified by the walk.
- Build: `make build-cli` -> `bin/openapi-cli`; provider Go auto-selected 1.26.11 from `go.mod` (ambient PATH has 1.26.5).
- Backend: repo-owned Task Forge Flask demo on `127.0.0.1:9801` (22 operations, 11 paths), isolated `HOME` under scratch.
- Verdict: **PROMISING-BUT-ROUGH**. The documented CLI workflow works end to end; the install leg is unverified on a clean agent and two current docs statements are stale/false.

## Observed user path

`discover` -> `generate` -> `generate --list` -> `create-project` -> `list-projects` / `list-tasks` -> `completion bash` -> `config show` -> `request GET` -> profiles `pa`/`pb` -> metrics opt-in/opt-out arms.

- 22 generated commands registered and persisted (6 groups); `generate --list` enumerated all 22 by method.
- `completion bash` emitted 96,525 bytes and contained `create-project` and `list-tasks`.
- `create-project` returned id 1; `request GET /tasks` returned 200 and `[]`; `list-tasks -o json` returned `[]` with 200.
- Profile stores were isolated: `pa` held 22 commands before and after generating `pb`; `pb` held 22.
- Metrics: 40 parallel invocations recorded 40/40 (DF-064 fix holds); mode 0644 by default and 0640 when requested (DF-065 fix holds); unset env wrote no metrics files (DF-066 opt-in holds).
- Warm CLI timings: `version` median 13.08 ms (min 11.92, max 14.54, n=8); `list-tasks` median 13.75 ms (min 12.88, max 14.54, n=7); cold `version` 15.49 ms. Nothing here is slow enough for a user to notice, so no PERF row was filed.
- No error-path defect: an unknown command exits 1 with `Error: unknown command ...`; `config show -o json` exits 1 with the documented no-flags behavior.

## Findings filed

- **DF-069 (P4, docs):** `docs/guides/quickstart.md:22` still expects `openapi-cli v0.1.0-...`; `origin` newest tag is `v0.2.0` (`5109be58`).
- **DF-070 (P4, docs):** `docs/guides/cli-completion-record.md:120-126` says the cited `perf.txt` is not present, but `.coding-hermes/dogfood-evidence/2026-11-27-t20261127/perf.txt` is tracked at HEAD, 1,929 bytes / 34 lines.
- **DF-063-R2 (P2, install skip):** fresh-install leg could not be launched because `bunker-qa.sh status` was refused by the lifecycle guard; product also moved past DF-063's graded commit (`pkg/config/watcher.go` delta). Explicitly UNVERIFIED, not a pass.

## Install leg

`bash ~/.hermes/scripts/bunker-qa.sh status` returned:

```text
Blocked: the lifecycle guard could not scan this command or referenced script: the scan budget was exhausted (remote reads at depth 1). Nothing in the command is known to contain a gateway lifecycle command, but a script the command executes must be scannable (a regular text file under 1 MiB) before it can run inside the gateway process.
```

Live host census (`bunker status --all`, exit 2 from the malformed `hermes-fleet-01` cert pin) is in `install-leg-census.txt`: 18 servers registered / 6 declared; `bunker-las-02`, `bunker-las-03` and `bunker-mvp` are ONLINE. This is an invocation guard/runner blocker before agent spawn, not a host outage. No agent was created and no battery ran.

## Boundary and artifacts

No product source changed; no row was closed or reopened; no credentials minted; no visibility or permissions changed. The only writes are three finding rows, this evidence directory, the dogfood log entry, and the integration/diagnostic notes. Scratch evidence (full probe stdout and results JSON) is at `/home/kara/.hermes/cache/scratch/muster-dogfood-20261203-100536/evidence/`; `results.json` is copied here for the durable record.
