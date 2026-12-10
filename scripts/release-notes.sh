#!/usr/bin/env bash
# Deterministic release-notes renderer.
#
# Usage: scripts/release-notes.sh [RANGE]
#   RANGE defaults to v0.2.0..HEAD; accepts any git range (A..B) or a single
#   ref (renders notes for all history reachable from it).
#
# Output: a markdown release body on stdout. Deterministic — no timestamps,
# no locale-dependent ordering (LC_ALL=C), stable classification.
#
# FAIL-CLOSED: exits nonzero and writes NOTHING to stdout when the range is
# invalid, contains no non-merge commits, or the rendered notes would be
# empty / placeholder-only (no feat and no fix commits to report). It also
# exits nonzero when the Known-issues findings source is missing or carries
# no measured entries: an unmeasured "no known issues" claim must never be
# printed (RELEASE-042). The findings source is a small TSV the release
# driver maintains from the board's open findings:
#   scripts/release-notes-known-issues.tsv  (id <TAB> impact <TAB> workaround)
# Override its location for testing with RELEASE_NOTES_FINDINGS=<path>.
set -euo pipefail
export LC_ALL=C

RANGE=${1:-v0.2.0..HEAD}

# Known-issues findings source: default lives next to this script so the
# renderer works from any working directory.
SCRIPT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
FINDINGS=${RELEASE_NOTES_FINDINGS:-$SCRIPT_DIR/release-notes-known-issues.tsv}
export FINDINGS

# Hard validation: git log must resolve the range.
git log --no-merges --format='%h' -1 "$RANGE" >/dev/null || {
    echo "release-notes: invalid or empty commit range '$RANGE'" >&2
    exit 2
}

# Right-hand ref for the install URLs: a version tag if the range ends at one,
# otherwise the resolved short sha of the tip.
TO_REF=${RANGE##*..}
TO_SHA=$(git rev-parse --short "$TO_REF")
TO_COMMIT=$(git rev-parse --verify "$TO_REF^{commit}")
if [[ "$TO_REF" == v* ]] && git show-ref --tags --dereference | awk '{print $1}' | grep -qx "$TO_COMMIT"; then
    TO_LABEL=$TO_REF
else
    TO_LABEL=$TO_SHA
fi

# Parse + classify + render in one deterministic python pass.
RENDERED=$(RANGE="$RANGE" TO_LABEL="$TO_LABEL" python3 - <<'PYEOF'
import os
import re
import subprocess
import sys

rng = os.environ["RANGE"]
to_label = os.environ["TO_LABEL"]
findings_path = os.environ["FINDINGS"]

raw = subprocess.run(
    ["git", "log", "--no-merges", "--format=%h%x09%s%x09%b%x1e", rng],
    capture_output=True, text=True, check=True).stdout

TYPE_RE = re.compile(r"^([A-Za-z]+)(\([^)]*\))?!?:\s*(.*)$")
# Conventional Commits footer: a LINE starting with the literal uppercase
# token "BREAKING CHANGE:" or "BREAKING-CHANGE:". Prose that merely MENTIONS
# breaking changes (e.g. 46986cc1's section list "(Highlights/Fixes/Breaking
# changes/Other)") must not classify a commit as breaking — the substring
# + IGNORECASE matcher filed that false positive into v0.3.0 candidate notes
# (RELEASE-036).
BREAKING_BODY_RE = re.compile(r"(?m)^BREAKING[ -]CHANGE:")

feat, fix, breaking, other = [], [], [], []
for entry in raw.split("\x1e"):
    entry = entry.strip("\n")
    if not entry.strip():
        continue
    lines = entry.split("\n", 1)
    hdr = lines[0]
    body = lines[1] if len(lines) > 1 else ""
    # %b starts on the SAME line as %s: hdr is "<sha>\t<subject>\t<body line 1>".
    parts = hdr.split("\t", 2)
    sha, subject = parts[0], parts[1]
    if len(parts) > 2:
        body = parts[2] + "\n" + body
    m = TYPE_RE.match(subject)
    kind = m.group(1).lower() if m else None
    if kind is None:
        # Colon-less subjects: accept a bare leading fix/feat word (e.g.
        # "Fix config watcher shutdown determinism") so real fixes are not
        # silently filed under Other.
        if re.match(r"^[Ff]ix\b", subject):
            kind = "fix"
        elif re.match(r"^[Ff]eat\b", subject):
            kind = "feat"
    is_breaking = (m is not None and "!:" in subject) or bool(BREAKING_BODY_RE.search(body))
    if kind == "feat":
        feat.append((sha, subject))
    elif kind == "fix":
        fix.append((sha, subject))
    else:
        other.append((sha, subject))
    if is_breaking:
        breaking.append((sha, subject))

# Known-issues findings source (RELEASE-042): TSV lines `id <TAB> impact
# <TAB> workaround`; blank lines and `#` comments are ignored. An optional
# `JUSTIFIED-EMPTY: <measurement>` line records the measured justification
# for an empty issues list — it is rendered as a cited empty section. A
# source that is missing, unreadable, or yields neither entries nor a
# justified-empty citation fails closed (exit 6): the renderer must never
# print an unmeasured "none known" claim.
issues = []
justified_empty = ""
try:
    with open(findings_path, encoding="utf-8") as fh:
        for line in fh:
            line = line.rstrip("\n")
            if not line.strip() or line.startswith("#"):
                continue
            if line.startswith("JUSTIFIED-EMPTY:"):
                justified_empty = line[len("JUSTIFIED-EMPTY:"):].strip()
                continue
            parts = line.split("\t")
            if len(parts) != 3 or not all(p.strip() for p in parts):
                sys.stderr.write(
                    "release-notes: malformed findings line in %s: %r\n"
                    % (findings_path, line))
                sys.exit(7)
            issues.append(tuple(p.strip() for p in parts))
except OSError as exc:
    sys.stderr.write(
        "release-notes: findings source %s unavailable (%s) — refusing to "
        "print an unmeasured no-issues claim\n" % (findings_path, exc))
    sys.exit(6)
if not issues and not justified_empty:
    sys.stderr.write(
        "release-notes: findings source %s carries no measured entries — "
        "refusing to print an unmeasured no-issues claim\n" % findings_path)
    sys.exit(6)

out = []
out.append("# Release notes — %s" % rng)
out.append("")
out.append("Census: %d non-merge commits (feat=%d, fix=%d, other=%d)." %
           (len(feat) + len(fix) + len(other), len(feat), len(fix), len(other)))
out.append("")

out.append("## Known issues")
out.append("")
if issues:
    for issue_id, impact, workaround in issues:
        out.append("- %s: %s" % (issue_id, impact))
        out.append("  Workaround: %s" % workaround)
else:
    # justified_empty is non-empty here; the empty case already exited 6.
    out.append("None measured in this range. Measurement justifying the "
               "empty list: %s" % justified_empty)
out.append("")

out.append("## Highlights")
out.append("")
if feat:
    for sha, subject in feat:
        out.append("- %s %s" % (sha, subject))
else:
    out.append("No feature-level commits in this range.")
out.append("")

out.append("## Fixes")
out.append("")
for sha, subject in fix:
    out.append("- %s %s" % (sha, subject))
out.append("")

out.append("## Breaking changes")
out.append("")
if breaking:
    for sha, subject in breaking:
        out.append("- %s %s" % (sha, subject))
else:
    out.append("None found in this range.")
out.append("")

out.append("## Other changes")
out.append("")
out.append("%d other non-merge commits (chore, docs, test, ci, board, qa, ops, "
           "evidence, demo and ticket-tagged subjects). Full list: "
           "`git log --oneline %s`." % (len(other), rng))
out.append("")

out.append("## Install")
out.append("")
out.append("- Scripted: `scripts/install.sh` from this repository downloads the")
out.append("  release archive for the detected platform from the GitHub release")
out.append("  (set `VERSION=%s` to pin; default `latest`)." % to_label)
out.append("- Direct, version-pinned:")
out.append("  `https://github.com/wojons/muster/releases/download/%s/muster-%s-<os>-<arch>.tar.gz`" % (to_label, to_label))
out.append("  (`.zip` on Windows) plus `checksums.txt`; verify with")
out.append("  `sha256sum -c checksums.txt`.")
out.append("- Build from source per README.md (Go 1.26.11+, `make build`).")
out.append("")

text = "\n".join(out)

# Fail-closed validation: reject empty or placeholder-only bodies.
if not text.strip():
    sys.exit(4)
if not feat and not fix:
    sys.exit(5)
if not [l for l in out if re.match(r"^- [0-9a-f]{7,} ", l)]:
    sys.exit(4)

sys.stdout.write(text)
PYEOF
) || {
    rc=$?
    echo "release-notes: fail-closed validation refused (exit $rc) — no output written" >&2
    exit "$rc"
}

# Only print (→ the caller's output file) after validation passed.
printf '%s\n' "$RENDERED"
