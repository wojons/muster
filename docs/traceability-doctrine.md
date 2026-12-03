# Traceability doctrine

Every closed board row in this repository is expected to carry a `ch:trace`
marker: one machine-readable line that says what the row changed, what witnessed
it, and where the evidence lives. The marker exists so a reader can move from a
board claim to an artifact without asking the agent that wrote it.

This contract is derived from the markers already on
`.coding-hermes/board/tasks.jsonl` (census at 2026-12-03: 73 markers across 71
rows). It does not invent new fields; it fixes the meaning and the minimum shape
of the eleven fields the corpus already uses, so
`~/.hermes/scripts/trace_marker_check.py <repo>` can enforce them.

## Shape

One physical line, colons and spaces as shown:

```
ch:trace row=<id> spec=<ref> wave=<id> test=<selector> doc=<path> prompt=<ref> evidence=<artifact> witness=<what-proves-it> verdict=<run> commit=<sha> memory=<key>
```

Fields are `key=value`, separated by single spaces, values carry no spaces. A
value that has nothing to say is written `none:<reason>` — never left empty and
never pointed at another row, verdict or marker.

## Fields

| Field | Cardinality | Meaning |
|-------|-------------|---------|
| `row` | **mandatory** | Board row id, character-for-character. Present in 73/73 markers. |
| `evidence` | **mandatory** | Repo-relative path to the artifact that was actually read (transcript, evidence log, run dir), or a machine locator (`gh:`, `live:`, `ledger:`, `http:`), or `none:<reason>`. Present in 69/73. |
| `witness` | **mandatory** | The thing that makes the claim true: `doc-claim-verified-against-built-binary`, a test selector, a probe transcript. Or `none:<reason>` when the claim cannot be witnessed. Present in 67/73. |
| `verdict` | **mandatory** | The GitReins run id / verdict that graded the change, or `none:<reason>` while the row is not yet judged. Present in 64/73. |
| `commit` | **mandatory** | Full SHA that landed the change, or `none:<reason>` for a pre-merge cite. Present in 64/73. |
| `spec` | recommended | The design authority the change serves: `docs/<page>#<anchor>`, a `specs/*.md` contract id, or `none:<reason>`. Present in 60/73. |
| `wave` | recommended | The wave manifest id (`.coding-hermes/waves/<id>.json`) the row ran under, or `none:<reason>`. Present in 58/73. |
| `test` | recommended | The executable check that would fail if the claim were false — a `go test` selector, a probe name, a grep recipe. Present in 61/73. |
| `doc` | recommended | The page whose text the row changes, or `none:<reason>` for a code-only row. Present in 57/73. |
| `memory` | optional | DuckBrain key that records the decision, or `none:<reason>`. Present in 54/73. |
| `prompt` | optional | The lane prompt / scheduler tick that produced the row, or `none:<reason>`. Present in 42/73. |

The five mandatory fields are the ones the corpus carries on at least 87% of its
markers; the recommended four are carried on 78–84%; `memory` and `prompt` are
carried when the row actually produced a record or a filing lane and are
`none:`-filled otherwise.

## Hard rules

1. **R1 — `row=` is mandatory and exact.** A marker without `row=` is not a
   marker; a marker whose `row=` names a row that does not exist on the board is
   a finding.
2. **R2 — evidence must be an artifact, not a reference.** `evidence=` resolves
   to a repo-relative path that exists at the cited commit, or to a machine
   locator with a scheme (`gh:`, `live:`, `ledger:`, `http:`), or is
   `none:<reason>`. Naming another row, another verdict, or another marker is
   closure by reference and is not evidence.
3. **R3 — witness must be named.** `witness=none:<reason>` is honest and
   allowed; `witness` absent while the row claims a verdict is not.
4. **R4 — no closure by reference.** A row may cite an artifact it produced or
   observed. It may not cite a claim, a summary, or a sibling row as the proof
   of its own acceptance.
5. **R5 — a claimed verdict is bound to a commit.** If `verdict=` is anything
   but `none:<reason>`, `commit=` must be a hex SHA (7–64 chars) that the
   verdict graded, or an explicit `none:<reason>` on a pre-merge cite. A
   verdict that names no tree proves nothing.
6. **R6 — the commit must be reachable from the published tip.** A verdict
   bound to a SHA that is not an ancestor of `origin/main` is worker evidence,
   not closeout evidence; rebase, re-judge and cite the integrated SHA.

## Enforcement

```
python3 ~/.hermes/scripts/trace_marker_check.py /home/kara/wojons/muster
```

Exit 0 = clean, 1 = violations (quoted with row id and line), 2 = nothing to
check (no board or no doctrine), 3 = usage error. Historical rows are not
rewritten to satisfy the checker; a violation on an older row is reported and
repaired by the lane that owns that row.
