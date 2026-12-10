#!/usr/bin/env bash
#
# RELEASE-038 regression gate: prove the builder-stage go test exit status is
# propagated to the docker image build (set -o pipefail in the Dockerfile
# builder stage), and that the gate FAILS the build if the status is ever
# swallowed again (e.g. someone drops the pipefail in front of the tee).
#
# Method: exercise a REAL failing test, not a Dockerfile grep.
#   1. Copy the repo tree into a throwaway dir under
#      /home/kara/.hermes/cache/scratch (the worktree itself is never touched).
#   2. Inject a deliberately failing test into the existing internal/version
#      package (a package the builder-stage test command does NOT exclude).
#   3. Arm A ("fixed"): docker build the copy with the current Dockerfile.
#      The injected test must FAIL the image build (exit nonzero) and the
#      build log must show the test's FAIL lines.
#   4. Arm B ("swallowed again"): sed-revert the pipefail fix in the copy's
#      Dockerfile (copy only — never the worktree) and rebuild. The same
#      failing test now must NOT fail the build (exit 0) while its FAIL
#      lines still appear in the log — proving the status was swallowed.
#   5. The script exits 0 only if both arms behaved as expected: nonzero on
#      the fixed tree, zero when the fix is reverted.
#
# Docker builds are long (10-45 min). Run patiently.
set -u

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
SCRATCH_ROOT="/home/kara/.hermes/cache/scratch"
FAIL_MARKER="TestFailfastInjectedFail"

fail() {
    echo "docker-test-failfast-check: FAIL: $*" >&2
    exit 1
}

[ -d "$SCRATCH_ROOT" ] || fail "scratch root $SCRATCH_ROOT does not exist"
[ -f "$REPO_ROOT/Dockerfile" ] || fail "no Dockerfile at $REPO_ROOT"

TMP="$(mktemp -d "$SCRATCH_ROOT/docker-failfast-check.XXXXXX")" || fail "mktemp -d failed"
trap 'rm -rf "$TMP"' EXIT
mkdir -p "$TMP/tree"

echo "docker-test-failfast-check: copying tree to $TMP/tree"
cp -a "$REPO_ROOT/." "$TMP/tree/" || fail "tree copy failed"

# Inject a real failing test into an existing Go package.
cat > "$TMP/tree/internal/version/zz_failfast_injected_test.go" <<EOF
package version

import "testing"

// Injected by scripts/docker-test-failfast-check.sh (RELEASE-038 gate).
// Never committed: lives only in the throwaway copy under $TMP.
func ${FAIL_MARKER}(t *testing.T) {
	t.Fatalf("%s: injected failing test (RELEASE-038 gate)", "${FAIL_MARKER}")
}
EOF
[ -f "$TMP/tree/internal/version/zz_failfast_injected_test.go" ] || fail "test injection failed"

echo "docker-test-failfast-check: arm A — fixed Dockerfile + failing test, expect build FAILURE"
docker build -t muster:failfast-fixed "$TMP/tree" >"$TMP/log-fixed" 2>&1
rc_fixed=$?
if [ "$rc_fixed" -eq 0 ]; then
    fail "build SUCCEEDED with an injected failing test — exit status is swallowed (arm A)"
fi
if ! grep -q -- "--- FAIL" "$TMP/log-fixed"; then
    fail "fixed-Dockerfile build failed (rc=$rc_fixed) but no '--- FAIL' lines in log — failure is not the injected test (arm A)"
fi
if ! grep -q "$FAIL_MARKER" "$TMP/log-fixed"; then
    fail "log does not mention injected test $FAIL_MARKER (arm A)"
fi
echo "docker-test-failfast-check: arm A OK — build exited $rc_fixed with FAIL lines present"

echo "docker-test-failfast-check: arm B — reverting the pipefail fix in the COPY only, expect build SUCCESS (swallow)"
sed -i 's/^RUN set -o pipefail; go test/RUN go test/' "$TMP/tree/Dockerfile"
if grep -q '^RUN set -o pipefail' "$TMP/tree/Dockerfile"; then
    fail "sed revert left pipefail in the copy's Dockerfile (arm B)"
fi
docker build -t muster:failfast-swallowed "$TMP/tree" >"$TMP/log-swallowed" 2>&1
rc_swallowed=$?
if [ "$rc_swallowed" -ne 0 ]; then
    echo "--- tail of swallowed-arm build log ---" >&2
    tail -n 40 "$TMP/log-swallowed" >&2
    fail "reverted (swallowed) Dockerfile build FAILED (rc=$rc_swallowed) — it must pass to prove the swallow (arm B)"
fi
if ! grep -q -- "--- FAIL" "$TMP/log-swallowed"; then
    fail "swallowed-arm build log has no '--- FAIL' lines — the failing test did not run (arm B)"
fi
echo "docker-test-failfast-check: arm B OK — build exited 0 while FAIL lines were present (status swallowed)"

echo "docker-test-failfast-check: PASS — fixed Dockerfile fails the build on a failing test; reverted Dockerfile swallows it"
exit 0
