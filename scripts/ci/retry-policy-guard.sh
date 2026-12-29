#!/usr/bin/env bash

# Guard the retry-policy and error-classification boundary on master: newly
# added production Go code under alicloud/ must use helper.RetryWithPolicy
# with SDK autoRetry disabled instead of introducing legacy unbounded 5xx
# retries or double-layer retries, must not introduce retry.Retry loops,
# must not mix 403/permission-denied codes into NotFound checks, and must
# guard write-path RetryWithPolicy calls against pre-cancelled contexts.
# autoRetry=true is detected on the full call expression, so a call split
# across lines is judged by its final boolean argument.
#
# Check additions and retry decisions removed from surviving legacy loops.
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

temp_py_out=""
temp_changes_file=""
cleanup_temp_files() {
	[[ -z "$temp_py_out" ]] || rm -f "$temp_py_out"
	[[ -z "$temp_changes_file" ]] || rm -f "$temp_changes_file"
	temp_py_out=""
	temp_changes_file=""
}
on_signal() {
	cleanup_temp_files
	exit "$1"
}
trap cleanup_temp_files EXIT
trap 'on_signal 130' INT
trap 'on_signal 143' TERM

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
	local file="$1" old_file="$2"
	local added lineno line_text code_text

	[[ "$file" == alicloud/*.go ]] || return 0
	[[ "$file" != *_test.go ]] || return 0
	[[ "$file" != "alicloud/helper/retry.go" ]] || return 0
	[[ "$file" != "alicloud/client/client.go" ]] || return 0
	[[ -f "$file" ]] || return 0

	local changes_file
	changes_file="$(mktemp)" || die "failed to create temporary file for diff lines"
	temp_changes_file="$changes_file"
	git -c core.quotePath=false diff --unified=0 "$diff_base" "$diff_head" -- "$old_file" "$file" |
		awk -v target="b/$file" '
			/^diff --git / { in_target = 0; n = 0; next }
			/^--- / { next }
			/^\+\+\+ / { in_target = (substr($0, 5) == target); n = 0; next }
			/^@@/ && in_target {
				match($0, /\+[0-9]+(,[0-9]+)?/)
				split(substr($0, RSTART + 1, RLENGTH - 1), h, ",")
				n = h[1] + 0
				count = h[2] == "" ? 1 : h[2] + 0
				if (!count) n++
				anchor = n
				next
			}
			/^-/ && in_target && n {
				printf "-%d %s\n", anchor, substr($0, 2)
				if (anchor < n + count - 1) anchor++
			}
			/^\+/ && in_target && n { printf "%d %s\n", n, substr($0, 2); n++ }' >"$changes_file"
	if [[ ! -s "$changes_file" ]]; then
		rm -f "$changes_file"
		temp_changes_file=""
		return 0
	fi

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
		# Checked in the Python pass below, which resolves multi-line calls; a
		# per-line regex misses `RpcPost(` ... `true` split across lines.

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
	done < <(grep -v '^-' "$changes_file" || true)

	# R4 & R5: Context-aware diff checks for added lines in this file:
	#   R4: Permission-denied error codes (Forbidden/AccessDenied/NoPermission/Unauthorized)
	#       must not be mixed into NotFound slices or NotFound checks.
	#   R5: Write-path helper.RetryWithPolicy/helper.Retry calls with a cancellable ctx
	#       must guard against pre-cancelled contexts (ctx.Err()/ctx.Done() before or
	#       inside the closure, or a *WithContext transport call).
	local py_out py_lineno py_msg
	py_out="$(mktemp)" || die "failed to create temporary file for python output"
	temp_py_out="$py_out"
	python3 - "$file" "$changes_file" >"$py_out" <<'PY'
import re
import sys

file_path = sys.argv[1]
with open(sys.argv[2], "r", encoding="utf-8", errors="replace") as changes_fh:
    added_raw = changes_fh.read()

added_linenos = set()
deleted = []
for entry in added_raw.splitlines():
    if not entry.strip():
        continue
    parts = entry.split(" ", 1)
    if parts[0].isdigit():
        added_linenos.add(int(parts[0]))
    elif parts[0].startswith("-"):
        deleted.append((-int(parts[0]), parts[1]))

with open(file_path, "r", encoding="utf-8", errors="replace") as f:
    source = f.read()

raw_lines = source.splitlines()
line_offsets = []
offset = 0
for raw in raw_lines:
    line_offsets.append(offset)
    offset += len(raw) + 1


def offset_to_line(pos):
    lo, hi = 0, len(line_offsets) - 1
    while lo <= hi:
        mid = (lo + hi) // 2
        if line_offsets[mid] <= pos:
            lo = mid + 1
        else:
            hi = mid - 1
    return hi + 1


def has_ignore(lineno):
    if 1 <= lineno <= len(raw_lines):
        return bool(re.search(r"//\s*retry-guard:ignore\s+\S", raw_lines[lineno - 1]))
    return False


# Scan source once: produce comment-stripped code (preserving newlines/offsets),
# structural code (comments AND string/rune literals blanked for brace/paren matching),
# and string literals grouped by 1-based line number.
n = len(source)
code_chars = list(source)
struct_chars = list(source)
strings_by_line = {}

i = 0
line_no = 1
while i < n:
    ch = source[i]
    if ch == "\n":
        line_no += 1
        i += 1
        continue
    if ch == "/" and i + 1 < n and source[i + 1] == "/":
        while i < n and source[i] != "\n":
            code_chars[i] = " "
            struct_chars[i] = " "
            i += 1
        continue
    if ch == "/" and i + 1 < n and source[i + 1] == "*":
        code_chars[i] = " "
        struct_chars[i] = " "
        code_chars[i + 1] = " "
        struct_chars[i + 1] = " "
        i += 2
        while i < n:
            if source[i] == "*" and i + 1 < n and source[i + 1] == "/":
                code_chars[i] = " "
                struct_chars[i] = " "
                code_chars[i + 1] = " "
                struct_chars[i + 1] = " "
                i += 2
                break
            if source[i] == "\n":
                line_no += 1
            else:
                code_chars[i] = " "
                struct_chars[i] = " "
            i += 1
        continue
    if ch == '"':
        start = i
        start_line = line_no
        struct_chars[i] = " "
        i += 1
        while i < n:
            c = source[i]
            if c == "\\" and i + 1 < n:
                struct_chars[i] = " "
                struct_chars[i + 1] = " "
                i += 2
                continue
            if c == "\n":
                line_no += 1
                i += 1
                break
            struct_chars[i] = " "
            i += 1
            if c == '"':
                break
        lit = source[start + 1 : i - 1] if i > start + 1 else ""
        strings_by_line.setdefault(start_line, []).append((start, i, lit))
        continue
    if ch == "`":
        start = i
        start_line = line_no
        struct_chars[i] = " "
        i += 1
        while i < n:
            c = source[i]
            if c == "\n":
                line_no += 1
            else:
                struct_chars[i] = " "
            i += 1
            if c == "`":
                break
        lit = source[start + 1 : i - 1] if i > start + 1 else ""
        strings_by_line.setdefault(start_line, []).append((start, i, lit))
        continue
    if ch == "'":
        struct_chars[i] = " "
        i += 1
        while i < n:
            c = source[i]
            if c == "\\" and i + 1 < n:
                struct_chars[i] = " "
                struct_chars[i + 1] = " "
                i += 2
                continue
            if c == "\n":
                line_no += 1
                i += 1
                break
            struct_chars[i] = " "
            i += 1
            if c == "'":
                break
        continue
    i += 1

code_src = "".join(code_chars)
struct_src = "".join(struct_chars)
code_lines = code_src.splitlines()
struct_lines = struct_src.splitlines()


def find_matching(text, open_pos, open_ch, close_ch):
    depth = 0
    for idx in range(open_pos, len(text)):
        c = text[idx]
        if c == open_ch:
            depth += 1
        elif c == close_ch:
            depth -= 1
            if depth == 0:
                return idx
    return -1


# Index top-level functions: (name, start_line, body_open_line, end_line)
FUNC_HEADER_RE = re.compile(
    r"^func\s+(?:\([^)]*\)\s*)?([A-Za-z_][A-Za-z0-9_]*)\s*(?:\[[^\]]*\])?\s*\("
)
functions = []
brace_depth = 0
for idx, sline in enumerate(struct_lines):
    lineno = idx + 1
    if brace_depth == 0:
        m = FUNC_HEADER_RE.match(sline)
        if m:
            fname = m.group(1)
            open_pos = struct_src.find("{", line_offsets[idx])
            if open_pos != -1:
                close_pos = find_matching(struct_src, open_pos, "{", "}")
                if close_pos != -1:
                    functions.append(
                        (fname, lineno, offset_to_line(open_pos), offset_to_line(close_pos))
                    )
    brace_depth += sline.count("{") - sline.count("}")
    if brace_depth < 0:
        brace_depth = 0


def enclosing_func(lineno):
    for fn in functions:
        if fn[1] <= lineno <= fn[3]:
            return fn
    return None


# --- R4: Permission-denied error codes mixed into NotFound checks/slices ---
PERM_CODE_RE = re.compile(r"(Forbidden|AccessDenied|NoPermission|Unauthorized)", re.IGNORECASE)
NOT_FOUND_IDENT_RE = re.compile(r"notfound", re.IGNORECASE)
NOT_FOUND_CODE_RE = re.compile(r"(?:NotFound|NotExist)", re.IGNORECASE)
NOT_FOUND_BODY_RE = re.compile(
    r"\b(?:NotFoundErr|NotFoundMsg|NotFoundError|GetNotFoundError|GetNotFoundMessage|RemoveResource)\b"
    r'|\.\s*SetId\s*\(\s*""\s*\)'
)
NOT_FOUND_DECL_RE = re.compile(
    r"(?:\b(?:var|const)\s+)?[A-Za-z0-9_]*notfound[A-Za-z0-9_]*\s*(?:=|:=|\[\s*\]string\b)",
    re.IGNORECASE,
)


def is_notfound_context(lineno):
    fn = enclosing_func(lineno)
    if fn and NOT_FOUND_IDENT_RE.search(fn[0]):
        return True

    # Inspect statement / enclosing slice or if-condition context around lineno.
    start_idx = max(0, lineno - 1)
    line_code = code_lines[start_idx] if start_idx < len(code_lines) else ""

    # 1. Direct NotFound variable/slice declaration or NotFoundError on same line.
    if NOT_FOUND_DECL_RE.search(line_code) or "NotFoundError" in line_code:
        return True

    # 2. Look backwards for an unclosed composite literal / var declaration / if header.
    #    Track unbalanced { and ( walking backwards from line start.
    pos = line_offsets[start_idx]
    search_floor = line_offsets[fn[1] - 1] if fn else max(0, pos - 4000)

    # Walk backwards to find enclosing unclosed '{' or '('.
    bal_brace = 0
    bal_paren = 0
    enclosing_open_positions = []
    for k in range(pos - 1, search_floor - 1, -1):
        c = struct_src[k]
        if c == "}":
            bal_brace += 1
        elif c == "{":
            if bal_brace == 0:
                enclosing_open_positions.append(("{", k))
            else:
                bal_brace -= 1
        elif c == ")":
            bal_paren += 1
        elif c == "(":
            if bal_paren == 0:
                enclosing_open_positions.append(("(", k))
            else:
                bal_paren -= 1

    # Check if any enclosing '{' belongs to a *NotFound* slice/var literal.
    for kind, open_k in enclosing_open_positions:
        open_ln = offset_to_line(open_k)
        hdr = code_lines[open_ln - 1]
        if kind == "{" and NOT_FOUND_DECL_RE.search(hdr):
            return True
        if kind == "(" and "NotFoundError" in hdr:
            return True

    # Check if lineno is inside an IsExpectedErrors(...) call or an `if ... {` condition.
    # Find the earliest enclosing '(' or the current line's IsExpectedErrors / if.
    stmt_start_ln = lineno
    for kind, open_k in enclosing_open_positions:
        open_ln = offset_to_line(open_k)
        # Only step out through parens or []string{...} literals inside a condition.
        if kind == "(" or (kind == "{" and "[]string" in code_lines[open_ln - 1]):
            stmt_start_ln = min(stmt_start_ln, open_ln)
        else:
            break

    # Find end of the statement / if-header line (the '{' that opens the if-body, if any).
    stmt_start_pos = line_offsets[stmt_start_ln - 1]
    # Walk forward from stmt_start_pos to find the end of the condition/statement.
    # For `if ... {`, find the '{' at paren_depth == 0 that is NOT preceded by `[]string`.
    p_depth = 0
    b_depth = 0
    if_body_open = -1
    stmt_end_pos = len(code_src)
    line_end_after_target = (
        line_offsets[lineno] if lineno < len(line_offsets) else len(code_src)
    )
    in_if = bool(re.match(r"^\s*(?:}\s*else\s+)?if\b", code_lines[stmt_start_ln - 1]))
    for k in range(stmt_start_pos, min(len(struct_src), stmt_start_pos + 2000)):
        c = struct_src[k]
        if c == "(":
            p_depth += 1
        elif c == ")":
            p_depth = max(0, p_depth - 1)
        elif c == "{":
            if in_if and p_depth == 0 and b_depth == 0:
                if_body_open = k
                stmt_end_pos = k
                break
            b_depth += 1
        elif c == "}":
            b_depth = max(0, b_depth - 1)
        elif c == "\n" and not in_if and p_depth == 0 and b_depth == 0 and k >= line_end_after_target - 1:
            stmt_end_pos = k
            break

    header_code = code_src[stmt_start_pos:stmt_end_pos]
    if NOT_FOUND_DECL_RE.search(header_code) or "NotFoundError" in header_code:
        return True

    if "IsExpectedErrors" in header_code:
        # Collect all string literals inside this IsExpectedErrors statement header.
        hdr_start_ln = offset_to_line(stmt_start_pos)
        hdr_end_ln = offset_to_line(max(stmt_start_pos, stmt_end_pos - 1))
        for ln in range(hdr_start_ln, hdr_end_ln + 1):
            for _, _, lit in strings_by_line.get(ln, []):
                if NOT_FOUND_CODE_RE.search(lit):
                    return True
        # Check the if-body for explicit NotFound handling.
        if if_body_open != -1:
            if_body_close = find_matching(struct_src, if_body_open, "{", "}")
            if if_body_close != -1:
                body_code = code_src[if_body_open : if_body_close + 1]
                if NOT_FOUND_BODY_RE.search(body_code):
                    return True

    return False


for lineno in sorted(added_linenos):
    if has_ignore(lineno):
        continue
    lits = strings_by_line.get(lineno, [])
    if not lits:
        continue
    perm_matches = []
    for _, _, lit in lits:
        if PERM_CODE_RE.search(lit) and lit not in perm_matches:
            perm_matches.append(lit)
    if perm_matches and is_notfound_context(lineno):
        joined = ", ".join(f'"{m}"' for m in perm_matches)
        print(
            f"{lineno}\tpermission error code ({joined}) mixed into NotFound check: "
            "403/permission denials must fail instead of being treated as resource absence"
        )


# --- R5: Write-path helper.RetryWithPolicy / helper.Retry missing pre-call ctx.Err() ---
RETRY_CALL_RE = re.compile(
    r"(?<![A-Za-z0-9_])helper\.Retry(?:WithPolicy)?\s*(?:\[[^\]]*\])?\s*\("
)
WRITE_POLICY_RE = re.compile(r"\b(?:DefaultWritePolicy|NonIdempotentWritePolicy|WritePolicy)\b")
READ_POLICY_RE = re.compile(r"\bDefaultReadPolicy\b")
WRITE_FUNC_RE = re.compile(
    r"^(?:Create|Update|Delete)$|(?:^|[^a-z])(?:Create|Update|Delete)(?:$|[^a-z])|^(?:create|update|delete)[A-Z_]"
)
CTX_CHECK_RE = re.compile(r"\b[A-Za-z_][A-Za-z0-9_]*\.(?:Err|Done)\s*\(\s*\)")
WITH_CONTEXT_CALL_RE = re.compile(r"\b[A-Za-z_][A-Za-z0-9_]*WithContext\s*\(")
NON_CANCELLABLE_CTX_RE = re.compile(r"^(?:context\.(?:Background|TODO)\s*\(\s*\)|nil)$")


def split_top_level_args(args_code, args_struct):
    args = []
    start = 0
    dp = db = dk = 0
    for idx, ch in enumerate(args_struct):
        if ch == "(":
            dp += 1
        elif ch == ")":
            dp -= 1
        elif ch == "{":
            db += 1
        elif ch == "}":
            db -= 1
        elif ch == "[":
            dk += 1
        elif ch == "]":
            dk -= 1
        elif ch == "," and dp == 0 and db == 0 and dk == 0:
            args.append(args_code[start:idx].strip())
            start = idx + 1
    tail = args_code[start:].strip()
    if tail:
        args.append(tail)
    return args


for lineno in sorted(added_linenos):
    if has_ignore(lineno):
        continue
    if lineno < 1 or lineno > len(code_lines):
        continue
    line_code = code_lines[lineno - 1]
    for m in RETRY_CALL_RE.finditer(line_code):
        open_paren = line_offsets[lineno - 1] + m.end() - 1
        close_paren = find_matching(struct_src, open_paren, "(", ")")
        if close_paren == -1:
            continue
        call_code = code_src[open_paren + 1 : close_paren]
        call_struct = struct_src[open_paren + 1 : close_paren]
        args = split_top_level_args(call_code, call_struct)
        if not args:
            continue
        ctx_arg = args[0]
        if NON_CANCELLABLE_CTX_RE.match(ctx_arg):
            continue

        fn = enclosing_func(lineno)
        is_write_policy = bool(WRITE_POLICY_RE.search(call_code))
        is_write_func = (
            fn is not None
            and bool(WRITE_FUNC_RE.search(fn[0]))
            and not bool(READ_POLICY_RE.search(call_code))
        )
        if not (is_write_policy or is_write_func):
            continue

        # Safe if the call/closure itself checks ctx.Err()/ctx.Done() or calls *WithContext(...).
        if CTX_CHECK_RE.search(call_code) or WITH_CONTEXT_CALL_RE.search(call_code):
            continue

        # Safe if the enclosing function already guards ctx.Err()/ctx.Done() before this call,
        # or if the passed callback identifier was constructed with *WithContext / ctx.Err().
        guarded = False
        if fn is not None:
            prefix_code = code_src[line_offsets[fn[2] - 1] : line_offsets[lineno - 1]]
            if CTX_CHECK_RE.search(prefix_code):
                guarded = True
            elif len(args) >= 4 and re.fullmatch(r"[A-Za-z_][A-Za-z0-9_]*", args[3]):
                cb_name = args[3]
                if re.search(rf"\b{re.escape(cb_name)}\s*:?=\s*func\b", prefix_code) and WITH_CONTEXT_CALL_RE.search(prefix_code):
                    guarded = True

        if not guarded:
            print(
                f"{lineno}\twrite-path helper.RetryWithPolicy missing pre-call ctx.Err() guard: "
                "check if err := ctx.Err(); err != nil before calling or inside the closure "
                "(or use *WithContext) to prevent sending a write on a pre-cancelled context"
            )

# --- R2: SDK autoRetry=true including calls split across lines ---
RPC_TRUE_CALL_RE = re.compile(
    r"\.(RpcPostWithEndpoint|RpcPost|RoaPostWithApiName|RoaPutWithApiName|RoaDeleteWithApiName|"
    r"RoaPatchWithApiName|RoaPost|RoaPut|RoaDelete|RoaPatch|Do)\s*\("
)
RPC_TRUE_MESSAGES = {
    "RpcPost": "SDK double-retry enabled: RpcPost(..., true) -> pass autoRetry=false and wrap with helper.RetryWithPolicy",
    "RpcPostWithEndpoint": "SDK double-retry enabled: RpcPostWithEndpoint(..., true, ...) -> pass autoRetry=false and wrap with helper.RetryWithPolicy",
    "Do": "SDK double-retry enabled: Do(..., true) -> pass autoRetry=false and wrap with helper.RetryWithPolicy",
}
RPC_TRUE_DEFAULT_MESSAGE = "SDK double-retry enabled: Roa*(..., true) -> pass autoRetry=false and wrap with helper.RetryWithPolicy"

reported_true_calls = set()
for match in RPC_TRUE_CALL_RE.finditer(struct_src):
    open_paren = struct_src.find("(", match.start())
    close_paren = find_matching(struct_src, open_paren, "(", ")")
    if close_paren == -1:
        continue
    start_line = offset_to_line(match.start())
    end_line = offset_to_line(close_paren)
    if not any(lineno in added_linenos for lineno in range(start_line, end_line + 1)):
        continue
    if has_ignore(start_line):
        continue
    call_code = code_src[open_paren + 1 : close_paren]
    call_struct = struct_src[open_paren + 1 : close_paren]
    args = split_top_level_args(call_code, call_struct)
    if not args:
        continue
    name = match.group(1)
    auto_retry = args[-2].strip() if name == "RpcPostWithEndpoint" and len(args) >= 2 else args[-1].strip()
    if auto_retry != "true" or start_line in reported_true_calls:
        continue
    reported_true_calls.add(start_line)
    print(f"{start_line}\t{RPC_TRUE_MESSAGES.get(name, RPC_TRUE_DEFAULT_MESSAGE)}")

# R1: check code only, excluding strings and comments.
for ln in sorted(added_linenos):
    if ln <= len(struct_lines) and not has_ignore(ln) and re.search(r"\berrs\.NoCodeRegexRetry\s*\(", struct_lines[ln - 1]):
        print(f"{ln}\tdeprecated retry predicate: errs.NoCodeRegexRetry(...) -> use helper.RetryWithPolicy")

# R6: removed lines are anchored at the first replacement or next surviving line.
decision = re.compile(
    r"\b(?:NeedRetry|NoCodeRegexRetry|IsExpectedErrors?|(?:Non)?RetryableError)\s*\("
    r"|\b\w*(?:retry|retries|attempt)\w*\s*(?:\+\+|--|[-+]=|[<>]=?|[!=]=)", re.I
)


def strip_go_line_comments(line):
    return re.sub(
        r'"(?:\\.|[^"\\])*"|`[^`]*`|//.*|/\*.*?\*/',
        lambda m: m.group(0) if m.group(0)[0] in ('"', '`') else ' ' * len(m.group(0)),
        line,
    ).strip()


for m in re.finditer(r"(?<![\w.])retry\.Retry(?:Context)?\s*\(", struct_src):
    start = offset_to_line(m.start())
    if has_ignore(start):
        continue
    if start in added_linenos:
        print(f"{start}\tlegacy retry loop: retry.Retry(...) -> use helper.RetryWithPolicy")
        continue
    end = find_matching(struct_src, m.end() - 1, "(", ")")
    if end < 0:
        continue
    last = offset_to_line(end)
    touched = {ln for ln in added_linenos if start < ln <= last and not has_ignore(ln)
               and decision.search(struct_lines[ln - 1])}
    for ln, line in deleted:
        if not start < ln <= last or has_ignore(ln):
            continue
        old = re.sub(r'//.*|/\*.*?\*/|"(?:\\.|[^"\\])*"|`[^`]*`', ' ', line)
        if decision.search(old):
            if ln in added_linenos and strip_go_line_comments(line) == code_lines[ln - 1].strip():
                touched.discard(ln)
            else:
                touched.add(ln)
    if touched:
        print(f"{min(touched)}\tlegacy retry decision changed: migrate to helper.RetryWithPolicy")

# R7: inspect literal positions inside the full call, including nested predicates.
for m in re.finditer(r"\bWithExtra(?:Codes|Retryable)\s*\(", struct_src):
    end = find_matching(struct_src, m.end() - 1, "(", ")")
    if end < 0:
        continue
    start = offset_to_line(m.start())
    for ln in range(start, offset_to_line(end) + 1):
        if (ln not in added_linenos and start not in added_linenos) or has_ignore(ln):
            continue
        for pos, _, lit in strings_by_line.get(ln, []):
            if m.end() <= pos < end and lit in ("InternalError", "SocketTimeout.Exception"):
                print(f"{ln}\tbounded retry code {lit} must not be a custom retry")

# R8: assignments and keyed struct literals.
for m in re.finditer(r"\bMaxServer5xxRetries\s*[:=]\s*\(*\s*(?:[\w.]*\bRetryUnlimited\b|-\s*\(*\s*\d)", struct_src):
    for ln in range(offset_to_line(m.start()), offset_to_line(m.end()) + 1):
        if ln in added_linenos and not has_ignore(ln):
            print(f"{ln}\tMaxServer5xxRetries must be non-negative")
            break
PY
	if [[ -s "$py_out" ]]; then
		while IFS=$'\t' read -r py_lineno py_msg; do
			[[ -n "$py_lineno" ]] || continue
			emit_violation "$file" "$py_lineno" "$py_msg"
		done <"$py_out"
	fi
	rm -f "$py_out" "$changes_file"
	temp_py_out=""
	temp_changes_file=""
}

changed_files="$(git diff --name-status --diff-filter=MAR "$diff_base" "$diff_head")"
if [[ -n "$changed_files" ]]; then
	while IFS=$'\t' read -r status path renamed; do
		check_file "${renamed:-$path}" "$path"
	done <<<"$changed_files"
fi

if ((violations > 0)); then
	echo "retry-policy-guard: ${violations} legacy or double-retry pattern(s) introduced."
	echo "        Use helper.RetryWithPolicy with DefaultReadPolicy()/DefaultWritePolicy()/NonIdempotentWritePolicy(),"
	echo "        pass autoRetry=false on RpcPost/Roa*/Do calls, and use RpcGetNoRetry/RoaGetNoRetry for GET calls."
	exit 1
fi

echo "retry-policy-guard: no legacy or double-retry usage found"
