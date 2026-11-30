#!/usr/bin/env bash

# Fixture tests for scripts/ci/retry-policy-guard.sh.

set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
guard="$script_dir/retry-policy-guard.sh"

die() {
	echo "FAIL: $*" >&2
	exit 1
}

setup_repo() {
	local repository="$1"
	mkdir -p "$repository/alicloud/service/adb"
	git init -q -b master "$repository"
	git -C "$repository" config core.hooksPath /dev/null
	git -C "$repository" config user.name "Retry Policy Guard Test"
	git -C "$repository" config user.email "retry-policy-guard-test@example.invalid"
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

run_guard() {
	local repository="$1"
	local base="$2"
	local head="$3"
	guard_output="$(cd "$repository" &&
		DIFF_BASE="$base" DIFF_HEAD="$head" bash "$guard" 2>&1)" || return $?
	return 0
}

run_guard_github_actions() {
	local repository="$1"
	local base="$2"
	local head="$3"
	guard_output="$(cd "$repository" &&
		DIFF_BASE="$base" DIFF_HEAD="$head" \
			env GITHUB_ACTIONS=true bash "$guard" 2>&1)" || return $?
	return 0
}

assert_output_contains() {
	local needle="$1"
	[[ "$guard_output" == *"$needle"* ]] ||
		die "expected output to contain '$needle', got:
$guard_output"
}

test_new_file_with_legacy_patterns_is_rejected() {
	local repository="$1/new-file-legacy"
	setup_repo "$repository"
	commit_file "$repository" alicloud/service/adb/service.go \
		$'package adb\n\nfunc existing() {}' "base"
	local base head
	base="$(git -C "$repository" rev-parse HEAD)"

	commit_file "$repository" alicloud/service/adb/resource_new.go \
		$'package adb\n\nfunc create() {\n\t_, err := client.RpcPost("adb", "2021-12-01", "Create", nil, req, true)\n\tif helper.NeedRetry(err) {\n\t\treturn\n\t}\n\t_, _ = helper.RetryRpcPost(ctx, "Create", fn, t, helper.NeedRetry)\n\t_, _ = client.RpcGet("adb", "2021-12-01", "Get", nil, nil)\n\t_, _ = client.RoaGet("adb", "2021-12-01", "/get", nil, nil, nil)\n\t_, _ = client.RoaPost("adb", "2021-12-01", "/post", nil, nil, nil, true)\n\t_, _ = client.Do("adb", params, nil, nil, nil, nil, true)\n}' "head"
	head="$(git -C "$repository" rev-parse HEAD)"

	if run_guard "$repository" "$base" "$head"; then
		die "legacy patterns in new file should be rejected
$guard_output"
	fi
	assert_output_contains "resource_new.go:4: SDK double-retry enabled: RpcPost(..., true)"
	assert_output_contains "resource_new.go:5: deprecated retry predicate: helper.NeedRetry(...)"
	assert_output_contains "resource_new.go:8: deprecated retry wrapper: helper.RetryRpcPost(...)"
	assert_output_contains "resource_new.go:9: hardcoded SDK auto-retry: RpcGet(...)"
	assert_output_contains "resource_new.go:10: hardcoded SDK auto-retry: RoaGet(...)"
	assert_output_contains "resource_new.go:11: SDK double-retry enabled: Roa*(..., true)"
	assert_output_contains "resource_new.go:12: SDK double-retry enabled: Do(..., true)"
}

test_appended_method_in_existing_service_file_is_rejected() {
	local repository="$1/existing-service-append"
	setup_repo "$repository"
	commit_file "$repository" alicloud/service/adb/service_v2.go \
		$'package adb\n\nfunc legacyDescribe() {\n\t_, err := client.RpcPost("adb", "2021-12-01", "Old", nil, req, true)\n\t_ = helper.NeedRetry(err)\n}' "base"
	local base head
	base="$(git -C "$repository" rev-parse HEAD)"

	commit_file "$repository" alicloud/service/adb/service_v2.go \
		$'package adb\n\nfunc legacyDescribe() {\n\t_, err := client.RpcPost("adb", "2021-12-01", "Old", nil, req, true)\n\t_ = helper.NeedRetry(err)\n}\n\nfunc newDescribe() {\n\t_, err := client.RpcPost("adb", "2021-12-01", "New", nil, req, true)\n\t_ = helper.NeedRetry(err)\n}' "head"
	head="$(git -C "$repository" rev-parse HEAD)"

	if run_guard "$repository" "$base" "$head"; then
		die "appended legacy method in existing service file should be rejected
$guard_output"
	fi
	assert_output_contains "service_v2.go:9: SDK double-retry enabled: RpcPost(..., true)"
	assert_output_contains "service_v2.go:10: deprecated retry predicate: helper.NeedRetry(...)"
	assert_output_contains "2 legacy or double-retry pattern(s) introduced."
}

test_untouched_legacy_lines_in_modified_file_are_accepted() {
	local repository="$1/untouched-legacy"
	setup_repo "$repository"
	commit_file "$repository" alicloud/service/adb/service_v2.go \
		$'package adb\n\nfunc legacyDescribe() {\n\t_, err := client.RpcPost("adb", "2021-12-01", "Old", nil, req, true)\n\t_ = helper.NeedRetry(err)\n}\n\nfunc other() {}' "base"
	local base head
	base="$(git -C "$repository" rev-parse HEAD)"

	commit_file "$repository" alicloud/service/adb/service_v2.go \
		$'package adb\n\nfunc legacyDescribe() {\n\t_, err := client.RpcPost("adb", "2021-12-01", "Old", nil, req, true)\n\t_ = helper.NeedRetry(err)\n}\n\nfunc other() {\n\t_, _ = helper.RetryWithPolicy(ctx, timeout, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {\n\t\treturn client.RpcPost("adb", "2021-12-01", "New", nil, req, false)\n\t})\n\t_, _ = client.RpcGetNoRetry("adb", "2021-12-01", "Get", nil, nil)\n\t_, _ = client.RoaGetNoRetry("adb", "2021-12-01", "/get", nil, nil, nil)\n}' "head"
	head="$(git -C "$repository" rev-parse HEAD)"

	run_guard "$repository" "$base" "$head" ||
		die "untouched legacy lines plus compliant new code should be accepted
$guard_output"
}

test_ignore_comment_and_test_files_and_comments_are_accepted() {
	local repository="$1/exemptions"
	setup_repo "$repository"
	commit_file "$repository" alicloud/service/adb/service.go \
		$'package adb\n\nfunc existing() {}' "base"
	local base head
	base="$(git -C "$repository" rev-parse HEAD)"

	commit_file "$repository" alicloud/service/adb/service.go \
		$'package adb\n\n// Note: replaces helper.NeedRetry and RpcPost(..., true)\nfunc existing() {\n\t_, _ = client.RpcPost("adb", "2021-12-01", "Move", nil, req, true) // retry-guard:ignore mechanical move from root package\n}' "add ignored and comments"
	commit_file "$repository" alicloud/service/adb/resource_adb_test.go \
		$'package adb\n\nfunc TestMock() {\n\t_ = helper.NeedRetry(nil)\n\t_, _ = client.RpcPost("adb", "2021-12-01", "Mock", nil, nil, true)\n}' "add test file"
	head="$(git -C "$repository" rev-parse HEAD)"

	run_guard "$repository" "$base" "$head" ||
		die "comments, audited ignore lines, and _test.go files should be accepted
$guard_output"
}

test_github_actions_annotations() {
	local repository="$1/annotations"
	setup_repo "$repository"
	commit_file "$repository" alicloud/service/adb/resource_ann.go \
		$'package adb\n\nfunc existing() {}' "base"
	local base head
	base="$(git -C "$repository" rev-parse HEAD)"

	commit_file "$repository" alicloud/service/adb/resource_ann.go \
		$'package adb\n\nfunc existing() {\n\t_ = helper.NeedRetry(err)\n}' "head"
	head="$(git -C "$repository" rev-parse HEAD)"

	if run_guard_github_actions "$repository" "$base" "$head"; then
		die "annotations run should be rejected
$guard_output"
	fi
	assert_output_contains "::error file=alicloud/service/adb/resource_ann.go,line=4,title=retry-policy-guard::deprecated retry predicate: helper.NeedRetry(...)"
	assert_output_contains "retry-policy-guard: alicloud/service/adb/resource_ann.go:4: deprecated retry predicate: helper.NeedRetry(...)"
}

tmp_dir="$(mktemp -d)"
trap 'rm -rf "$tmp_dir"' EXIT

test_new_file_with_legacy_patterns_is_rejected "$tmp_dir"
test_appended_method_in_existing_service_file_is_rejected "$tmp_dir"
test_untouched_legacy_lines_in_modified_file_are_accepted "$tmp_dir"
test_ignore_comment_and_test_files_and_comments_are_accepted "$tmp_dir"
test_github_actions_annotations "$tmp_dir"

echo "retry-policy-guard tests: all passed"
