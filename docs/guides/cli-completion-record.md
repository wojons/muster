# CLI Completion Record (openapi-cli)

**Audience:** operators running `openapi-cli` on hosts scraped by
[node_exporter's textfile collector](https://github.com/prometheus/node_exporter#textfile-collector).
This documents the shipped behavior; the record is **opt-in** since DF-066
(commit `b0703186`), and invocations are serialized per-file since DF-064.

## What it records

Every `openapi-cli` invocation — successful or not — folds one sample into two
metric families, then publishes the accumulated record atomically to the
configured Prometheus textfile at process exit (no scrape endpoint: the
short-lived CLI cannot be scraped live):

| Metric | Type | Labels |
|---|---|---|
| `muster_cli_invocations_total` | counter | `command`, `status` |
| `muster_cli_duration_seconds` | histogram | `command`, `status` |

- `command`: the subcommand path that `openapi-cli --help` prints (a closed
  set resolved through the command tree — never the raw argv tail). An
  invocation that resolved no subcommand (`--help`, an unknown command) is
  labeled with the root command name, `openapi-cli`.
- `status`: `success` (exit 0) or `error` (non-zero exit).
- `muster_cli_duration_seconds` observed buckets run from `0.005` to `600`
  seconds (`0.005 0.01 0.025 0.05 0.1 0.25 0.5 1 2.5 5 10 30 120 600`, plus
  the implicit `+Inf`).

## Enabling it (opt-in)

The record publishes **nothing** unless you configure a textfile path. Set
exactly one of:

| Env var | Meaning |
|---|---|
| `MUSTER_CLI_METRICS_PATH` | **Exact file path** of the completion record, e.g. `/var/lib/node_exporter/textfile/muster_cli.prom`. Takes precedence when both are set. |
| `MUSTER_TEXTFILE_DIR` | **Shared collector directory**; the CLI appends its own file name, producing `<dir>/muster_cli.prom`. |

Precedence: `MUSTER_CLI_METRICS_PATH` (exact path) wins over
`MUSTER_TEXTFILE_DIR`. With both unset, no collector is configured and the
publish is skipped entirely: the command touches no filesystem, creates no
directory or lock sidecar, and prints no warning. A stock host gets zero
overhead from the record.

**No built-in default path.** Since DF-066 the CLI record no longer falls back
to `/var/lib/node_exporter/textfile` (the old default silently created that
directory as root and warned on every non-root invocation). If you previously
relied on that default, opt in explicitly:

```bash
export MUSTER_TEXTFILE_DIR=/var/lib/node_exporter/textfile
```

then run any command, e.g. `openapi-cli version`, and the file appears. The MCP
server's record (`muster_mcp.prom`) still uses
`/var/lib/node_exporter/textfile` as its default; only the CLI record became
opt-in. Enabling via `MUSTER_TEXTFILE_DIR` also points the CLI at the same
shared collector directory as the MCP record — the two binaries write
different file names into one directory, which is the normal node_exporter
layout.

For completeness, the record write honors `MUSTER_TEXTFILE_MODE`, an octal
override of the published file's permission bits (see below).

## File permissions (DF-065)

The published record has mode **0644** by default. node_exporter typically
runs as a different uid than the users invoking `openapi-cli`, and a `0600`
record is silently invisible to it. The atomic write
(temp file + rename) upgrades any older `0600` record on the next publish.
Operators who must restrict readability set `MUSTER_TEXTFILE_MODE` to an octal
mode string (e.g. `0640` for group-only readability). An unset or unparsable
value falls back to `0644` — the safe failure direction is readable, not
invisible.

## Accumulation and concurrency

**One file accumulates every invocation of every user sharing the path.** Each
invocation reads the previous record, folds its own sample in, and republishes
the sum; nothing is reset between runs. Consequences:

- All users invoking the CLI with the same `MUSTER_TEXTFILE_DIR` (or the same
  `MUSTER_CLI_METRICS_PATH`) count into one record. Users who do not share the
  path count into separate files.
- Deleting the file resets all counters to zero on the next invocation.
- The read-merge-rename cycle is serialized across processes by an advisory
  `flock` on a `.lock` sidecar next to the record (`muster_cli.prom.lock`). On
  platforms with advisory locking (unix), N parallel invocations record
  exactly N — parallel invocations do **not** lose counts on unix. On targets
  without `flock` (Windows) the lock is a no-op and the record keeps its
  last-writer-wins behavior, so heavily parallel invocations there can still
  under-count. A lock failure (or a no-op platform) warns at most once on
  stderr and never changes the command's exit code.

A failed record write is only a stderr warning; observability never affects
the command's own result.

## Scrape

Point node_exporter's textfile collector at the directory and read both
families from the node_exporter `/metrics` endpoint:

```bash
openapi-cli --help          # list the closed `command` label set
openapi-cli version         # one recorded sample (with MUSTER_TEXTFILE_DIR set)
```

## Accuracy caveat

Current status, verified against the shipped code this cycle:

- **DF-064 (parallel-invocation count loss): landed.** The advisory lock and
  read-merge-rename serialization exist in `internal/monitoring/filelock.go`
  and `recordCLICompletion` (cmd/openapi-cli/main.go). Counts are exact under
  concurrent invocations on unix; only non-`flock` targets retain the old
  last-writer-wins under-count.
- **DF-066 (opt-in default): landed** (commit `b0703186`). The record is
  opt-in; earlier documentation that described default-on recording is stale.

## Known gaps

- **Per-invocation overhead:** measured evidence lives in the repository at
  [`.coding-hermes/dogfood-evidence/2026-11-27-t20261127/perf.txt`](../../.coding-hermes/dogfood-evidence/2026-11-27-t20261127/perf.txt)
  (tracked at HEAD, 1,929 bytes / 34 lines). That file records 30-rep medians on a
  host at load average 24.8, so its absolutes are **upper bounds** and the deltas
  are the signal (binary: `make build` at `8577f120`):

  | Arm (`openapi-cli version`) | Median wall |
  |---|---|
  | metrics path unwritable (`/proc/nope/x.prom`) | 26.9 ms |
  | record on local disk, 1.7 KB | 36.2 ms |
  | record on tmpfs (`/dev/shm/mcli.prom`) | 32.7 ms |
  | record 55 KB (real, accumulated) | 46.7 ms |

  A real command with network (`list-projects` against a local Flask server) measured
  41.7 ms with the metrics path unwritable and 63.8 ms with the 55 KB record.

  The row's original citation (~9 ms per invocation, ~20 ms with a 55 KB record) is
  **not** what perf.txt measured: the file reports arm medians of 26.9-46.7 ms and
  deltas of roughly +9 ms for a 1.7 KB record and +20 ms for the accumulated 55 KB
  record against the unwritable-path baseline. Treat the per-invocation figures as
  the deltas above, not as absolute costs.
