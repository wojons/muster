#!/usr/bin/env python3
"""Check libseccomp provisioning sites and their effective runner pins."""

import re
import sys
from pathlib import Path

import yaml

ROOT = Path(__file__).resolve().parent.parent
EXPECTED_SITES = {"Build": 4, "Cross-Platform Tests": 3}
MATRIX_EXPRESSION = re.compile(r"^\$\{\{\s*matrix\.(os|platform\.os)\s*\}\}$")


def runner_values(job):
    """Resolve supported runner expressions, including matrix include entries."""
    value = job.get("runs-on")
    if not isinstance(value, str):
        raise ValueError(f"unsupported runs-on {value!r}")
    match = MATRIX_EXPRESSION.fullmatch(value.strip())
    if not match:
        if "${{" in value:
            raise ValueError(f"unsupported runs-on expression {value!r}")
        return [value]
    strategy = job.get("strategy")
    matrix = strategy.get("matrix") if isinstance(strategy, dict) else None
    if not isinstance(matrix, dict):
        raise ValueError("missing matrix for runs-on")
    key = match.group(1)
    entries = matrix.get(key.split(".")[0])
    if not isinstance(entries, list) or not entries:
        raise ValueError(f"missing matrix values for {key}")
    if key == "platform.os":
        values = [entry.get("os") if isinstance(entry, dict) else None for entry in entries]
    else:
        values = list(entries)
    includes = matrix.get("include", [])
    if not isinstance(includes, list):
        raise ValueError("invalid matrix include")
    for entry in includes:
        if not isinstance(entry, dict):
            raise ValueError("invalid matrix include entry")
        if key == "os" and "os" in entry:
            values.append(entry["os"])
        elif key == "platform.os" and "platform" in entry:
            platform = entry["platform"]
            values.append(platform.get("os") if isinstance(platform, dict) else None)
    if any(not isinstance(item, str) or "${{" in item for item in values):
        raise ValueError(f"invalid or unresolved matrix runner values {values!r}")
    return values


def check_file(path):
    """Return a status and explanation for one parsed workflow."""
    try:
        with open(path, encoding="utf-8") as stream:
            doc = yaml.safe_load(stream)
    except (OSError, yaml.YAMLError) as exc:
        return 1, f"FAIL parse clause: {path}: {exc}"
    if not isinstance(doc, dict) or doc.get("name") not in EXPECTED_SITES:
        return 1, f"FAIL site count clause: {path}: unknown workflow identity"
    jobs = doc.get("jobs")
    if not isinstance(jobs, dict):
        return 1, f"FAIL site count clause: {path}: missing jobs"
    errors = []
    sites = 0
    for job_name, job in jobs.items():
        if not isinstance(job, dict) or not isinstance(job.get("steps", []), list):
            errors.append(f"FAIL jobs clause: {path}: job {job_name} is malformed")
            continue
        steps = job.get("steps", [])
        count = sum(
            1 for step in steps if isinstance(step, dict)
            and any(isinstance(step.get(field), str) and "libseccomp" in step[field].lower()
                    for field in ("run", "shell"))
        )
        sites += count
        if not count:
            continue
        try:
            values = runner_values(job)
        except ValueError as exc:
            errors.append(f"FAIL runner resolution clause: {path}: job {job_name}: {exc}")
            continue
        for value in values:
            if value.lower().startswith("ubuntu") and value != "ubuntu-24.04":
                errors.append(f"FAIL runner pin clause: {path}: job {job_name}: offending value {value}")
    expected = EXPECTED_SITES[doc["name"]]
    if sites != expected:
        errors.append(f"FAIL site count clause: {path}: expected {expected} libseccomp provisioning sites, found {sites}")
    if errors:
        return 1, "\n".join(errors)
    return 0, f"OK: {path}: {sites} libseccomp provisioning sites and Ubuntu runner pins verified"


def selftest():
    cases = [
        (".github/workflows/build.yml", 0, ""),
        (".github/workflows/cross-platform.yml", 0, ""),
        ("scripts/testdata/ci/runner-pin-build-rolling.yml", 1, "runner pin clause"),
        ("scripts/testdata/ci/runner-pin-cross-rolling.yml", 1, "runner pin clause"),
        ("scripts/testdata/ci/runner-pin-site-removed.yml", 1, "site count clause"),
    ]
    failed = False
    for path, expected, clause in cases:
        rc, message = check_file(ROOT / path)
        passed = rc == expected and clause in message
        failed |= not passed
        print(f"{'PASS' if passed else 'FAIL'}: {path}: {message.replace(chr(10), '; ')}")
    return int(failed)


def main(argv):
    if len(argv) == 2 and argv[1] == "--selftest":
        return selftest()
    if len(argv) != 2:
        print("usage: ci-runner-pin-guard.py <workflow.yml> | --selftest", file=sys.stderr)
        return 2
    rc, message = check_file(argv[1])
    print(message, file=sys.stderr if rc else sys.stdout)
    return rc


if __name__ == "__main__":
    sys.exit(main(sys.argv))
