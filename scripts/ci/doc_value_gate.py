#!/usr/bin/env python3
"""Fail when an added attribute description omits its supported values.

The stock documentation corpus predates this rule, so the gate judges only the
argument bullets a change adds: an attribute whose name implies a value domain
or a structured payload must state the accepted values, the default, an
explicit example, or point to the authoritative list. Existing pages stay
untouched until they are edited, which keeps the count from growing without
blocking unrelated work.

Usage:
    git diff BASE HEAD -- website/docs > docs.diff
    python3 scripts/ci/doc_value_gate.py --diff docs.diff
"""
import argparse
import re
import sys

BULLET = re.compile(r'^\* `([^`]+)` - (.*)$')
ADDED_BULLET = re.compile(r'^\+(\* `([^`]+)` - .*)$')
CHANGED_FILE = re.compile(r'^\+\+\+ b/(website/docs/\S+\.markdown)$')

DEFAULT = re.compile(r'(?i)\bdefault\s+value\s*[:：]|\bdefaults?\s+to\b|\bdefault\s+(is|of)\b|'
                     r'\bdefault\s*[:：]')
VALID = re.compile(
    r'(?i)\b(valid|supported|allowed|possible|available|optional)\s+(values?|options?)\b|'
    r'\bvalue\s+options?\b|\boptions?\s+(are|is|include)\b|'
    r'\b(one|must\s+be\s+one|can\s+be\s+one)\s+of\b|'
    r'(?<!default )\bvalue\s*[:：]')
EXAMPLE = re.compile(r'(?i)\bfor\s+example\b|\be\.g\.|\bsuch\s+as\b|\bexample\s*[:：]')
REFERENCE = re.compile(r'(?i)for\s+(more\s+)?details[^.]*\bsee\b|\brefer\s+to\b|'
                       r'see\s+\[[^\]]*(type|value|option|format|documentation|api|spec)[^\]]*\]|'
                       r'see\s+\[[^\]]*\]\(#[^)]+\)')
SUBUL = re.compile(r'(?m)^\s+[-*] (`[^`]+`|[0-9]+[:：]|[A-Z][A-Za-z0-9_.-]*[:：])')
CODETOKEN = re.compile(r'`([^`\s]{1,40})`')

SELF_EVIDENT = re.compile(r'(_name|_names|_id|_ids|_regex|_type_ref|output_file)$')
NAMING_EXEMPT = {
    'description', 'name', 'names', 'bucket', 'namespace', 'project', 'domain',
    'lang', 'title', 'remark', 'remarks', 'comment', 'label', 'labels',
}
VALUE_DOMAIN = re.compile(
    r'(^|_)(type|types|status|statuses|mode|modes|strategy|level|category|kind|class|state|'
    r'protocol|engine|action|scene|grade|tier|priority|format|unit|period|cycle)$')
STRUCTURED = re.compile(
    r'(^|_)(config|configuration|conf|policy|template|body|metadata|props|property|properties|'
    r'setting|settings|params|parameters|options|spec|json|script|user_data|rule|rules|'
    r'extension|extend|extra|vars|variables|mapping|schema|content)$')


def needs_value_domain(attr):
    if SELF_EVIDENT.search(attr) or attr in NAMING_EXEMPT:
        return False
    return bool(VALUE_DOMAIN.search(attr) or STRUCTURED.search(attr))


def documented(block):
    return bool(
        VALID.search(block)
        or SUBUL.search(block)
        or DEFAULT.search(block)
        or EXAMPLE.search(block)
        or REFERENCE.search(block)
        or len(set(CODETOKEN.findall(block))) >= 2
    )


def parse_arg_bullets(text):
    """Map top-level Attribute Reference bullets to their full description."""
    out = {}
    in_arg = False
    path = ''
    cur = None
    for line in text.splitlines():
        if line.startswith('## '):
            if cur:
                out.setdefault(cur[0], cur[1])
                cur = None
            in_arg = line.strip() == '## Argument Reference'
            path = ''
            continue
        if line.startswith('### '):
            if cur:
                out.setdefault(cur[0], cur[1])
                cur = None
            m = re.match(r'### `([^`]+)`', line)
            path = m.group(1) if m else ''
            continue
        if not in_arg:
            continue
        m = BULLET.match(line)
        if m:
            if cur:
                out.setdefault(cur[0], cur[1])
            cur = [m.group(1), [m.group(2)]] if not path else None
            continue
        if cur is not None:
            if line.startswith('* ') or line.startswith('---'):
                out.setdefault(cur[0], cur[1])
                cur = None
            else:
                cur[1].append(line)
    if cur:
        out.setdefault(cur[0], cur[1])
    return {k: '\n'.join(v) for k, v in out.items()}


def added_bullets(diff_text):
    """[(path, attr)] for argument bullets a diff adds to a doc page."""
    found = []
    path = ''
    for line in diff_text.splitlines():
        m = CHANGED_FILE.match(line)
        if m:
            path = m.group(1)
            continue
        m = ADDED_BULLET.match(line)
        if m and path:
            found.append((path, m.group(2)))
    return found


def violations(diff_text, read=None):
    read = read or (lambda p: open(p, encoding='utf-8').read())
    cache = {}
    problems = []
    for path, attr in added_bullets(diff_text):
        if not needs_value_domain(attr):
            continue
        if path not in cache:
            try:
                cache[path] = parse_arg_bullets(read(path))
            except OSError:
                cache[path] = {}
        bullets = cache[path]
        if attr not in bullets:
            continue
        if not documented(bullets[attr]):
            lines = bullets[attr].splitlines()
            problems.append((path, attr, lines[0][:160] if lines else ''))
    return problems


def main(argv):
    parser = argparse.ArgumentParser(allow_abbrev=False)
    parser.add_argument('--diff', required=True)
    args = parser.parse_args(argv[1:])
    with open(args.diff, encoding='utf-8') as handle:
        diff_text = handle.read()
    problems = violations(diff_text)
    for path, attr, desc in problems:
        print('%s: `%s` adds no documented value domain, default, example or authoritative reference: %s'
              % (path, attr, desc))
    if problems:
        print('\nAdd the accepted values (with the contract source), a default, an example, '
              'or a link to the authoritative list for each attribute above.')
        return 1
    print('Value documentation gate: added attribute descriptions state their value domain.')
    return 0


if __name__ == '__main__':
    sys.exit(main(sys.argv))
