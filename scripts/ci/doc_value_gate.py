#!/usr/bin/env python3
"""Fail when an added attribute description omits its supported values.

The stock documentation corpus predates this rule, so the gate judges only the
argument bullets a change adds: an attribute whose name implies a value domain
or a structured payload must state the accepted values, the default, an
explicit example, or point to the authoritative list. Existing pages stay
untouched until they are edited, which keeps the count from growing without
blocking unrelated work.

The check itself lives in the doc/doc-value rule of the doccheck toolchain;
this script keeps the legacy --diff CLI and runs the rule against the diff.

Usage:
    git diff BASE HEAD -- website/docs > docs.diff
    python3 scripts/ci/doc_value_gate.py --diff docs.diff
"""
import argparse
import subprocess
import sys
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parents[2]
DOCCHECK_DOC_VALUE = [
    'go', 'run', './scripts/doccheck/cmd/doccheck', 'docs',
    '--rule', 'doc/doc-value',
]


def main(argv):
    parser = argparse.ArgumentParser(allow_abbrev=False)
    parser.add_argument('--diff', required=True)
    args = parser.parse_args(argv[1:])
    command = DOCCHECK_DOC_VALUE + ['--diff', str(Path(args.diff).resolve())]
    # AoneCI invokes the wrapper from the pinned checkout, but restores
    # scripts/doccheck into the candidate tree where the changed pages live.
    root = REPO_ROOT
    if root == Path.cwd() / '.git/provider-checker':
        root = Path.cwd()
    return subprocess.call(command, cwd=root)


if __name__ == '__main__':
    sys.exit(main(sys.argv))
