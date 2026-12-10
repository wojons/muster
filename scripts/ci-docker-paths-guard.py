#!/usr/bin/env python3
"""Guard: docker-build.yml must skip image builds on bookkeeping-only paths.

Parses .github/workflows/docker-build.yml with yaml.safe_load (never raw-text
matching) and enforces three clauses in one check:

  (a) on.push carries a paths list under which each product path TRIGGERS:
      pkg/config/loader.go, internal/builtin/audit_retention_test.go,
      cmd/daemon/main.go, go.mod, Dockerfile, .github/workflows/docker-build.yml
  (b) under that same filter each bookkeeping path SKIPS:
      .coding-hermes/board/tasks.jsonl,
      releng/release-notes-RELEASE-036-evidence.log,
      docs/LINUX-INSTALLATION-GUIDE.md
  (c) on.push still carries the v* tag trigger and an on.pull_request trigger
      still exists.

Exits 0 only when (a), (b) and (c) all hold; otherwise exits 1 naming the
clause that failed.
"""

import fnmatch
import sys

import yaml

PRODUCT_PATHS = [
    "pkg/config/loader.go",
    "internal/builtin/audit_retention_test.go",
    "cmd/daemon/main.go",
    "go.mod",
    "Dockerfile",
    ".github/workflows/docker-build.yml",
]

BOOKKEEPING_PATHS = [
    ".coding-hermes/board/tasks.jsonl",
    "releng/release-notes-RELEASE-036-evidence.log",
    "docs/LINUX-INSTALLATION-GUIDE.md",
]


def path_matches(patterns, path):
    """Mirror GitHub Actions paths-filter semantics for the cases we need.

    GitHub matches a path when any pattern matches: a literal path matches
    exactly, a glob matches per fnmatch, a directory glob (trailing /) matches
    anything beneath it.
    """
    for pattern in patterns:
        if pattern == path:
            return True
        if pattern.endswith("/"):
            if path.startswith(pattern):
                return True
            continue
        if "*" in pattern or "?" in pattern or "[" in pattern:
            if fnmatch.fnmatch(path, pattern):
                return True
            if fnmatch.fnmatch(path + "/", pattern + "/*"):
                return True
    return False


def main(argv):
    if len(argv) != 2:
        print("usage: ci-docker-paths-guard.py <docker-build.yml>", file=sys.stderr)
        return 2

    try:
        doc = yaml.safe_load(open(argv[1]))
    except (OSError, yaml.YAMLError) as exc:
        print(f"FAIL: cannot parse {argv[1]} with yaml.safe_load: {exc}", file=sys.stderr)
        return 1

    on = doc.get("on") or doc.get(True)  # YAML 1.1 parses bare `on` as True
    if not isinstance(on, dict):
        print("FAIL clause (c): no usable on: trigger block found", file=sys.stderr)
        return 1

    push = on.get("push") or {}
    if not isinstance(push, dict):
        print("FAIL clause (a): on.push is missing", file=sys.stderr)
        return 1

    # --- Clause (a): paths filter exists and every product path triggers.
    paths = push.get("paths")
    if not isinstance(paths, list) or not paths:
        print(
            "FAIL clause (a): on.push is missing a paths filter; "
            "bookkeeping-only commits would still start an image build",
            file=sys.stderr,
        )
        return 1
    for prod in PRODUCT_PATHS:
        if not path_matches(paths, prod):
            print(
                f"FAIL clause (a): product path {prod} does not trigger under "
                f"on.push.paths {paths}",
                file=sys.stderr,
            )
            return 1

    # --- Clause (b): every bookkeeping path skips under the same filter.
    for book in BOOKKEEPING_PATHS:
        if path_matches(paths, book):
            print(
                f"FAIL clause (b): bookkeeping path {book} still triggers a "
                f"build under on.push.paths {paths}",
                file=sys.stderr,
            )
            return 1

    # --- Clause (c): v* tag trigger and pull_request trigger remain.
    tags = push.get("tags")
    if not isinstance(tags, list) or "v*" not in tags:
        print(
            "FAIL clause (c): on.push no longer carries the v* tag trigger",
            file=sys.stderr,
        )
        return 1
    if "pull_request" not in on:
        print(
            "FAIL clause (c): on.pull_request trigger is missing", file=sys.stderr
        )
        return 1

    print(
        "OK: docker-build.yml paths filter triggers all product paths, skips "
        "bookkeeping paths, and keeps the v* tag and pull_request triggers"
    )
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
