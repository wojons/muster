# OPS-MUSTER-001 — refire evidence, tick muster-ops-2026-11-30-04-28-59

Measured on the control host (master001) at 2026-11-30T04:47Z.
Canonical root: /home/kara/wojons/muster (muster-foreman registration).
Published tip at measurement: d8f629dc7ec4e7300285ac7f1633ca6ee0d6125b (HEAD == origin/main, 0 behind).

## Arm 1 (landed, must stay green) — PASS

$ grep -nE '^\s*(ports|expose):' deployments/docker-compose.security.yml
(no output; rc=1 — no published/exposed TCP port declared)
$ git log --oneline -1 -- deployments/docker-compose.security.yml
e0f4d27e ops: drop dead 8080 publish from hardened compose; file OPS-MUSTER-001
(file unchanged since the Arm-1 landing)
$ bash scripts/validate-compose.sh; echo rc=$?
PASS  deployments/docker-compose.security.yml
PASS  deployments/logging/elk/docker-compose.yml
PASS  deployments/logging/loki/docker-compose.yml
PASS  deployments/monitoring/docker-compose.yml
PASS  docker-compose.yml
all 5 compose file(s) valid
rc=0

## Arm 2 (owner-gated; orphan-reap premise refuted, corrected this fire)

The five containers named in the stored blocked_reason
(musterops24-muster-1, musterops24-muster-init-1, muster-r2-seccomp-muster-1,
muster-r2-seccomp-muster-init-1, musterqa24-muster-init-1) are gone:

$ docker ps -a --format '{{.Names}}' | grep -E 'musterops24|muster-r2-seccomp|musterqa24' || echo NONE
NONE of the five reap-named containers exist

$ docker ps -a --filter name=muster --format '{{.Names}}\t{{.Status}}\t{{.Ports}}'
musterops-regen-muster-1	Up 7 days (healthy)	8080/tcp
musterops-regen-muster-init-1	Up 7 days

$ docker compose -p musterops-regen -f deployments/docker-compose.security.yml ps
NAME                            IMAGE            STATUS                PORTS
musterops-regen-muster-1        muster:latest    Up 7 days (healthy)   8080/tcp
musterops-regen-muster-init-1   busybox:latest   Up 7 days

Regeneration from the retained muster:latest image is itself proof: this stack was
created from deployments/docker-compose.security.yml on 2026-11-22T19:39:41Z and has
stayed healthy 7 days with no host publish.

$ docker exec musterops-regen-muster-1 /usr/local/bin/openapi-daemon status --socket-path /tmp/muster.sock; echo rc=$?
Daemon Status:
  Running:     true
  PID:         7
  Start time:  2026-11-22 19:39:40
  Socket:      /tmp/muster.sock
  Version:     snap-aca03c0a (aca03c0a)
rc=0

$ ss -ltn | grep -E ':(8080|18080)\b'
LISTEN 0 4096 0.0.0.0:8080 0.0.0.0:*
LISTEN 0 4096 [::]:8080 [::]:*
$ docker ps --format '{{.Names}}\t{{.Ports}}' | grep -E '8080|18080'
musterops-regen-muster-1	8080/tcp
vm-qa-searxng	0.0.0.0:8080->8080/tcp, [::]:8080->8080/tcp
(host 8080 belongs to foreign vm-qa-searxng; no 18080 listener; muster holds no host port)

$ docker compose -f deployments/docker-compose.security.yml ps
NAME IMAGE COMMAND SERVICE CREATED STATUS PORTS
(no current default-project stack)

Arm 2's literal acceptance ("docker ps -a --filter name=muster returns nothing") is
still UNMET only because the retained regeneration-proof stack exists. Prior fires
decided not to tear it down without an explicit owner-scoped decision; this fire
does not change that disposition.

## Arm 3 (policy) — PASS

No `ports:`/`expose:` line in deployments/docker-compose.security.yml (grep above,
rc=1); the regen container shows "8080/tcp" (image EXPOSE) and no host publish.

## Gate ownership (inherited close route retired)

$ gitreins task get OPS-MUSTER-001; echo rc=$?
Run `gitreins task list` to see known task ids.
Task not found: OPS-MUSTER-001
rc=1
$ grep -n 'OPS-MUSTER' .gitreins/tasks.yaml | wc -l
0

The row is board-only. No judged run can exist for it (and a diff-mode judge on a
clean tree grades nothing for host-state arms). The 11-22 "TR-251 judged run" route
is a stale premise, already retired by the 11-25 fire; re-confirmed here.

## Row correction made this fire

blocked_reason replaced (it named `docker rm -f` of five absent containers). True
remaining blocker: the retained musterops-regen regeneration-proof stack keeps
Arm 2's literal acceptance unmet; owner decision required:

  docker compose -p musterops-regen -f deployments/docker-compose.security.yml down
  (no -v: image muster:latest and volumes retained; one `up -d` re-creates)

blocked_on left as OWNER-DOCKER-REAP (owner escalation key, now narrowed to the
single non-destructive teardown above). No container was removed, no stack was
restarted or brought down; no foreign service was touched.

## In-flight contention

5 gitreins judge processes live on THIS HOST (warpfs, hermes-canopy x2,
chimera-v2, coding-hermes-boardctl), load average 24.38; none in this checkout.
Irrelevant to this row: its arms are host state and no judge is required.
