#!/usr/bin/env bash

# Guard the retry-policy boundary on master: newly added production Go code
# under alicloud/ must use helper.RetryWithPolicy with SDK autoRetry disabled
# instead of introducing legacy unbounded 5xx retries or double-layer retries.
#
# The check inspects only lines ADDED by the change range (matching
# scripts/ci/test-framework-guard.sh), so untouched legacy code remains
# editable while both new files and new methods added to existing service.go
# files are enforced.
#
# Escape hatch for mechanical moves of legacy code (requires CR review):
# append `// retry-guard:ignore <reason>` to the offending line.
#
# Usage: DIFF_BASE=<sha> DIFF_HEAD=<sha> retry-policy-guard.sh
#
# When DIFF_BASE/DIFF_HEAD are unset and RETRY_POLICY_GUARD_AUTO_RANGE=true,
# the range is resolved against origin/${GITHUB_BASE_REF:-master}.

set -euo pipefail

die() {
	echo "retry-policy-guard: $*" >&2
	exit 2
}

resolve_commit() {
	local name="$1"
	local value="$2"
	local resolved

	[[ "$value" =~ ^[0-9a-f]{40}$ ]] ||
		die "$name is not a valid commit"
	if ! resolved="$(git rev-parse --verify "${value}^{commit}" 2>/dev/null)"; then
		die "$name is not a valid commit"
	fi
	printf '%s\n' "$resolved"
}

if [[ -z "${DIFF_BASE:-}" || -z "${DIFF_HEAD:-}" ]]; then
	[[ "${RETRY_POLICY_GUARD_AUTO_RANGE:-false}" == "true" ]] ||
		die "DIFF_BASE and DIFF_HEAD are required (or set RETRY_POLICY_GUARD_AUTO_RANGE=true)"

	if [[ "$(git rev-parse --is-shallow-repository)" == "true" ]]; then
		git fetch --no-tags --unshallow origin ||
			die "failed to fetch complete history"
	fi
	base_ref="origin/${GITHUB_BASE_REF:-master}"
	base_tip="$(git rev-parse --verify "${base_ref}^{commit}" 2>/dev/null)" ||
		die "base branch is unavailable: $base_ref"
	head_tip="$(git rev-parse --verify 'HEAD^{commit}' 2>/dev/null)" ||
		die "HEAD is not a valid commit"
	DIFF_BASE="$(git merge-base "$base_tip" "$head_tip")" ||
		die "base branch and HEAD do not have a common ancestor"
	DIFF_HEAD="$head_tip"
fi

diff_base="$(resolve_commit DIFF_BASE "$DIFF_BASE")"
diff_head="$(resolve_commit DIFF_HEAD "$DIFF_HEAD")"
git merge-base --is-ancestor "$diff_base" "$diff_head" ||
	die "DIFF_BASE must be an ancestor of DIFF_HEAD"

violations=0

emit_violation() {
	local file="$1" lineno="$2" message="$3"

	if [[ "${GITHUB_ACTIONS:-}" == "true" ]]; then
		echo "::error file=${file},line=${lineno},title=retry-policy-guard::${message}"
		echo "retry-policy-guard: ${file}:${lineno}: ${message}"
	else
		echo "retry-policy-guard: ${file}:${lineno}: ${message}"
	fi
	violations=$((violations + 1))
}

check_file() {
	local file="$1"
	local added_lines added lineno line_text code_text

	[[ "$file" == alicloud/*.go ]] || return 0
	[[ "$file" != *_test.go ]] || return 0
	[[ "$file" != "alicloud/helper/retry.go" ]] || return 0
	[[ "$file" != "alicloud/client/client.go" ]] || return 0
	[[ "$file" != "alicloud/connectivity/client.go" ]] || return 0
	[[ -f "$file" ]] || return 0

	added_lines="$(git diff --unified=0 "$diff_base" "$diff_head" -- "$file" |
		awk '/^\+\+\+/ { next }
			/^@@/ { match($0, /\+[0-9]+/); n = substr($0, RSTART + 1, RLENGTH - 1) + 0; next }
			/^\+/ { printf "%d %s\n", n, substr($0, 2); n++ }')" || true
	[[ -n "$added_lines" ]] || return 0

	while IFS= read -r added; do
		[[ -n "$added" ]] || continue
		lineno="${added%% *}"
		line_text="${added#* }"

		# Skip pure comment lines.
		if grep -Eq '^[[:space:]]*//' <<<"$line_text"; then
			continue
		fi

		# Allow explicit audited opt-out with a non-empty reason.
		if grep -Eq '//[[:space:]]*retry-guard:ignore[[:space:]]+[^[:space:]]' <<<"$line_text"; then
			continue
		fi

		# Strip trailing inline comments so doc remarks do not trigger code rules.
		code_text="${line_text%%//*}"

		# R1: Legacy unbounded retry helpers.
		if grep -Eq '(^|[^A-Za-z0-9_])helper\.NeedRetry[[:space:]]*\(' <<<"$code_text"; then
			emit_violation "$file" "$lineno" \
				"deprecated retry predicate: helper.NeedRetry(...) -> use helper.RetryWithPolicy with DefaultReadPolicy/DefaultWritePolicy/NonIdempotentWritePolicy"
		fi
		if grep -Eq '(^|[^A-Za-z0-9_])helper\.RetryRpcPost[[:space:]]*\(' <<<"$code_text"; then
			emit_violation "$file" "$lineno" \
				"deprecated retry wrapper: helper.RetryRpcPost(...) -> use helper.RetryWithPolicy with autoRetry=false"
		fi

		# R2: SDK autoRetry=true on RPC/ROA/Do calls causes double-layer retry amplification.
		if grep -Eq '\.RpcPost[[:space:]]*\([^)]*,[[:space:]]*true[[:space:]]*\)' <<<"$code_text"; then
			emit_violation "$file" "$lineno" \
				"SDK double-retry enabled: RpcPost(..., true) -> pass autoRetry=false and wrap with helper.RetryWithPolicy"
		fi
		if grep -Eq '\.RpcPostWithEndpoint[[:space:]]*\([^)]*,[[:space:]]*true[[:space:]]*,' <<<"$code_text"; then
			emit_violation "$file" "$lineno" \
				"SDK double-retry enabled: RpcPostWithEndpoint(..., true, ...) -> pass autoRetry=false and wrap with helper.RetryWithPolicy"
		fi
		if grep -Eq '\.Roa(Post|Put|Delete|Patch)(WithApiName)?[[:space:]]*\([^)]*,[[:space:]]*true[[:space:]]*\)' <<<"$code_text"; then
			emit_violation "$file" "$lineno" \
				"SDK double-retry enabled: Roa*(..., true) -> pass autoRetry=false and wrap with helper.RetryWithPolicy"
		fi
		if grep -Eq '\.Do[[:space:]]*\([^)]*,[[:space:]]*true[[:space:]]*\)' <<<"$code_text"; then
			emit_violation "$file" "$lineno" \
				"SDK double-retry enabled: Do(..., true) -> pass autoRetry=false and wrap with helper.RetryWithPolicy"
		fi

		# R3: GET helpers that hardcode SDK autoRetry=true.
		if grep -Eq '\.RpcGet[[:space:]]*\(' <<<"$code_text"; then
			emit_violation "$file" "$lineno" \
				"hardcoded SDK auto-retry: RpcGet(...) -> use RpcGetNoRetry(...) inside helper.RetryWithPolicy"
		fi
		if grep -Eq '\.RoaGet[[:space:]]*\(' <<<"$code_text"; then
			emit_violation "$file" "$lineno" \
				"hardcoded SDK auto-retry: RoaGet(...) -> use RoaGetNoRetry(...) inside helper.RetryWithPolicy"
		fi
		if grep -Eq '\.RoaGetWithApiName[[:space:]]*\(' <<<"$code_text"; then
			emit_violation "$file" "$lineno" \
				"hardcoded SDK auto-retry: RoaGetWithApiName(...) -> use RoaGetWithApiNameNoRetry(...) inside helper.RetryWithPolicy"
		fi
	done <<<"$added_lines"
}

changed_files="$(git diff --name-only --diff-filter=MA "$diff_base" "$diff_head")"
if [[ -n "$changed_files" ]]; then
	while IFS= read -r changed_file; do
		[[ -n "$changed_file" ]] && check_file "$changed_file"
	done <<<"$changed_files"
fi

if ((violations > 0)); then
	echo "retry-policy-guard: ${violations} legacy or double-retry pattern(s) introduced."
	echo "        Use helper.RetryWithPolicy with DefaultReadPolicy()/DefaultWritePolicy()/NonIdempotentWritePolicy(),"
	echo "        pass autoRetry=false on RpcPost/Roa*/Do calls, and use RpcGetNoRetry/RoaGetNoRetry for GET calls."
	exit 1
fi

echo "retry-policy-guard: no legacy or double-retry usage found"
