#!/usr/bin/env bash
# Regression fixture for the test-resource-debug failure aggregation (Aone 89932670).
#
# Runs the real make target in a temporary Go module with passing and failing
# TestAcc cases, so the shell aggregation and the `go test | tee` exit status
# are exercised end to end without cloud credentials or a provider build.
#
# This fixture is run explicitly; it is not registered in run-ci-fixtures.py.
# Usage: bash scripts/ci/test-resource-debug-exit_test.sh [path/to/GNUmakefile]
# The optional makefile argument runs the same counterexample against another
# revision, for example `git show <base>:GNUmakefile > /tmp/GNUmakefile.base`.

set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
repo_root="$(cd "$script_dir/../.." && pwd)"
makefile="${1:-$repo_root/GNUmakefile}"

fail() {
        echo "FAIL: $*" >&2
        exit 1
}

command -v go >/dev/null 2>&1 || fail "go toolchain is required"
command -v make >/dev/null 2>&1 || fail "make is required"

work="$(mktemp -d "${TMPDIR:-/tmp}/test-resource-debug-fixture.XXXXXX")"
trap 'rm -rf "$work"' EXIT
mkdir -p "$work/alicloud" "$work/tmp"
export TMPDIR="$work/tmp"

cp "$makefile" "$work/GNUmakefile"

cat >"$work/go.mod" <<'EOF'
module test-resource-debug-fixture

go 1.21
EOF

cat >"$work/alicloud/resource_alicloud_fixture_test.go" <<'EOF'
package alicloud

import "testing"

// The fixture names let TESTCASE pick one path; the harness fails two distinct
// cases so the failure summary must accumulate rather than overwrite.
func TestAccAliCloudFixturePass(t *testing.T) {}

func TestAccAliCloudFixtureFail(t *testing.T) {
	t.Fatal("intentional failure for test-resource-debug exit-status coverage")
}

func TestAccAliCloudFixtureBroken(t *testing.T) {
	t.Fatal("second intentional failure for aggregation coverage")
}
EOF

output=""
status=0

# run_case <name> <zero|nonzero> [make variables...]
run_case() {
        local name="$1" expect="$2"
        shift 2
        set +e
        output="$(cd "$work" && make test-resource-debug "$@" 2>&1)"
        status=$?
        set -e
        case "$expect" in
        zero) [ "$status" -eq 0 ] || fail "$name: expected exit 0, got $status; output: $output" ;;
        nonzero) [ "$status" -ne 0 ] || fail "$name: expected non-zero exit, got 0; output: $output" ;;
        *) fail "$name: unknown expectation $expect" ;;
        esac
        echo "ok - $name (exit $status)"
}

contains() {
        case "$output" in
        *"$1"*) ;;
        *) fail "expected output to contain '$1'; got: $output" ;;
        esac
}

failure_summary() {
        printf '%s\n' "$output" | sed -n '/^Failed tests:$/,$p'
}

# 1. A single failing case (no LOGFILE) returns non-zero and names the case.
run_case "failing case without LOGFILE" nonzero RESOURCE=alicloud_fixture TESTCASE=Fail
contains "✗ FAILED: TestAccAliCloudFixtureFail"
contains "Failed tests:"
contains "TestAccAliCloudFixtureFail"

# 2. The same failure with LOGFILE keeps the non-zero exit and writes the log.
run_case "failing case with LOGFILE" nonzero RESOURCE=alicloud_fixture TESTCASE=Fail LOGFILE=fixture.log
contains "✗ FAILED: TestAccAliCloudFixtureFail"
contains "Failed tests:"
case "$output" in
*"✓ PASSED: TestAccAliCloudFixtureFail"*) fail "failing LOGFILE case must not also report PASSED; got: $output" ;;
esac
[ -s "$work/fixture-TestAccAliCloudFixtureFail-console.log" ] || fail "expected console log for the failing case"

# 3. Mixed selection runs the passing case and accumulates both failures.
run_case "mixed selection" nonzero RESOURCE=alicloud_fixture
contains "✓ PASSED: TestAccAliCloudFixturePass"
contains "✗ FAILED: TestAccAliCloudFixtureFail"
contains "✗ FAILED: TestAccAliCloudFixtureBroken"
contains "[3/3]"
summary="$(failure_summary)"
[ "$(printf '%s\n' "$summary" | awk '$0 == "  - TestAccAliCloudFixtureFail" { count++ } END { print count + 0 }')" -eq 1 ] || fail "failure summary must contain FixtureFail exactly once; got: $summary"
[ "$(printf '%s\n' "$summary" | awk '$0 == "  - TestAccAliCloudFixtureBroken" { count++ } END { print count + 0 }')" -eq 1 ] || fail "failure summary must contain FixtureBroken exactly once; got: $summary"
[ "$(printf '%s\n' "$summary" | awk '/^  - / { count++ } END { print count + 0 }')" -eq 2 ] || fail "failure summary must contain exactly the two failed cases; got: $summary"

# 4. An all-passing selection returns zero and prints no failure summary.
run_case "passing case" zero RESOURCE=alicloud_fixture TESTCASE=Pass
contains "✓ PASSED: TestAccAliCloudFixturePass"
case "$output" in
*"Failed tests:"*|*"✗ FAILED"*) fail "passing case must not print a failure or failure summary; got: $output" ;;
esac

# 5. The LOGFILE branch also returns zero for a passing case.
run_case "passing case with LOGFILE" zero RESOURCE=alicloud_fixture TESTCASE=Pass LOGFILE=pass.log
contains "✓ PASSED: TestAccAliCloudFixturePass"
[ -s "$work/pass-TestAccAliCloudFixturePass-console.log" ] || fail "expected console log for the passing case"
case "$output" in
*"Failed tests:"*|*"✗ FAILED"*) fail "passing LOGFILE case must not print a failure or failure summary; got: $output" ;;
esac

# 6. Existing selection behaviour is unchanged.
run_case "unknown TESTCASE" nonzero RESOURCE=alicloud_fixture TESTCASE=NoSuchCase
contains "No matching test cases found"

run_case "missing test file" nonzero RESOURCE=alicloud_does_not_exist
contains "Test file not found"

# 7. An unwritable console log fails the run instead of hiding the log loss.
run_case "unwritable console log" nonzero RESOURCE=alicloud_fixture TESTCASE=Pass LOGFILE=no-such-dir/pass.log
contains "✗ FAILED: TestAccAliCloudFixturePass"

# 8. A temporary-directory failure fails closed instead of reporting success.
set +e
output="$(cd "$work" && TMPDIR="$work/no-such-tmpdir" make test-resource-debug RESOURCE=alicloud_fixture TESTCASE=Pass 2>&1)"
status=$?
set -e
[ "$status" -ne 0 ] || fail "mktemp failure must exit non-zero; output: $output"
case "$output" in
*"cannot create a temporary work directory"*) ;;
*) fail "expected the temp-directory error; got: $output" ;;
esac
echo "ok - temp directory failure (exit $status)"

# 9. A selected-list write failure cannot skip every test and report success.
fault_bin="$work/fault-bin"
real_mktemp="$(command -v mktemp)"
mkdir -p "$fault_bin"
cat >"$fault_bin/mktemp" <<'EOF'
#!/bin/sh
set -eu
dir="$("$REAL_MKTEMP" "$@")"
mkdir "$dir/selected-tests"
printf '%s\n' "$dir"
EOF
chmod +x "$fault_bin/mktemp"
set +e
output="$(cd "$work" && PATH="$fault_bin:$PATH" REAL_MKTEMP="$real_mktemp" make test-resource-debug RESOURCE=alicloud_fixture TESTCASE=Pass 2>&1)"
status=$?
set -e
[ "$status" -ne 0 ] || fail "selected-list write failure must exit non-zero; output: $output"
case "$output" in
*"cannot write the selected test list"*) ;;
*) fail "expected the selected-list write error; got: $output" ;;
esac
case "$output" in
*"[1/1] Running:"*) fail "selected-list write failure must not run a test; got: $output" ;;
esac
printf '%s\n' "$output"
echo "ok - selected-list write failure (exit $status)"

# 10. The temporary work directories are removed on exit.
leftover="$(find "$work/tmp" -mindepth 1 -maxdepth 1 2>/dev/null | head -n 1)"
[ -z "$leftover" ] || fail "temporary work directory left behind: $leftover"

echo "all test-resource-debug exit-status tests passed"
