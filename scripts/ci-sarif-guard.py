#!/usr/bin/env python3
"""Guard for the SARIF upload path in a GitHub Actions workflow.

Checks, by parsing the YAML with yaml.safe_load (no token matching):
  1. The security job declares a permissions block granting
     security-events: write and contents: read.
  2. No step using github/codeql-action/upload-sarif carries a truthy
     continue-on-error setting (a failed upload must fail the job).

Exit 0 only when all checks hold; otherwise print the failing clause(s)
and exit 1. Usage: ci-sarif-guard.py <workflow.yml>
       ci-sarif-guard.py --selftest
  --selftest runs the same checks against an embedded masked workflow
  (expecting failure) and an embedded fixed workflow (expecting success),
  so the RED direction is reproducible offline without a pre-fix file.
"""

import sys

import yaml

UPLOAD_ACTION_PREFIX = "github/codeql-action/upload-sarif"
REQUIRED_PERMISSIONS = {"security-events": "write", "contents": "read"}

MASKED_WORKFLOW = """\
name: masked
on: [push]
jobs:
  security:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - name: Trivy scan
        continue-on-error: true
        run: trivy fs .
      - name: upload sarif
        uses: github/codeql-action/upload-sarif@v3
        with:
          sarif_file: trivy.sarif
"""

# Second red direction: permissions are correct but the upload step is still
# masked by a truthy continue-on-error, so a failed upload would not fail the job.
MASKED_CONTINUE_WORKFLOW = """\
name: masked-continue
on: [push]
jobs:
  security:
    runs-on: ubuntu-latest
    permissions:
      contents: read
      security-events: write
    steps:
      - uses: actions/checkout@v4
      - name: Trivy scan
        continue-on-error: true
        run: trivy fs .
      - name: upload sarif
        continue-on-error: true
        uses: github/codeql-action/upload-sarif@v3
        with:
          sarif_file: trivy.sarif
"""

FIXED_WORKFLOW = """\
name: fixed
on: [push]
jobs:
  security:
    runs-on: ubuntu-latest
    permissions:
      contents: read
      security-events: write
    steps:
      - uses: actions/checkout@v4
      - name: Trivy scan
        continue-on-error: true
        run: trivy fs .
      - name: upload sarif
        uses: github/codeql-action/upload-sarif@v3
        with:
          sarif_file: trivy.sarif
"""


def job_is_security(job_id: str, job) -> bool:
    """Identify the security job by id or name."""
    if not isinstance(job, dict):
        return False
    if job_id == "security":
        return True
    name = job.get("name")
    return name is not None and "security" in str(name).lower()


def normalize_action(uses: str) -> str:
    """Strip a version ref/tag suffix (foo/bar@v3 -> foo/bar)."""
    return uses.split("@", 1)[0]


def check_document(doc) -> list:
    """Run both checks against a parsed workflow document; return failures."""
    failures = []
    if not isinstance(doc, dict) or not isinstance(doc.get("jobs"), dict):
        return ["workflow has no parseable jobs mapping"]

    jobs = doc["jobs"]

    security_jobs = [
        (job_id, job)
        for job_id, job in jobs.items()
        if job_is_security(job_id, job)
    ]
    if not security_jobs:
        failures.append("no security job found in workflow")
    elif len(security_jobs) > 1:
        failures.append(
            f"ambiguous: multiple security jobs found: {[j for j, _ in security_jobs]}"
        )
    else:
        job_id, job = security_jobs[0]
        permissions = job.get("permissions")
        if not isinstance(permissions, dict):
            failures.append(
                f"security job '{job_id}' does not declare a permissions mapping"
            )
        else:
            for scope, expected in REQUIRED_PERMISSIONS.items():
                if permissions.get(scope) != expected:
                    failures.append(
                        f"security job '{job_id}' permissions: expected "
                        f"{scope}: {expected}, got {permissions.get(scope)!r}"
                    )

    upload_steps = []
    for job_id, job in jobs.items():
        if not isinstance(job, dict):
            continue
        for step in job.get("steps") or []:
            if not isinstance(step, dict):
                continue
            uses = step.get("uses")
            if isinstance(uses, str) and normalize_action(uses) == UPLOAD_ACTION_PREFIX:
                upload_steps.append((job_id, step))

    if not upload_steps:
        failures.append(f"no step using {UPLOAD_ACTION_PREFIX} found")
    else:
        for job_id, step in upload_steps:
            coe = step.get("continue-on-error")
            if coe is not None and bool(coe):
                failures.append(
                    f"upload step in job '{job_id}' carries truthy "
                    f"continue-on-error: {coe!r}"
                )

    return failures


def selftest() -> int:
    """Prove BOTH directions in-tree: masked must fail, fixed must pass."""
    red = check_document(yaml.safe_load(MASKED_WORKFLOW))
    if not red:
        print("SELFTEST FAIL: masked workflow was not rejected", file=sys.stderr)
        return 1
    red_continue = check_document(yaml.safe_load(MASKED_CONTINUE_WORKFLOW))
    if not red_continue:
        print(
            "SELFTEST FAIL: continue-on-error-masked workflow was not rejected",
            file=sys.stderr,
        )
        return 1
    green = check_document(yaml.safe_load(FIXED_WORKFLOW))
    if green:
        print(
            f"SELFTEST FAIL: fixed workflow rejected: {green}",
            file=sys.stderr,
        )
        return 1
    print(
        "OK: selftest — masked workflow rejected, "
        "continue-on-error-masked workflow rejected, fixed workflow accepted"
    )
    return 0


def main(argv) -> int:
    if len(argv) == 2 and argv[1] == "--selftest":
        return selftest()
    if len(argv) != 2:
        print(f"usage: {argv[0]} <workflow.yml>", file=sys.stderr)
        return 2

    try:
        with open(argv[1], "r", encoding="utf-8") as fh:
            doc = yaml.safe_load(fh)
    except (OSError, yaml.YAMLError) as exc:
        print(f"FAIL: cannot parse workflow YAML: {exc}", file=sys.stderr)
        return 2

    failures = check_document(doc)
    if failures:
        for failure in failures:
            print(f"FAIL: {failure}")
        return 1

    print("OK: security job permissions grant security-events: write + contents: read; "
          "SARIF upload step has no continue-on-error")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv))
