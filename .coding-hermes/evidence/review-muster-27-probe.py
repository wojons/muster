#!/usr/bin/env python3
"""Piped-stdin MCP final-reply probe — REVIEW-MUSTER-27 evidence harness.

Harness shape (identical for both loops):
  - binary: <repo>/cmd/mcp-server built at the current tree
  - args:   -spec demo/openapi-specs/petstore.yaml -log-output /dev/null
  - stdin:  initialize (id=1), notifications/initialized (no id), tools/list (id=2)
            written back-to-back, then stdin is CLOSED IMMEDIATELY
  - stdout: read to EOF with a 5s budget; every JSON-RPC reply id is recorded

Output: one line per run, then a per-loop summary.

usage: review-muster-27-probe.py <repo> <outdir> [runs_per_loop]
"""
import json
import os
import subprocess
import sys
import time

REQS = [
    {"jsonrpc": "2.0", "id": 1, "method": "initialize",
     "params": {"protocolVersion": "2025-06-18", "capabilities": {},
                "clientInfo": {"name": "review-muster-27", "version": "0"}}},
    {"jsonrpc": "2.0", "method": "notifications/initialized"},
    {"jsonrpc": "2.0", "id": 2, "method": "tools/list"},
]
EXPECTED_IDS = [r["id"] for r in REQS if "id" in r]


def build(repo, outdir):
    binary = os.path.join(outdir, "mcp-server-review-muster-27")
    if os.path.exists(binary):
        os.unlink(binary)
    p = subprocess.run(["go", "build", "-o", binary, "./cmd/mcp-server"],
                       cwd=repo, capture_output=True, text=True)
    print("BUILD rc=%d out=%s err=%s" % (p.returncode, p.stdout.strip()[:200], p.stderr.strip()[:400]))
    if p.returncode != 0:
        sys.exit(1)
    return binary


def one_run(binary, repo):
    p = subprocess.Popen(
        [binary, "-spec", "demo/openapi-specs/petstore.yaml", "-log-output", "/dev/null"],
        cwd=repo, stdin=subprocess.PIPE, stdout=subprocess.PIPE,
        stderr=subprocess.DEVNULL, text=True, bufsize=1)
    for r in REQS:
        p.stdin.write(json.dumps(r) + "\n")
        p.stdin.flush()
    # close stdin immediately: the piped one-shot form the 22/40 rate was measured with
    try:
        p.stdin.close()
    except Exception:
        pass
    ids = []
    deadline = time.time() + 5.0
    while time.time() < deadline:
        line = p.stdout.readline()
        if not line:
            break
        line = line.strip()
        if not line:
            continue
        try:
            msg = json.loads(line)
        except Exception:
            continue
        if "id" in msg:
            ids.append(msg["id"])
    try:
        p.terminate()
    except Exception:
        pass
    try:
        p.wait(timeout=5)
    except Exception:
        pass
    return ids


def main():
    repo, outdir = sys.argv[1], sys.argv[2]
    runs = int(sys.argv[3]) if len(sys.argv) > 3 else 20
    binary = build(repo, outdir)
    for loop in (1, 2):
        complete = 0
        per_id = {i: 0 for i in EXPECTED_IDS}
        for n in range(1, runs + 1):
            ids = one_run(binary, repo)
            ok = all(i in ids for i in EXPECTED_IDS)
            if ok:
                complete += 1
            for i in EXPECTED_IDS:
                if i in ids:
                    per_id[i] += 1
            print("loop%d run=%02d ids=%s complete=%s" % (loop, n, ids, ok))
        print("LOOP%d runs=%d complete=%d/%d per_id=%s" % (loop, runs, complete, runs, json.dumps(per_id)))


if __name__ == "__main__":
    main()
