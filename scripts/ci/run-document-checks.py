#!/usr/bin/env python3
"""Run independent documentation checks concurrently, retaining every result."""
import argparse
from concurrent.futures import ThreadPoolExecutor
import os
from pathlib import Path
import re
import subprocess
import shlex
from check_scope import changed_paths
import tempfile
import time

GROUPS = {
    "node": ("markdown-link", "markdown-lint", "note-attachment", "available-since"),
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

# The incremental documentation rules (note attachment, available-since and,
# through the legacy shells, inline-code and doc-value) live in the doccheck
# toolchain. The diff-based commands read DIFF_BASE/DIFF_HEAD directly; an
# unset range is skipped as before rather than silently judging the corpus.
DOCCHECK_DOCS = 'go run ./scripts/doccheck/cmd/doccheck docs'


def _diff_rule_command(label, rule_id):
    return ('if [[ -z "${DIFF_BASE:-}" || -z "${DIFF_HEAD:-}" ]]; then\n'
            f'  echo "{label} skipped: DIFF_BASE/DIFF_HEAD not set."\n'
            '  exit 0\n'
            'fi\n'
            f'{DOCCHECK_DOCS} --rule {rule_id} --base "$DIFF_BASE" --head "$DIFF_HEAD"')

NOTE_ATTACHMENT_CMD = _diff_rule_command('Note-attachment check', 'doc/note-attachment')
AVAILABLE_SINCE_CMD = _diff_rule_command('Available-since check', 'doc/available-since')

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
 'note-attachment': NOTE_ATTACHMENT_CMD,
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
                                        'scripts/doccheck/', 'scripts/document/',
                                        'scripts/basic-check.sh',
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
        commands['note-attachment'] = NOTE_ATTACHMENT_CMD
        commands['available-since'] = AVAILABLE_SINCE_CMD
    else:
        commands['markdown-lint'] += 'echo "No Markdown files changed."'
        commands['note-attachment'] = 'echo "No Markdown files changed."'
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


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--group", choices=GROUPS, required=True)
    args = parser.parse_args()
    paths = changed_paths()
    commands = scoped_commands(paths, full=os.environ.get('DOCUMENT_CHECK_FULL') == 'true')
    return run_checks(
        {name: commands[name] for name in GROUPS[args.group]},
        os.environ.get("GITHUB_STEP_SUMMARY"),
    )


if __name__ == "__main__":
    raise SystemExit(main())
