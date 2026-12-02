# REVIEW-MUSTER-27 — closeout: piped-stdin final-reply drop does not reproduce

Graded tree: `01b759a050026ab9e46c3d1bff8f2ff0d09c210c` (main, 2026-12-02)
Toolchain: go1.26.5 linux/amd64
Tick: muster-foreman-2026-12-02-06-43-37

## What the row claimed

REVIEW-MUSTER-13 measured 22/40 piped runs missing the reply to the final request
(2026-11-03). REVIEW-MUSTER-27 asks for the exact failing harness to be recorded and
the rate to reproduce at `519901ec`; if it does not reproduce, the row is to be narrowed
to the observed transport behavior and closed.

## Harness that was actually recorded and run

The morning 22/40 harness was never captured in the evidence set. The only recorded
harness is the re-test pair in `~/project-reviews/reviews/muster/evidence/2026-11-03-r2/`
(`mcp_probe.py`, `mcp_drive.py`). This closeout re-ran that shape, and ships the exact
script it ran beside this file (`review-muster-27-probe.py`):

- binary: `go build -o <out> ./cmd/mcp-server` at the graded tree
- args: `-spec demo/openapi-specs/petstore.yaml -log-output /dev/null`
- stdin: `initialize` (id=1), `notifications/initialized` (no id), `tools/list` (id=2),
  written back-to-back, then **stdin is closed immediately**
- stdout: read to EOF on a 5 s budget; every JSON-RPC reply id recorded in arrival order
- two loops of 20 runs each (40 runs total)

## Results

| Where | Runs | Complete runs (both ids answered) | Drops |
|---|---|---|---|
| `519901ec` (2026-11-03 r2 evidence) | 20 piped + 3 held-open | 20/20 piped, 3/3 held-open | 0 |
| `01b759a0` (this tick, loop 1) | 20 | 20/20, per-id 1:20 2:20 | 0 |
| `01b759a0` (this tick, loop 2) | 20 | 20/20, per-id 1:20 2:20 | 0 |

The 22/40 rate does not reproduce at either tree. No `id=2` reply was ever missing.

## Narrowed finding — the observed transport behavior

Replies are all delivered, but **arrival order is not guaranteed**: 31 of the 40 runs on
this tree emitted `tools/list` (id=2) before `initialize` (id=1). JSON-RPC permits
out-of-order responses when requests are handled concurrently, but a client that pairs
responses positionally, or that treats the first line on stdout as the `initialize`
result, will observe a "missing final reply" while both replies are on the wire. That is
the only transport-level hazard this row can still evidence, and it is a client-side
contract issue, not a server drop.

## Defect class is covered on the current tree

- `f0b97c6c` "fix(mcp): flush final stdio reply before EOF shutdown" (merged `09bcdab8`)
  makes `Server.Run` release the final reply before EOF shutdown.
- Regression tests at the graded tree: `TestServer_Run_EOFWaitsForFinalResponse` and
  `TestServer_Run_PartialResponseDrainDoesNotWedgeShutdown` (`pkg/mcp/server_test.go`).

## Gates run at the graded tree

| Gate | Result |
|---|---|
| `go test ./pkg/mcp/ -run TestServer_Run_EOFWaitsForFinalResponse -count=1 -v` | PASS (`ok github.com/wojons/muster/pkg/mcp 0.035s`) |
| `go test ./pkg/mcp/ -count=1` | ok 4.129s, rc=0 |
| `go test ./test/e2e/... -count=1` (this row's Verify arm) | ok 32.992s, rc=0 |

## Disposition

Close as narrowed. No regression test ships from this row: its harness does not fail on
the current tree, which is the row's own stated condition for shipping one. The residual
client-contract note (out-of-order replies) is recorded here and in the row note rather
than filed as a new row, because the server is JSON-RPC conformant and the failing client
harness remains unidentified.
