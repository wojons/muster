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


def check_file(path):
    """Run all clauses against a workflow file; return (exit_code, message)."""
    try:
        doc = yaml.safe_load(open(path))
    except (OSError, yaml.YAMLError) as exc:
        return 1, f"FAIL: cannot parse {path} with yaml.safe_load: {exc}"

    on = doc.get("on") or doc.get(True)  # YAML 1.1 parses bare `on` as True
    if not isinstance(on, dict):
        return 1, "FAIL clause (c): no usable on: trigger block found"

    push = on.get("push") or {}
    if not isinstance(push, dict):
        return 1, "FAIL clause (a): on.push is missing"

    # --- Clause (a): paths filter exists and every product path triggers.
    paths = push.get("paths")
    if not isinstance(paths, list) or not paths:
        return 1, (
            "FAIL clause (a): on.push is missing a paths filter; "
            "bookkeeping-only commits would still start an image build"
        )
    for prod in PRODUCT_PATHS:
        if not path_matches(paths, prod):
            return 1, (
                f"FAIL clause (a): product path {prod} does not trigger under "
                f"on.push.paths {paths}"
            )

    # --- Clause (b): every bookkeeping path skips under the same filter.
    for book in BOOKKEEPING_PATHS:
        if path_matches(paths, book):
            return 1, (
                f"FAIL clause (b): bookkeeping path {book} still triggers a "
                f"build under on.push.paths {paths}"
            )

    # --- Clause (c): v* tag trigger and pull_request trigger remain.
    tags = push.get("tags")
    if not isinstance(tags, list) or "v*" not in tags:
        return 1, "FAIL clause (c): on.push no longer carries the v* tag trigger"
    if "pull_request" not in on:
        return 1, "FAIL clause (c): on.pull_request trigger is missing"

    return 0, (
        "OK: docker-build.yml paths filter triggers all product paths, skips "
        "bookkeeping paths, and keeps the v* tag and pull_request triggers"
    )


def selftest():
    """Prove BOTH directions in-tree: each fixture must fail, the live
    workflow must pass. Fixtures and live file resolve from the repo root."""
    import os

    root = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
    fixtures = [
        "scripts/testdata/ci/docker-build-no-paths.yml",
        "scripts/testdata/ci/docker-build-no-bookkeeping-exclude.yml",
        "scripts/testdata/ci/docker-build-no-tags.yml",
    ]
    for fixture in fixtures:
        rc, msg = check_file(os.path.join(root, fixture))
        if rc == 0:
            print(f"SELFTEST FAIL: fixture {fixture} was accepted", file=sys.stderr)
            return 1
    rc, msg = check_file(os.path.join(root, ".github/workflows/docker-build.yml"))
    if rc != 0:
        print(
            f"SELFTEST FAIL: live workflow rejected: {msg}",
            file=sys.stderr,
        )
        return 1
    print(
        "OK: selftest — all three red fixtures rejected, live workflow accepted"
    )
    return 0


def main(argv):
    if len(argv) == 2 and argv[1] == "--selftest":
        return selftest()
    if len(argv) != 2:
        print("usage: ci-docker-paths-guard.py <docker-build.yml>", file=sys.stderr)
        return 2

    rc, message = check_file(argv[1])
    print(message, file=sys.stderr if rc != 0 else sys.stdout)
    return rc


if __name__ == "__main__":
    sys.exit(main(sys.argv))
