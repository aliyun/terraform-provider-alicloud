#!/usr/bin/env bash

# Fixture tests for scripts/ci/retry-quick-gate.sh, the retry gate behind
# make ci-check-quick.

set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

die() {
	echo "FAIL: $*" >&2
	exit 1
}

setup_repo() {
	local repository="$1"
	mkdir -p "$repository/alicloud/service/adb" "$repository/scripts/ci"
	cp "$script_dir/retry-quick-gate.sh" "$repository/scripts/ci/retry-quick-gate.sh"
	cp "$script_dir/retry-policy-guard.sh" "$repository/scripts/ci/retry-policy-guard.sh"
	cp "$script_dir/worktree-snapshot.sh" "$repository/scripts/ci/worktree-snapshot.sh"
	git init -q -b master "$repository"
	git -C "$repository" config core.hooksPath /dev/null
	git -C "$repository" config user.name "Retry Quick Gate Test"
	git -C "$repository" config user.email "retry-quick-gate-test@example.invalid"
	printf 'package adb\n\nfunc existing() {}\n' >"$repository/alicloud/service/adb/service.go"
	git -C "$repository" add .
	git -C "$repository" commit -q -m base
}

commit_file() {
	local repository="$1"
	local path="$2"
	local content="$3"
	local subject="$4"
	mkdir -p "$(dirname "$repository/$path")"
	printf '%s\n' "$content" >"$repository/$path"
	git -C "$repository" add "$path"
	git -C "$repository" commit -q -m "$subject"
}

run_gate() {
	local repository="$1"
	local base="$2"
	gate_output="$(cd "$repository" && bash scripts/ci/retry-quick-gate.sh "$base" 2>&1)" || return $?
	return 0
}

assert_output_contains() {
	local needle="$1"
	[[ "$gate_output" == *"$needle"* ]] ||
		die "expected output to contain '$needle', got:
$gate_output"
}

test_committed_legacy_retry_fails_with_location() {
	local repository="$1/committed-legacy"
	setup_repo "$repository"
	local base
	base="$(git -C "$repository" rev-parse HEAD)"
	commit_file "$repository" alicloud/service/adb/resource_legacy.go \
		$'package adb\n\nfunc create() {\n\t_ = retry.Retry(time.Minute, func() *retry.RetryError {\n\t\treturn retry.RetryableError(err)\n\t})\n}' "add legacy"

	if run_gate "$repository" "$base"; then
		die "committed retry.Retry should fail the quick gate
$gate_output"
	fi
	assert_output_contains "resource_legacy.go:4: legacy retry loop: retry.Retry(...)"
}

test_multiline_rpc_auto_retry_fails() {
	local repository="$1/multiline"
	setup_repo "$repository"
	local base
	base="$(git -C "$repository" rev-parse HEAD)"
	commit_file "$repository" alicloud/service/adb/resource_multiline.go \
		$'package adb\n\nfunc create() {\n\t_, _ = client.RpcPost(\n\t\t"adb",\n\t\t"2021-12-01",\n\t\t"Create",\n\t\tnil,\n\t\trequest,\n\t\ttrue,\n\t)\n}' "add multiline"

	if run_gate "$repository" "$base"; then
		die "multi-line RpcPost(..., true) should fail the quick gate
$gate_output"
	fi
	assert_output_contains "resource_multiline.go:4: SDK double-retry enabled: RpcPost(..., true)"
}

test_compliant_change_passes() {
	local repository="$1/compliant"
	setup_repo "$repository"
	local base
	base="$(git -C "$repository" rev-parse HEAD)"
	commit_file "$repository" alicloud/service/adb/resource_new.go \
		$'package adb\n\nfunc create() error {\n\t_, err := helper.RetryWithPolicy(context.Background(), time.Minute, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {\n\t\treturn client.RpcPost("adb", "2021-12-01", "Create", nil, request, false)\n\t})\n\treturn err\n}' "add compliant"

	run_gate "$repository" "$base" ||
		die "compliant RetryWithPolicy change should pass the quick gate
$gate_output"
}

test_uncommitted_violation_fails() {
	local repository="$1/uncommitted"
	setup_repo "$repository"
	local base
	base="$(git -C "$repository" rev-parse HEAD)"
	printf 'package adb\n\nfunc create() {\n\t_ = retry.Retry(time.Minute, func() *retry.RetryError { return nil })\n}\n' \
		>"$repository/alicloud/service/adb/service.go"

	if run_gate "$repository" "$base"; then
		die "uncommitted retry.Retry should fail the quick gate through the worktree snapshot
$gate_output"
	fi
	assert_output_contains "legacy retry loop: retry.Retry(...)"
}

test_untracked_violation_fails() {
	local repository="$1/untracked"
	setup_repo "$repository"
	local base
	base="$(git -C "$repository" rev-parse HEAD)"
	printf 'package adb\n\nfunc create() {\n\t_ = retry.Retry(time.Minute, func() *retry.RetryError { return nil })\n}\n' \
		>"$repository/alicloud/service/adb/resource_untracked.go"

	if run_gate "$repository" "$base"; then
		die "untracked retry.Retry should fail the quick gate through the worktree snapshot
$gate_output"
	fi
	assert_output_contains "resource_untracked.go:4: legacy retry loop: retry.Retry(...)"
}

test_snapshot_failure_fails_closed() {
	local repository="$1/snapshot-failure"
	setup_repo "$repository"
	local base
	base="$(git -C "$repository" rev-parse HEAD)"
	printf 'package adb\n\nfunc existing() {}\n\nfunc extra() {}\n' >"$repository/alicloud/service/adb/service.go"

	# Force the snapshot commit to fail while the worktree stays dirty.
	local real_git shim
	real_git="$(command -v git)"
	shim="$repository/git-shim"
	mkdir -p "$shim"
	cat >"$shim/git" <<SH
#!/usr/bin/env bash
if [[ "\${1:-}" == "write-tree" ]]; then
	echo "simulated write-tree failure" >&2
	exit 1
fi
exec "$real_git" "\$@"
SH
	chmod +x "$shim/git"

	if PATH="$shim:$PATH" run_gate "$repository" "$base"; then
		die "an unsnapshottable dirty worktree must fail the quick gate, not fall back to HEAD
$gate_output"
	fi
	assert_output_contains "unable to snapshot the dirty worktree"
	assert_output_contains "commit or stash"
}

tmp_dir="$(mktemp -d)"
trap 'rm -rf "$tmp_dir"' EXIT

test_committed_legacy_retry_fails_with_location "$tmp_dir"
test_multiline_rpc_auto_retry_fails "$tmp_dir"
test_compliant_change_passes "$tmp_dir"
test_uncommitted_violation_fails "$tmp_dir"
test_untracked_violation_fails "$tmp_dir"
test_snapshot_failure_fails_closed "$tmp_dir"

echo "retry-quick-gate tests: all passed"