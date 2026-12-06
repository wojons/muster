# QA-MUSTER-060 — docker_build cell build context derived from Dockerfile COPY/ADD sources

Date: 2026-12-06 · Harness file: `/home/kara/.hermes/scripts/bunker-qa.sh` (NOT git-tracked in
muster — this commit carries evidence only) · Docker: 29.1.3 (buildx v0.17.1 present; builds below
pinned to the legacy builder with `DOCKER_BUILDKIT=0` to mirror battery conditions and the
dogfood-log proven command).

## Defect

The `docker_build` cell always used this script's cwd (the repo root) as the build context — the
QA-HERMES-CANOPY-51 default. That default is load-bearing for root-relative-source Dockerfiles
(hermes-canopy `deploy/Dockerfile`, pinned by QA-HERMES-CANOPY-51/55), but it broke the sibling-source
shape: muster's `deployments/backup/Dockerfile` copies bare sibling names (`backup-database.sh`,
`restore-database.sh`, `verify-backup.sh`, `backup-monitor.sh`), which do not exist at the repo root.
The correct invocation was already proven live in muster `.coding-hermes/dogfood-log.md:594`:
`docker build -f ./deployments/backup/Dockerfile ./deployments/backup`.

## Fix (in bunker-qa.sh)

New helper `qa_docker_build_context()`, defined directly above the docker_build cell in the generated
battery script, plus the cell resolution line now reading:

    DOCKER_CONTEXT="${DOCKER_BUILD_CONTEXT:-${QA_DOCKER_CONTEXT_DEFAULT:-$(qa_docker_build_context "$DOCKERFILE_PATH")}}"

Derivation rule: the context becomes the Dockerfile's directory ONLY when EVERY context-referencing
COPY/ADD source resolves on disk next to the Dockerfile. An instruction carrying `--from=<stage>` is
skipped whole (its sources read an earlier build stage, not the context). JSON-array COPY form and
glob sources are handled. A whole-context `.`/`./` source, an absolute context source, an unparseable
instruction, a missing source, or a Dockerfile with no context-referencing COPY/ADD at all falls back
to the repo-root default — so hermes-canopy's root-relative sources keep `"."` (no CANOPY-51/55
regression) while muster's sibling sources get `./deployments/backup`. Explicit overrides keep
precedence: `DOCKER_BUILD_CONTEXT` > `BUNKER_QA_DOCKER_CONTEXT` > derived > repo root.

## RED (pre-fix behavior, reproduced live before patching)

    cd /home/kara/wojons/muster && DOCKER_BUILDKIT=0 docker build -f ./deployments/backup/Dockerfile .
    → rc=1
    Step 7/21 : COPY backup-database.sh /usr/local/bin/
    COPY failed: file not found in build context or excluded by .dockerignore: stat backup-database.sh: file does not exist

Full log preserved at scratch `qa-muster-060-red-build.log` (118: Step 7/21, 119: COPY failed).

## Static rig — 10/10 PASS

The generator was rendered exactly as the unquoted `cat <<EOF` fence renders it (generation-time vars
defined benignly, `\$`/`\\` unescaped by bash), the shipped `qa_docker_build_context` was extracted
from that render (so the tested code is byte-for-byte what the battery runs), and:

- `bash -n` on bunker-qa.sh: OK · `bash -n` on the rendered generated script: OK
- muster `deployments/backup/Dockerfile` → `./deployments/backup` PASS
- muster root `./Dockerfile` → `.` PASS (no regression for root Dockerfiles)
- canopy-style fixture (Dockerfile in `deploy/`, root-relative sources) → `.` PASS
- sibling-style fixture (bare siblings + JSON-array COPY form) → `deploy` PASS
- glob-style fixture (`COPY *.sh`) → `deploy` PASS
- stage-style fixture (`--from=builder` mixed with one context COPY) → `deploy` PASS
- missing-source fixture → `.` fallback PASS
- `DOCKER_BUILD_CONTEXT=/tmp/override-wins` wins PASS · baked `QA_DOCKER_CONTEXT_DEFAULT` wins PASS
- no override → derived `./deployments/backup` PASS

## GREEN (real docker builds with the derived contexts)

- muster backup, derived `./deployments/backup` (the dogfood-log:594 command, now derived, not
  hardcoded): `DOCKER_BUILDKIT=0 docker build -f ./deployments/backup/Dockerfile ./deployments/backup`
  → rc=0, Step 7/21 COPY passed, Step 21/21 reached, `Successfully built 030c53d2ea85`
- canopy-style fixture, derived `.`: `docker build -f deploy/Dockerfile .` → rc=0,
  `Successfully built a3932ffe9c5a` (root-relative shape still green — CANOPY constraint held)
- stage-style fixture, derived `deploy`: `docker build -f deploy/Dockerfile deploy` → rc=0,
  `Successfully built 106f22302571`

Red and green muster logs fail/live at the identical line (Step 7/21), isolating the build context as
the only variable.

## Residual notes

- The cell still records builder, context size, and endpoint in its OK/FAIL detail (unchanged).
- muster's real battery normally picks the repo-root `./Dockerfile` first (find order), which keeps
  context `.` — the backup-Dockerfile shape is the regression this fix removes.
- Scratch artifacts (rig, render, build logs) live under the Hermes scratch dir and are not part of
  this repo's commit.
