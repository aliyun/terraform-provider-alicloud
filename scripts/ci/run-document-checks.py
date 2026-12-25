#!/usr/bin/env python3
"""Run independent documentation checks concurrently, retaining every result."""
import argparse
from concurrent.futures import ThreadPoolExecutor
import os
from pathlib import Path
import re
import subprocess
import shlex
import sys
from check_scope import changed_paths
import tempfile
import time

GROUPS = {
    "node": ("markdown-link", "markdown-lint", "available-since"),
    "spelling": ("misspell",),
    "format": ("terrafmt",),
    # The GitHub docs-go job runs this group, so the incremental gates it
    # shares with the formal Provider Docs Checks (inline-code and doc-value)
    # must stay listed here to run on GitHub as well.
    "go": ("basic-check", "Content", "inline-code", "doc-value", "misspell", "terrafmt"),
    # Incremental inline-code rule alone. The local pre-PR quick check runs
    # this group so an added description line without backticks fails before
    # push with the same rule the formal Provider Docs Checks apply.
    "inline-code": ("inline-code",),
    # Incremental value-domain rule alone. The local pre-PR quick check runs
    # this group so an added value-domain or structured attribute without a
    # documented value fails before push with the same rule the formal
    # Provider Docs Checks apply.
    "doc-value": ("doc-value",),
}

AVAILABLE_SINCE_CMD = (
    f'{shlex.quote(sys.executable)} {shlex.quote(str(Path(__file__).resolve()))} '
    '--check-available-since'
)

# The provider index page documents provider configuration, not a resource,
# data source or ephemeral resource. The page template in
# scripts/document/document_check.go does not apply to it; the Markdown lint,
# spelling and Terraform example checks still do.
PROVIDER_INDEX_DOC = 'website/docs/index.html.markdown'

# The pinned link checker is resolved once into a private directory, then
# the batch script resolves markdown-link-check from there: per-page npx
# would resolve and spawn the package again for each changed page.
LINK_CHECK_RESOLVE = ('link_check_dir=$(mktemp -d)\n'
                      'trap \'rm -rf "$link_check_dir"\' EXIT\n'
                      'npm install --silent --no-audit --no-fund --prefix "$link_check_dir" '
                      'markdown-link-check@3.14.2\n')
LINK_CHECK = ('MARKDOWN_LINK_CHECK_PREFIX="$link_check_dir" '
              'node scripts/ci/markdown-link-check-batch.js '
              '--config .markdown-link-check.json '
              '--jobs "${LINK_CHECK_JOBS:-8}"')

# Transport failures do not mean the address is dead, and markdown-link-check
# reports them as Status: 0 rather than an HTTP code.
TRANSIENT_LINK_FAILURES = 'ETIMEDOUT|ECONNRESET|EAI_AGAIN|socket hang up'

COMMANDS = {'markdown-lint': 'git diff --check "$DIFF_BASE" "$DIFF_HEAD" -- website/docs\n'
                  'markdown_files=()\n'
                  "while IFS= read -r -d '' changed_file; do\n"
                  '  if [[ -f "$changed_file" ]] &&\n'
                  '    [[ "$changed_file" == *.md || "$changed_file" == *.markdown ]]; then\n'
                  '    markdown_files+=("$changed_file")\n'
                  '  fi\n'
                  'done < <(\n'
                  '  git diff --name-only -z --diff-filter=ACMR \\\n'
                  '    "$DIFF_BASE" "$DIFF_HEAD" -- website/docs\n'
                  ')\n'
                  'if (( ${#markdown_files[@]} == 0 )); then\n'
                  '  echo "No Markdown files changed."\n'
                  '  exit 0\n'
                  'fi\n'
                  'python3 scripts/ci/markdown-lint.py "${markdown_files[@]}"\n',
 'basic-check': 'bash scripts/basic-check.sh',
 'misspell': '"${TF_DOC_TOOLS_DIR:-$HOME/.cache/terraform-doc-tools}/misspell" \\\n'
             '  -error \\\n'
             "  -i 'bussiness,protocal,attemps,alltime,transfering' \\\n"
             '  website/docs\n',
 'terrafmt': '"${TF_DOC_TOOLS_DIR:-$HOME/.cache/terraform-doc-tools}/terrafmt" diff ./website --check --pattern '
             "'*.markdown'\n",
 # Attribute descriptions owe inline code around every value, enum member and
 # attribute name. Only the lines this change adds are judged: the stock
 # corpus carries thousands of breaches and the gate exists to stop the count
 # from growing, not to block unrelated work.
 'inline-code': 'docs_diff="${RUNNER_TEMP:-/tmp}/inline-code.diff"\n'
                'git diff "$DIFF_BASE" "$DIFF_HEAD" -- website/docs > "$docs_diff"\n'
                'go run scripts/document/inlinecode/inline_code_check.go -diff "$docs_diff"\n',
 # A newly documented value-domain or structured attribute owes the accepted
 # values, a default, an example, or an authoritative reference. Same rule and
 # source as the Content job's Value documentation step.
 'doc-value': 'docs_diff="${RUNNER_TEMP:-/tmp}/doc-value.diff"\n'
              'python3 -m unittest discover -s scripts/ci -p test_doc_value_gate.py\n'
              'git diff "$DIFF_BASE" "$DIFF_HEAD" -- website/docs > "$docs_diff"\n'
              'python3 scripts/ci/doc_value_gate.py --diff "$docs_diff"\n',
 'available-since': AVAILABLE_SINCE_CMD}


def file_loop(files, command):
    if not files:
        return 'echo "No matching documentation files changed."'
    # Git paths never become shell syntax, including spaces and metacharacters.
    return 'for doc in ' + ' '.join(shlex.quote('./' + p) for p in files) + '; do\n' + command + '\ndone'


def content_command(files):
    if not files:
        return 'echo "No resource or data source documentation files changed."'
    # One checker process takes every page: it builds the registration
    # index once and reports each failing page, while a per-document loop
    # under bash -e would stop at the first failing page and leave the
    # documents behind it unchecked.
    return ('checker="$RUNNER_TEMP/document-check"\n'
            'go build -o "$checker" scripts/document/document_check.go\n'
            '"$checker" ' + ' '.join(shlex.quote('./' + p) for p in files))


def scoped_commands(paths, full=False):
    full = full or any(p in {'.go-version', '.markdown-link-check.json'}
                       or p.startswith(('.github/markdownlint/', 'scripts/ci/',
                                        'scripts/document/', 'scripts/basic-check.sh',
                                        '.github/workflows/document-check.yml',
                                        '.aoneci/document-check.yml')) for p in paths)
    # Content and Markdown lint were already diff-based; do not newly enforce
    # historical findings in unchanged pages when global checks fall back.
    docs = [p for p in paths if p.startswith('website/docs/') and Path(p).is_file()]
    markdown = [p for p in docs if p.endswith(('.md', '.markdown'))]
    commands = dict(COMMANDS)
    link_pages = [p for p in markdown
                  if p.startswith(('website/docs/r/', 'website/docs/d/'))]
    if link_pages:
        # One process checks every changed page and shares one verdict per
        # remote URL: a URL repeated across pages is fetched once, and a
        # transport hiccup is retried on the URL instead of failing its page
        # while the same URL passes everywhere else in the same run.
        commands['markdown-link'] = (LINK_CHECK_RESOLVE + LINK_CHECK + ' '
                                     + ' '.join(shlex.quote(p) for p in link_pages))
    else:
        commands['markdown-link'] = 'echo "No matching documentation files changed."'
    # One markdownlint-cli invocation renders the findings of every changed
    # page, so the npx startup is paid once instead of once per page, and a
    # failing page no longer leaves the pages behind it unchecked.
    commands['markdown-lint'] = 'git diff --check "$DIFF_BASE" "$DIFF_HEAD" -- website/docs\n'
    if markdown:
        commands['markdown-lint'] += ('python3 scripts/ci/markdown-lint.py '
                                      + ' '.join(shlex.quote('./' + p) for p in markdown))
        commands['available-since'] = (
            AVAILABLE_SINCE_CMD + ' ' + ' '.join(shlex.quote(p) for p in markdown)
        )
    else:
        commands['markdown-lint'] += 'echo "No Markdown files changed."'
        commands['available-since'] = 'echo "No Markdown files changed."'
    commands['Content'] = content_command([p for p in docs if p != PROVIDER_INDEX_DOC])
    if not full:
        commands['misspell'] = file_loop(docs,
            '\"${TF_DOC_TOOLS_DIR:-$HOME/.cache/terraform-doc-tools}/misspell\" -error '
            "-i 'bussiness,protocal,attemps,alltime,transfering' \"$doc\"")
        commands['terrafmt'] = file_loop([p for p in docs if p.endswith('.markdown')],
            '\"${TF_DOC_TOOLS_DIR:-$HOME/.cache/terraform-doc-tools}/terrafmt\" diff \"$doc\" --check --pattern \"*.markdown\"')
    return commands


def run_checks(checks, summary_path=None):
    """Wait for all checks even when one fails, then return a combined exit code."""
    with tempfile.TemporaryDirectory(prefix="document-checks-") as directory:
        def execute(item):
            name, command = item
            log = Path(directory) / (name + ".log")
            started = time.monotonic()
            for attempt in range(3):
                with log.open("a") as stream:
                    offset = stream.tell()
                    process = subprocess.run(
                        ["bash", "-e", "-o", "pipefail", "-c", command],
                        stdout=stream, stderr=subprocess.STDOUT, check=False,
                    )
                with log.open(errors="replace") as stream:
                    stream.seek(offset)
                    output = stream.read()
                statuses = re.findall(r'^\s*\[[^\]]+\].*?Status:\s*(\d+)', output, re.MULTILINE)
                # The outer retry also covers a transient pinned-tool download
                # failure, which has no per-link HTTP status.
                transient = ((not statuses or all(status == '0' for status in statuses))
                             and re.search(r'\b(?:' + TRANSIENT_LINK_FAILURES + r')\b', output) is not None)
                if process.returncode == 0 or name != 'markdown-link' or not transient or attempt == 2:
                    break
                delay = (2, 5)[attempt]
                with log.open("a") as stream:
                    stream.write(f'Network failure: retrying markdown-link ({attempt + 2}/3) in {delay}s.\n')
                time.sleep(delay)
            return name, process.returncode, time.monotonic() - started, log

        with ThreadPoolExecutor(max_workers=len(checks)) as pool:
            results = list(pool.map(execute, checks.items()))
        for name, code, seconds, log in results:
            print(f"::group::{name} (exit {code}, {seconds:.3f}s)")
            print(log.read_text(errors="replace"))
            print("::endgroup::")
        if summary_path:
            with open(summary_path, "a") as summary:
                summary.write("| Check | Exit code | Seconds |\n|---|---:|---:|\n")
                for name, code, seconds, _ in results:
                    summary.write(f"| {name} | {code} | {seconds:.3f} |\n")
        return int(any(code != 0 for _, code, _, _ in results))


CHANGELOG_HEADING_RE = re.compile(r'^##\s+v?(\d+\.\d+\.\d+)\s*\(([^)]+)\)\s*$')
PROVIDER_VERSION_RE = re.compile(r'\bproviderVersion\s*=\s*"v?(\d+\.\d+\.\d+)"')
STABLE_TAG_RE = re.compile(r'^v(\d+\.\d+\.\d+)$')
ATTR_BULLET_RE = re.compile(r'^\s*[*-]\s+`([^`]+)`\s*-\s*(.*)$')
AVAILABLE_SINCE_RE = re.compile(r'\bAvailable\s+since\s+v(\d+\.\d+\.\d+)\b', re.IGNORECASE)
HUNK_NEW_START_RE = re.compile(r'\+(\d+)(?:,\d+)?')


def parse_semver(text):
    match = re.fullmatch(r'v?(\d+)\.(\d+)\.(\d+)', text.strip())
    if not match:
        return None
    return tuple(int(part) for part in match.groups())


def format_semver(version):
    return f'v{version[0]}.{version[1]}.{version[2]}'


def detect_release_versions(repo_root=Path('.'), base=None):
    """Return (latest_released, suggested_next) semver tuples from repo metadata.

    Checks CHANGELOG-v2.md (falling back to CHANGELOG.md), providerVersion in
    alicloud/client/config/version.go, and stable vX.Y.Z git tags so both
    shallow CI checkouts and tag-driven repos resolve the current release.
    """
    root = Path(repo_root)
    unreleased = None
    released = None

    # A release PR can date its changelog and bump the client in the same diff.
    def metadata(path):
        if base is not None:
            entry = subprocess.check_output(
                ['git', 'ls-tree', base, '--', path], cwd=root, text=True)
            if not entry:
                return ''
            return subprocess.check_output(
                ['git', 'show', f'{base}:{path}'], cwd=root, encoding='utf-8', errors='replace')
        file = root / path
        return file.read_text(encoding='utf-8', errors='replace') if file.is_file() else ''

    for changelog_name in ('CHANGELOG-v2.md', 'CHANGELOG.md'):
        for line in metadata(changelog_name).splitlines():
            match = CHANGELOG_HEADING_RE.match(line.strip())
            if not match:
                continue
            ver = parse_semver(match.group(1))
            if ver is None:
                continue
            if match.group(2).strip().lower() == 'unreleased':
                if unreleased is None or ver > unreleased:
                    unreleased = ver
                continue
            released = ver
            break
        if released is not None or unreleased is not None:
            break

    match = PROVIDER_VERSION_RE.search(metadata('alicloud/client/config/version.go'))
    if match:
        ver = parse_semver(match.group(1))
        if ver is not None and (released is None or ver > released):
            released = ver

    tag_proc = subprocess.run(
        ['git', 'tag', '-l', 'v[0-9]*.[0-9]*.[0-9]*'],
        cwd=str(root), capture_output=True, text=True, check=False,
    )
    if tag_proc.returncode == 0:
        for tag in tag_proc.stdout.splitlines():
            match = STABLE_TAG_RE.match(tag.strip())
            if not match:
                continue
            ver = parse_semver(match.group(1))
            if ver is not None and (released is None or ver > released):
                released = ver

    if released is None:
        return None, unreleased

    if unreleased is not None and unreleased > released:
        suggested_next = unreleased
    else:
        suggested_next = (released[0], released[1] + 1, 0)
    return released, suggested_next


def check_available_since_diff(diff_text, latest_released, suggested_next=None):
    """Flag purely newly added doc attribute lines with <= latest_released version.

    Modifying, reformatting, or moving an existing attribute bullet (where the
    same attribute name also appears on a removed '-' bullet line in the same
    file diff) is exempted so historical docs remain editable.
    """
    if latest_released is None:
        return []
    next_ver = suggested_next if (suggested_next is not None and suggested_next > latest_released) else (
        latest_released[0], latest_released[1] + 1, 0
    )

    per_file = {}
    current_file = None
    in_hunk = False
    new_line = 0

    for raw in diff_text.splitlines():
        if raw.startswith('+++ '):
            target = raw[4:].strip()
            if target == '/dev/null':
                current_file = None
            else:
                if target.startswith('b/'):
                    target = target[2:]
                if target.startswith('website/docs/') and target.endswith(('.markdown', '.md')):
                    current_file = target
                    per_file.setdefault(current_file, {'removed': set(), 'added': []})
                else:
                    current_file = None
            in_hunk = False
            continue
        if raw.startswith('@@ '):
            match = HUNK_NEW_START_RE.search(raw)
            if match:
                new_line = int(match.group(1))
                in_hunk = True
            else:
                in_hunk = False
            continue
        if not in_hunk or current_file is None:
            continue
        if raw.startswith('\\'):
            continue
        if raw.startswith('+'):
            line_text = raw[1:]
            bullet = ATTR_BULLET_RE.match(line_text)
            if bullet:
                attr_name, desc = bullet.group(1), bullet.group(2)
                for since_match in AVAILABLE_SINCE_RE.finditer(desc):
                    ver_str = since_match.group(1)
                    ver = parse_semver(ver_str)
                    if ver is not None:
                        per_file[current_file]['added'].append((new_line, attr_name, ver, ver_str))
            new_line += 1
        elif raw.startswith('-'):
            line_text = raw[1:]
            bullet = ATTR_BULLET_RE.match(line_text)
            if bullet:
                per_file[current_file]['removed'].add(bullet.group(1))
        else:
            new_line += 1

    findings = []
    for file_path, record in per_file.items():
        removed_attrs = record['removed']
        for lineno, attr_name, ver, ver_str in record['added']:
            if attr_name in removed_attrs:
                continue
            if ver <= latest_released:
                findings.append(
                    f"{file_path}:{lineno}: newly added attribute `{attr_name}` declares "
                    f"`Available since v{ver_str}`, which is <= latest released version "
                    f"{format_semver(latest_released)}; use the next unreleased version "
                    f"{format_semver(next_ver)}"
                )
    return findings


def run_available_since_check(files=None, repo_root=Path('.')):
    diff_base = os.environ.get('DIFF_BASE', '').strip()
    diff_head = os.environ.get('DIFF_HEAD', '').strip()
    if not diff_base or not diff_head:
        print('Available-since check skipped: DIFF_BASE/DIFF_HEAD not set.')
        return 0
    latest_released, suggested_next = detect_release_versions(repo_root, base=diff_base)
    if latest_released is None:
        print('Available-since check skipped: unable to determine latest released version.')
        return 0
    targets = list(files) if files else ['website/docs']
    proc = subprocess.run(
        ['git', 'diff', '-M', '--unified=0', diff_base, diff_head, '--', *targets],
        cwd=str(repo_root), capture_output=True, text=True, check=False,
    )
    if proc.returncode != 0:
        print(f'Available-since check failed to compute git diff: {proc.stderr.strip()}', file=sys.stderr)
        return 2
    findings = check_available_since_diff(proc.stdout, latest_released, suggested_next)
    if findings:
        for finding in findings:
            print(finding)
        print(
            f'Available-since check failed: {len(findings)} newly added attribute(s) '
            f'reference an already-released version (latest released: '
            f'{format_semver(latest_released)}, next: {format_semver(suggested_next)}).'
        )
        return 1
    print(
        f'Available-since check passed (latest released: '
        f'{format_semver(latest_released)}, next: {format_semver(suggested_next)}).'
    )
    return 0


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    mode = parser.add_mutually_exclusive_group(required=True)
    mode.add_argument("--group", choices=GROUPS)
    mode.add_argument("--check-available-since", action="store_true")
    parser.add_argument("files", nargs="*")
    args = parser.parse_args()
    if args.check_available_since:
        return run_available_since_check(args.files)
    paths = changed_paths()
    commands = scoped_commands(paths, full=os.environ.get('DOCUMENT_CHECK_FULL') == 'true')
    return run_checks(
        {name: commands[name] for name in GROUPS[args.group]},
        os.environ.get("GITHUB_STEP_SUMMARY"),
    )


if __name__ == "__main__":
    raise SystemExit(main())
