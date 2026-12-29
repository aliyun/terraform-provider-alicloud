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

commit_worktree_file() {
	local repository="$1"
	local path="$2"
	local subject="$3"
	git -C "$repository" add "$path"
	git -C "$repository" commit -q -m "$subject"
}

write_large_go_file() {
	local repository="$1"
	local path="$2"
	local padding_lines="$3"
	local extra="$4"
	local padding i

	padding="$(printf '%0400d' 0 | tr '0' 'x')"
	mkdir -p "$(dirname "$repository/$path")"
	{
		printf 'package adb\n\nfunc large() {\n'
		for ((i = 1; i <= padding_lines; i++)); do
			printf '\t// %s %07d\n' "$padding" "$i"
		done
		printf '\t_ = client.RpcPost("adb", "2021-12-01", "Get", nil, req, false)\n'
		[[ -z "$extra" ]] || printf '%s\n' "$extra"
		printf '}\n'
	} >"$repository/$path"
}

run_guard() {
	local repository="$1"
	local base="$2"
	local head="$3"
	local guard_tmp="${4:-}"
	if [[ -n "$guard_tmp" ]]; then
		guard_output="$(cd "$repository" &&
			TMPDIR="$guard_tmp" DIFF_BASE="$base" DIFF_HEAD="$head" bash "$guard" 2>&1)" || return $?
	else
		guard_output="$(cd "$repository" &&
			DIFF_BASE="$base" DIFF_HEAD="$head" bash "$guard" 2>&1)" || return $?
	fi
	return 0
}

run_guard_with_env() {
	local repository="$1"
	local base="$2"
	local head="$3"
	local guard_tmp="$4"
	local path_prefix="$5"
	guard_output="$(cd "$repository" &&
		PATH="$path_prefix:$PATH" TMPDIR="$guard_tmp" DIFF_BASE="$base" DIFF_HEAD="$head" bash "$guard" 2>&1)" || return $?
	return 0
}

assert_guard_tmp_empty() {
	local guard_tmp="$1"
	if [[ -n "$(ls -A "$guard_tmp")" ]]; then
		die "guard leaked temporary files: $(ls -A "$guard_tmp")"
	fi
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

test_permission_codes_in_notfound_checks_are_rejected() {
	local repository="$1/notfound-perm-reject"
	setup_repo "$repository"
	commit_file "$repository" alicloud/service/adb/service_notfound.go \
		$'package adb\n\nvar legacyNotFoundCodes = []string{\n\t"Forbidden",\n}\n\nvar existingNotFoundCodes = []string{\n\t"ResourceNotFound",\n}' "base"
	local base head
	base="$(git -C "$repository" rev-parse HEAD)"

	commit_file "$repository" alicloud/service/adb/service_notfound.go \
		$'package adb\n\nvar legacyNotFoundCodes = []string{\n\t"Forbidden",\n}\n\nvar existingNotFoundCodes = []string{\n\t"ResourceNotFound",\n\t"NoPermission",\n}\n\nvar newNotFoundCodes = []string{"EntityNotExist", "AccessDenied"}\n\nfunc isItemNotFound(err error) bool {\n\treturn errs.IsExpectedErrors(err, []string{"Unauthorized"})\n}\n\nfunc readItem(err error) error {\n\tif errs.IsExpectedErrors(err, []string{"Forbidden"}) || errs.NotFoundError(err) {\n\t\treturn nil\n\t}\n\tif errs.IsExpectedErrors(err, []string{"AccessDenied"}) {\n\t\td.SetId("")\n\t\treturn nil\n\t}\n\tif errs.IsExpectedErrors(err, []string{"NoPermission"}) {\n\t\tresp.State.RemoveResource(ctx)\n\t\treturn nil\n\t}\n\treturn err\n}' "head"
	head="$(git -C "$repository" rev-parse HEAD)"

	if run_guard "$repository" "$base" "$head"; then
		die "permission codes in NotFound checks should be rejected
$guard_output"
	fi
	assert_output_contains "service_notfound.go:9: permission error code (\"NoPermission\") mixed into NotFound check"
	assert_output_contains "service_notfound.go:12: permission error code (\"AccessDenied\") mixed into NotFound check"
	assert_output_contains "service_notfound.go:15: permission error code (\"Unauthorized\") mixed into NotFound check"
	assert_output_contains "service_notfound.go:19: permission error code (\"Forbidden\") mixed into NotFound check"
	assert_output_contains "service_notfound.go:22: permission error code (\"AccessDenied\") mixed into NotFound check"
	assert_output_contains "service_notfound.go:26: permission error code (\"NoPermission\") mixed into NotFound check"
	if [[ "$guard_output" == *"service_notfound.go:4:"* ]]; then
		die "untouched legacy NotFound Forbidden line must not be flagged:
$guard_output"
	fi
}

test_permission_codes_outside_notfound_and_ignored_are_accepted() {
	local repository="$1/notfound-perm-accept"
	setup_repo "$repository"
	commit_file "$repository" alicloud/service/adb/service_perm.go \
		$'package adb\n\nvar legacyNotFoundCodes = []string{\n\t"Forbidden",\n}' "base"
	local base head
	base="$(git -C "$repository" rev-parse HEAD)"

	commit_file "$repository" alicloud/service/adb/service_perm.go \
		$'package adb\n\nvar legacyNotFoundCodes = []string{\n\t"Forbidden",\n\t"InstanceNotFound",\n}\n\nvar auditedNotFoundCodes = []string{"Forbidden"} // retry-guard:ignore API returns Forbidden for 404\n\nfunc retryOrFail(err error) error {\n\tif errs.IsExpectedErrors(err, []string{"RecordForbidden.DNSChange", "DnsSystemBusyness"}) {\n\t\treturn retry.RetryableError(err)\n\t}\n\tif errs.IsExpectedErrors(err, []string{"AccessDenied"}) {\n\t\treturn errs.WrapErrorf(err, "missing RAM permission")\n\t}\n\treturn err\n}' "head"
	head="$(git -C "$repository" rev-parse HEAD)"

	run_guard "$repository" "$base" "$head" ||
		die "non-NotFound permission checks, audited ignores, and untouched legacy lines should be accepted
$guard_output"
}

test_write_path_retry_without_ctx_guard_is_rejected() {
	local repository="$1/write-ctx-reject"
	setup_repo "$repository"
	commit_file "$repository" alicloud/service/adb/resource_write.go \
		$'package adb\n\nfunc legacyCreate(ctx context.Context) {\n\t_, _ = helper.RetryWithPolicy(ctx, t, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {\n\t\treturn client.RoaPost("adb", "2021-12-01", "/old", nil, nil, req, false)\n\t})\n}' "base"
	local base head
	base="$(git -C "$repository" rev-parse HEAD)"

	commit_file "$repository" alicloud/service/adb/resource_write.go \
		$'package adb\n\nfunc legacyCreate(ctx context.Context) {\n\t_, _ = helper.RetryWithPolicy(ctx, t, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {\n\t\treturn client.RoaPost("adb", "2021-12-01", "/old", nil, nil, req, false)\n\t})\n}\n\nfunc (r *res) Create(ctx context.Context) {\n\t_, _ = helper.RetryWithPolicy(ctx, t, helper.NonIdempotentWritePolicy(), func() (map[string]interface{}, error) {\n\t\treturn client.RoaPost("adb", "2021-12-01", "/create", nil, nil, req, false)\n\t})\n}\n\nfunc putConfig(ctx context.Context) {\n\t_, _ = helper.RetryWithPolicy(ctx, t, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {\n\t\treturn client.RpcPost("adb", "2021-12-01", "Put", nil, req, false)\n\t})\n}\n\nfunc (r *res) Delete(ctx context.Context) {\n\t_ = helper.Retry(ctx, t, policy, func() error {\n\t\t_, err := client.RoaDelete("adb", "2021-12-01", "/del", nil, nil, false)\n\t\treturn err\n\t})\n}' "head"
	head="$(git -C "$repository" rev-parse HEAD)"

	if run_guard "$repository" "$base" "$head"; then
		die "write-path RetryWithPolicy without ctx.Err() guard should be rejected
$guard_output"
	fi
	assert_output_contains "resource_write.go:10: write-path helper.RetryWithPolicy missing pre-call ctx.Err() guard"
	assert_output_contains "resource_write.go:16: write-path helper.RetryWithPolicy missing pre-call ctx.Err() guard"
	assert_output_contains "resource_write.go:22: write-path helper.RetryWithPolicy missing pre-call ctx.Err() guard"
	if [[ "$guard_output" == *"resource_write.go:4:"* ]]; then
		die "untouched legacy write-path RetryWithPolicy must not be flagged:
$guard_output"
	fi
}

test_write_path_retry_with_ctx_guard_or_read_path_is_accepted() {
	local repository="$1/write-ctx-accept"
	setup_repo "$repository"
	commit_file "$repository" alicloud/service/adb/resource_safe.go \
		$'package adb\n\nfunc existing() {}' "base"
	local base head
	base="$(git -C "$repository" rev-parse HEAD)"

	commit_file "$repository" alicloud/service/adb/resource_safe.go \
		$'package adb\n\nfunc (r *res) Create(ctx context.Context) error {\n\tif err := ctx.Err(); err != nil {\n\t\treturn err\n\t}\n\t_, err := helper.RetryWithPolicy(ctx, t, helper.NonIdempotentWritePolicy(), func() (map[string]interface{}, error) {\n\t\treturn client.RoaPost("adb", "2021-12-01", "/create", nil, nil, req, false)\n\t})\n\t_, _ = helper.RetryWithPolicy(ctx, t, helper.DefaultReadPolicy(), func() (map[string]interface{}, error) {\n\t\treturn client.RoaGetNoRetry("adb", "2021-12-01", "/get", nil, nil)\n\t})\n\treturn err\n}\n\nfunc (r *res) Update(ctx context.Context) error {\n\t_, err := helper.RetryWithPolicy(ctx, t, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {\n\t\tif err := ctx.Err(); err != nil {\n\t\t\treturn nil, err\n\t\t}\n\t\treturn client.RoaPut("adb", "2021-12-01", "/upd", nil, nil, req, false)\n\t})\n\treturn err\n}\n\nfunc (r *res) Delete(ctx context.Context) error {\n\t_, err := helper.RetryWithPolicy(ctx, t, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {\n\t\treturn client.RpcPostWithContext(ctx, "adb", "2021-12-01", "Delete", nil, req)\n\t})\n\treturn err\n}\n\nfunc legacySdkV2Create() error {\n\t_, err := helper.RetryWithPolicy(context.Background(), t, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) {\n\t\treturn client.RpcPost("adb", "2021-12-01", "Create", nil, req, false)\n\t})\n\treturn err\n}\n\nfunc ignoredWrite(ctx context.Context) error {\n\t_, err := helper.RetryWithPolicy(ctx, t, helper.DefaultWritePolicy(), func() (map[string]interface{}, error) { // retry-guard:ignore caller enforces ctx\n\t\treturn client.RpcPost("adb", "2021-12-01", "Put", nil, req, false)\n\t})\n\treturn err\n}' "head"
	head="$(git -C "$repository" rev-parse HEAD)"

	run_guard "$repository" "$base" "$head" ||
		die "guarded write-path, *WithContext, read-path, context.Background(), and ignored calls should be accepted
$guard_output"
}

test_legacy_retry_loop_is_rejected() {
	local repository="$1/legacy-retry-retry"
	setup_repo "$repository"
	commit_file "$repository" alicloud/service/adb/service.go \
		$'package adb\n\nfunc existing() {}' "base"
	local base head
	base="$(git -C "$repository" rev-parse HEAD)"

	commit_file "$repository" alicloud/service/adb/resource_legacy.go \
		$'package adb\n\nfunc create() {\n\terr := retry.Retry(time.Minute, func() *retry.RetryError {\n\t\t_, callErr := client.RpcPost("adb", "2021-12-01", "Create", nil, req, false)\n\t\tif callErr != nil {\n\t\t\treturn retry.RetryableError(callErr)\n\t\t}\n\t\treturn nil\n\t})\n\t_ = err\n}' "head"
	head="$(git -C "$repository" rev-parse HEAD)"

	if run_guard "$repository" "$base" "$head"; then
		die "new retry.Retry loop should be rejected
$guard_output"
	fi
	assert_output_contains "resource_legacy.go:4: legacy retry loop: retry.Retry(...)"
}

test_untouched_legacy_retry_loop_is_accepted() {
	local repository="$1/legacy-retry-untouched"
	setup_repo "$repository"
	commit_file "$repository" alicloud/service/adb/service_legacy.go \
		$'package adb\n\nfunc legacy() {\n\t_ = retry.Retry(time.Minute, func() *retry.RetryError {\n\t\treturn nil\n\t})\n}' "base"
	local base head
	base="$(git -C "$repository" rev-parse HEAD)"

	commit_file "$repository" alicloud/service/adb/service_legacy.go \
		$'package adb\n\nfunc legacy() {\n\t_ = retry.Retry(time.Minute, func() *retry.RetryError {\n\t\treturn nil\n\t})\n}\n\nfunc fixed() error {\n\treturn helper.Retry(context.Background(), time.Minute, helper.DefaultWritePolicy(), func() error {\n\t\treturn nil\n\t})\n}' "head"
	head="$(git -C "$repository" rev-parse HEAD)"

	run_guard "$repository" "$base" "$head" ||
		die "untouched retry.Retry and new helper.Retry should be accepted
$guard_output"
}

test_multiline_rpc_auto_retry_is_rejected() {
	local repository="$1/multiline-rpc"
	setup_repo "$repository"
	commit_file "$repository" alicloud/service/adb/service.go \
		$'package adb\n\nfunc existing() {}' "base"
	local base head
	base="$(git -C "$repository" rev-parse HEAD)"

	commit_file "$repository" alicloud/service/adb/resource_multiline.go \
		$'package adb\n\nfunc create() {\n\tresponse, err := client.RpcPost(\n\t\t"adb",\n\t\t"2021-12-01",\n\t\t"Create",\n\t\tnil,\n\t\trequest,\n\t\ttrue,\n\t)\n\t_, _ = response, err\n}' "head"
	head="$(git -C "$repository" rev-parse HEAD)"

	if run_guard "$repository" "$base" "$head"; then
		die "multi-line RpcPost(..., true) should be rejected
$guard_output"
	fi
	assert_output_contains "resource_multiline.go:4: SDK double-retry enabled: RpcPost(..., true)"
}

test_multiline_rpc_no_retry_is_accepted() {
	local repository="$1/multiline-rpc-ok"
	setup_repo "$repository"
	commit_file "$repository" alicloud/service/adb/service.go \
		$'package adb\n\nfunc existing() {}' "base"
	local base head
	base="$(git -C "$repository" rev-parse HEAD)"

	commit_file "$repository" alicloud/service/adb/resource_multiline_ok.go \
		$'package adb\n\nfunc create() {\n\tresponse, err := client.RpcPost(\n\t\t"adb",\n\t\t"2021-12-01",\n\t\t"Create",\n\t\tnil,\n\t\trequest,\n\t\tfalse,\n\t)\n\t_, _ = response, err\n}' "head"
	head="$(git -C "$repository" rev-parse HEAD)"

	run_guard "$repository" "$base" "$head" ||
		die "multi-line RpcPost with autoRetry=false should be accepted
$guard_output"
}

test_ignored_retry_loop_is_accepted() {
	local repository="$1/legacy-retry-ignore"
	setup_repo "$repository"
	commit_file "$repository" alicloud/service/adb/service.go \
		$'package adb\n\nfunc existing() {}' "base"
	local base head
	base="$(git -C "$repository" rev-parse HEAD)"

	commit_file "$repository" alicloud/service/adb/resource_ignored.go \
		$'package adb\n\nfunc create() {\n\t_ = retry.Retry(time.Minute, func() *retry.RetryError { // retry-guard:ignore mechanical move of a legacy state wait\n\t\treturn nil\n\t})\n}' "head"
	head="$(git -C "$repository" rev-parse HEAD)"

	run_guard "$repository" "$base" "$head" ||
		die "audited retry.Retry ignore should be accepted
$guard_output"
}

test_large_added_text_with_violation_is_rejected() {
	local repository="$1/large-reject"
	setup_repo "$repository"
	commit_file "$repository" alicloud/service/adb/service.go \
		$'package adb\n\nfunc existing() {}' "base"
	local base head
	base="$(git -C "$repository" rev-parse HEAD)"

	local padding_lines=700
	write_large_go_file "$repository" alicloud/service/adb/resource_large.go "$padding_lines" \
		$'\t_ = retry.Retry(time.Minute, func() *retry.RetryError {'
	commit_worktree_file "$repository" alicloud/service/adb/resource_large.go "head large violation"
	head="$(git -C "$repository" rev-parse HEAD)"

	[[ "$(wc -c <"$repository/alicloud/service/adb/resource_large.go")" -gt 262144 ]] ||
		die "large fixture must exceed 256KiB"

	local guard_tmp="$repository/guard-tmp"
	mkdir -p "$guard_tmp"
	local status=0
	run_guard "$repository" "$base" "$head" "$guard_tmp" || status=$?
	if [[ "$guard_output" == *"Argument list too long"* ]]; then
		die "large diff must not fail with Argument list too long
$guard_output"
	fi
	[[ "$status" -eq 1 ]] ||
		die "large diff with a legacy retry loop should exit 1, got $status
$guard_output"
	assert_output_contains "resource_large.go:$((padding_lines + 5)): legacy retry loop: retry.Retry(...)"
	assert_guard_tmp_empty "$guard_tmp"
}

test_large_added_text_compliant_is_accepted() {
	local repository="$1/large-accept"
	setup_repo "$repository"
	commit_file "$repository" alicloud/service/adb/service.go \
		$'package adb\n\nfunc existing() {}' "base"
	local base head
	base="$(git -C "$repository" rev-parse HEAD)"

	write_large_go_file "$repository" alicloud/service/adb/resource_large_ok.go 700 ""
	commit_worktree_file "$repository" alicloud/service/adb/resource_large_ok.go "head large compliant"
	head="$(git -C "$repository" rev-parse HEAD)"

	[[ "$(wc -c <"$repository/alicloud/service/adb/resource_large_ok.go")" -gt 262144 ]] ||
		die "large fixture must exceed 256KiB"

	local guard_tmp="$repository/guard-tmp"
	mkdir -p "$guard_tmp"
	local status=0
	run_guard "$repository" "$base" "$head" "$guard_tmp" || status=$?
	if [[ "$guard_output" == *"Argument list too long"* ]]; then
		die "large diff must not fail with Argument list too long
$guard_output"
	fi
	[[ "$status" -eq 0 ]] ||
		die "large compliant diff should be accepted, got $status
$guard_output"
	assert_output_contains "no legacy or double-retry usage found"
	assert_guard_tmp_empty "$guard_tmp"
}

test_large_added_text_ignore_and_mixed_files() {
	local repository="$1/large-ignore-mixed"
	setup_repo "$repository"
	commit_file "$repository" alicloud/service/adb/service.go \
		$'package adb\n\nfunc existing() {}' "base"
	local base head
	base="$(git -C "$repository" rev-parse HEAD)"

	write_large_go_file "$repository" alicloud/service/adb/resource_large_ignored.go 700 \
		$'\t_ = retry.Retry(time.Minute, func() *retry.RetryError { // retry-guard:ignore mechanical move of a legacy state wait'
	commit_worktree_file "$repository" alicloud/service/adb/resource_large_ignored.go "head large ignored"
	head="$(git -C "$repository" rev-parse HEAD)"

	local guard_tmp="$repository/guard-tmp"
	mkdir -p "$guard_tmp"
	run_guard "$repository" "$base" "$head" "$guard_tmp" ||
		die "audited ignore in large text should be accepted
$guard_output"
	assert_guard_tmp_empty "$guard_tmp"

	commit_file "$repository" alicloud/service/adb/resource_small.go \
		$'package adb\n\nfunc small() {\n\t_ = helper.NeedRetry(err)\n}' "small violation"
	head="$(git -C "$repository" rev-parse HEAD)"

	local status=0
	run_guard "$repository" "$base" "$head" "$guard_tmp" || status=$?
	[[ "$status" -eq 1 ]] ||
		die "mixed large/small diff should exit 1, got $status
$guard_output"
	assert_output_contains "resource_small.go:4: deprecated retry predicate: helper.NeedRetry(...)"
	if [[ "$guard_output" == *"resource_large_ignored.go"* ]]; then
		die "ignored large line must not be reported
$guard_output"
	fi
	assert_guard_tmp_empty "$guard_tmp"
}

test_invalid_range_and_empty_added_lines_exit_codes() {
	local repository="$1/exit-codes"
	setup_repo "$repository"
	commit_file "$repository" alicloud/service/adb/service.go \
		$'package adb\n\nfunc existing() {}' "base"
	local base head
	base="$(git -C "$repository" rev-parse HEAD)"

	commit_file "$repository" alicloud/service/adb/service.go \
		$'package adb' "deletion only"
	head="$(git -C "$repository" rev-parse HEAD)"

	local guard_tmp="$repository/guard-tmp"
	mkdir -p "$guard_tmp"
	run_guard "$repository" "$base" "$head" "$guard_tmp" ||
		die "diff with no added lines should be accepted
$guard_output"
	assert_guard_tmp_empty "$guard_tmp"

	local status=0
	run_guard "$repository" "not-a-sha" "$head" "$guard_tmp" || status=$?
	[[ "$status" -eq 2 ]] ||
		die "invalid DIFF_BASE should exit 2, got $status
$guard_output"
	assert_guard_tmp_empty "$guard_tmp"

	status=0
	run_guard "$repository" "$base" "not-a-sha" "$guard_tmp" || status=$?
	[[ "$status" -eq 2 ]] ||
		die "invalid DIFF_HEAD should exit 2, got $status
$guard_output"
	assert_guard_tmp_empty "$guard_tmp"
}

test_second_mktemp_failure_cleans_first_temp_file() {
	local repository="$1/second-mktemp-failure"
	setup_repo "$repository"
	commit_file "$repository" alicloud/service/adb/service.go \
		$'package adb\n\nfunc existing() {}' "base"
	local base head
	base="$(git -C "$repository" rev-parse HEAD)"

	commit_file "$repository" alicloud/service/adb/resource_new.go \
		$'package adb\n\nfunc create() {\n\t_ = helper.NeedRetry(err)\n}' "head"
	head="$(git -C "$repository" rev-parse HEAD)"

	local real_mktemp
	real_mktemp="$(command -v mktemp)"
	local shim_dir="$repository/shim-bin"
	local count_file="$repository/mktemp-calls"
	mkdir -p "$shim_dir"
	cat >"$shim_dir/mktemp" <<SH
#!/usr/bin/env bash
count_file="$count_file"
n=0
if [[ -f "\$count_file" ]]; then
	n="\$(cat "\$count_file")"
fi
n=\$((n + 1))
printf '%s' "\$n" >"\$count_file"
if [[ "\$n" -ge 2 ]]; then
	echo "mktemp: forced failure for test" >&2
	exit 1
fi
exec "$real_mktemp" "\$@"
SH
	chmod +x "$shim_dir/mktemp"

	local guard_tmp="$repository/guard-tmp"
	mkdir -p "$guard_tmp"
	local status=0
	run_guard_with_env "$repository" "$base" "$head" "$guard_tmp" "$shim_dir" || status=$?
	[[ "$status" -ne 0 ]] ||
		die "second mktemp failure should fail closed with a non-zero status
$guard_output"
	assert_output_contains "failed to create temporary file for python output"
	[[ -f "$count_file" ]] && [[ "$(cat "$count_file")" -ge 2 ]] ||
		die "guard did not reach the second mktemp call"
	assert_guard_tmp_empty "$guard_tmp"
}

test_python_failure_cleans_temp_files_via_trap() {
	local repository="$1/python-failure"
	setup_repo "$repository"
	commit_file "$repository" alicloud/service/adb/service.go \
		$'package adb\n\nfunc existing() {}' "base"
	local base head
	base="$(git -C "$repository" rev-parse HEAD)"

	commit_file "$repository" alicloud/service/adb/resource_new.go \
		$'package adb\n\nfunc existing() {\n\t_ = helper.NeedRetry(err)\n}' "head"
	head="$(git -C "$repository" rev-parse HEAD)"

	local shim_dir="$repository/shim-bin"
	mkdir -p "$shim_dir"
	cat >"$shim_dir/python3" <<'SH'
#!/usr/bin/env bash
echo "python3: forced failure for test" >&2
exit 7
SH
	chmod +x "$shim_dir/python3"

	local guard_tmp="$repository/guard-tmp"
	mkdir -p "$guard_tmp"
	local status=0
	run_guard_with_env "$repository" "$base" "$head" "$guard_tmp" "$shim_dir" || status=$?
	[[ "$status" -eq 7 ]] ||
		die "forced python3 failure should propagate exit 7, got $status
$guard_output"
	assert_guard_tmp_empty "$guard_tmp"
}

test_signal_cleanup_removes_temp_files() {
	local repository="$1/signal-cleanup"
	setup_repo "$repository"
	commit_file "$repository" alicloud/service/adb/service.go \
		$'package adb\n\nfunc existing() {}' "base"
	local base head
	base="$(git -C "$repository" rev-parse HEAD)"

	commit_file "$repository" alicloud/service/adb/resource_new.go \
		$'package adb\n\nfunc existing() {\n\t_ = helper.NeedRetry(err)\n}' "head"
	head="$(git -C "$repository" rev-parse HEAD)"

	local shim_dir="$repository/shim-bin"
	local signal
	for signal in TERM INT; do
		mkdir -p "$shim_dir"
		cat >"$shim_dir/python3" <<SH
#!/usr/bin/env bash
kill -$signal "\$PPID"
exit 143
SH
		chmod +x "$shim_dir/python3"

		local guard_tmp="$repository/guard-tmp-$signal"
		mkdir -p "$guard_tmp"
		local status=0
		run_guard_with_env "$repository" "$base" "$head" "$guard_tmp" "$shim_dir" || status=$?
		[[ "$status" -ne 0 ]] ||
			die "guard terminated by SIG$signal should exit non-zero
$guard_output"
		assert_guard_tmp_empty "$guard_tmp"
	done
}

test_retry_changes() {
	local repository="$1/changes" path=alicloud/service/adb/service.go base head
	setup_repo "$repository"
	local before='package adb
func create() {
	retry.RetryContext(ctx, timeout, func() *retry.RetryError {
		request["Zone"] = zone
		if retryCount >= 3 {
			return nil
		}
		return nil
	})
}'
	commit_file "$repository" "$path" "$before" base
	base="$(git -C "$repository" rev-parse HEAD)"
	local decision
	# #11651 and #11639: adding exceptions or counters to an existing loop.
	for decision in 'if errs.IsExpectedErrors(err, []string{"InternalError"}) { return retry.RetryableError(err) }' \
		'retryCount++' 'if errs.NoCodeRegexRetry(err) { return nil }'; do
		commit_file "$repository" "$path" "${before/zone/zone; $decision}" decision
		head="$(git -C "$repository" rev-parse HEAD)"
		if run_guard "$repository" "$base" "$head"; then die "accepted $decision"; fi
		assert_output_contains "legacy retry decision changed"
		if [[ "$decision" == *NoCodeRegexRetry* ]]; then assert_output_contains "deprecated retry predicate"; fi
	done
	commit_file "$repository" "$path" "$(sed '/if retryCount/,/}/d' <<<"$before")" deletion
	head="$(git -C "$repository" rev-parse HEAD)"
	if run_guard "$repository" "$base" "$head"; then die "accepted removed limit"; fi
	assert_output_contains "legacy retry decision changed"

	local request
	request="$(sed 's/= zone/= otherZone; log.Print("retryCount++")/; s/3 {/3 { \/\/ limit/' <<<"$before")"
	commit_file "$repository" "$path" "$request" request
	head="$(git -C "$repository" rev-parse HEAD)"
	run_guard "$repository" "$base" "$head" || die "request field flagged $guard_output"

	git -C "$repository" mv "$path" alicloud/service/adb/moved.go
	commit_file "$repository" alicloud/service/adb/moved.go "${before/zone/zone; retryCount++}" rename
	head="$(git -C "$repository" rev-parse HEAD)"
	if run_guard "$repository" "$base" "$head"; then die "missed rename"; fi
	assert_output_contains "legacy retry decision changed"
}

test_policy_limits() {
	local repository="$1/limits" path=alicloud/service/adb/service.go base head
	setup_repo "$repository"
	commit_file "$repository" "$path" 'package adb' base
	base="$(git -C "$repository" rev-parse HEAD)"
	commit_file "$repository" "$path" 'package adb
func create() {
	p.WithExtraCodes(
		"InternalError",
	)
	p.WithExtraRetryable(func(err error) bool {
		return matches(err, "SocketTimeout.Exception")
	})
	p.MaxServer5xxRetries = helper.RetryUnlimited
	p = helper.RetryPolicy{MaxServer5xxRetries: -42}
}' limits
	head="$(git -C "$repository" rev-parse HEAD)"
	if run_guard "$repository" "$base" "$head"; then die "accepted unbounded policy"; fi
	assert_output_contains "bounded retry code InternalError"
	assert_output_contains "bounded retry code SocketTimeout.Exception"
	assert_output_contains "service.go:9: MaxServer5xxRetries"
	assert_output_contains "service.go:10: MaxServer5xxRetries"
}

test_retry_guard_edge_cases() {
	local repository="$1/edge-cases" path=alicloud/service/adb/service.go base head
	setup_repo "$repository"
	local before='package adb
func create() {
	retry.RetryContext(ctx, timeout, func() *retry.RetryError {
		request["Zone"] = zone
		if errs.IsExpectedErrors(err, []string{"http://example.com"}) {
			return retry.RetryableError(err)
		}
		return nil
	})
}'
	commit_file "$repository" "$path" "$before" base
	base="$(git -C "$repository" rev-parse HEAD)"

	# Non-retry counters, generic comparisons, and comment-only edits on URL literals must pass.
	local benign
	benign="$(sed 's/= zone/= otherZone; pageCount++; if totalItems > 3 { _ = pageCount }/; s|"http://example.com"}) {|"http://example.com"}) { // doc|' <<<"$before")"
	commit_file "$repository" "$path" "$benign" benign
	head="$(git -C "$repository" rev-parse HEAD)"
	run_guard "$repository" "$base" "$head" || die "benign legacy loop edit flagged
$guard_output"

	# Pure rename with benign edit must pass (only target file hunks counted, diff headers skipped).
	git -C "$repository" mv "$path" alicloud/service/adb/moved.go
	commit_file "$repository" alicloud/service/adb/moved.go "$benign" moved
	head="$(git -C "$repository" rev-parse HEAD)"
	run_guard "$repository" "$base" "$head" || die "benign rename flagged
$guard_output"

	# Large diff (>140 KiB) must not hit Linux MAX_ARG_STRLEN / E2BIG.
	local large_file="$repository/alicloud/service/adb/large.go"
	{
		echo "package adb"
		echo "func large() {"
		awk 'BEGIN { for (i = 0; i < 3000; i++) printf "\t_ = \"padding-line-%04d-xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx\"\n", i }'
		echo "}"
	} >"$large_file"
	git -C "$repository" add alicloud/service/adb/large.go
	git -C "$repository" commit -qm "large"
	head="$(git -C "$repository" rev-parse HEAD)"
	run_guard "$repository" "$base" "$head" || die "large diff failed guard
$guard_output"
}

tmp_dir="$(mktemp -d)"
trap 'rm -rf "$tmp_dir"' EXIT

test_new_file_with_legacy_patterns_is_rejected "$tmp_dir"
test_appended_method_in_existing_service_file_is_rejected "$tmp_dir"
test_untouched_legacy_lines_in_modified_file_are_accepted "$tmp_dir"
test_ignore_comment_and_test_files_and_comments_are_accepted "$tmp_dir"
test_github_actions_annotations "$tmp_dir"
test_permission_codes_in_notfound_checks_are_rejected "$tmp_dir"
test_permission_codes_outside_notfound_and_ignored_are_accepted "$tmp_dir"
test_write_path_retry_without_ctx_guard_is_rejected "$tmp_dir"
test_write_path_retry_with_ctx_guard_or_read_path_is_accepted "$tmp_dir"
test_legacy_retry_loop_is_rejected "$tmp_dir"
test_untouched_legacy_retry_loop_is_accepted "$tmp_dir"
test_multiline_rpc_auto_retry_is_rejected "$tmp_dir"
test_multiline_rpc_no_retry_is_accepted "$tmp_dir"
test_ignored_retry_loop_is_accepted "$tmp_dir"
test_large_added_text_with_violation_is_rejected "$tmp_dir"
test_large_added_text_compliant_is_accepted "$tmp_dir"
test_large_added_text_ignore_and_mixed_files "$tmp_dir"
test_invalid_range_and_empty_added_lines_exit_codes "$tmp_dir"
test_second_mktemp_failure_cleans_first_temp_file "$tmp_dir"
test_python_failure_cleans_temp_files_via_trap "$tmp_dir"
test_signal_cleanup_removes_temp_files "$tmp_dir"
test_retry_changes "$tmp_dir"
test_policy_limits "$tmp_dir"
test_retry_guard_edge_cases "$tmp_dir"

echo "retry-policy-guard tests: all passed"
