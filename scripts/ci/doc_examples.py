# Static HCL declaration checks adapted from terraform-agent-workflow at 9a15deb6.
# Keep source/mirror semantics aligned with its document_examples.py; no runtime cross-repo import.
import difflib
import hashlib
import json
import posixpath
from pathlib import PurePosixPath
import re
import subprocess
import sys


def hcl_tokens(text, *, brace_offsets=None, source_offsets=None):
    """Tokenize the static declaration subset; never interpret example templates."""
    tokens, i = [], 0

    def emit(kind, value, start, end):
        token = (kind, value)
        tokens.append(token)
        if source_offsets is not None:
            source_offsets[id(token)] = (start, end)

    def comment(pos):
        if text.startswith('/*', pos):
            end = text.find('*/', pos + 2)
            if end < 0:
                raise ValueError('Unclosed HCL block comment')
            return end + 2
        if text.startswith('//', pos) or text[pos:pos+1] == '#':
            end = text.find('\n', pos)
            return len(text) if end < 0 else end
        return pos

    def heredoc(pos):
        match = re.match(r'<<(-?)([A-Za-z_][A-Za-z0-9_-]*)[ \t]*\r?\n', text[pos:])
        if not match:
            raise ValueError('Unsupported HCL heredoc delimiter')
        indent, marker = match.groups()
        end = re.search(r'(?m)^' + ('[ \t]*' if indent else '') +
                        re.escape(marker) + r'[ \t]*\r?$', text[pos+match.end():])
        if not end:
            raise ValueError('Unclosed HCL heredoc')
        return pos + match.end() + end.end()

    def quoted(pos):
        start, dynamic = pos, False
        pos += 1
        while pos < len(text):
            if text[pos] == '\\':
                pos += 2
            elif text.startswith(('$${', '%%{'), pos):
                pos += 3
            elif text.startswith(('${', '%{'), pos):
                dynamic = True
                pos, depth = pos + 2, 1
                while pos < len(text) and depth:
                    after = comment(pos)
                    if after != pos:
                        pos = after
                    elif text[pos] == '"':
                        pos, _ = quoted(pos)
                    elif text.startswith('<<', pos):
                        pos = heredoc(pos)
                    else:
                        depth += (text[pos] == '{') - (text[pos] == '}')
                        pos += 1
                if depth:
                    raise ValueError('Unclosed HCL template expression')
            elif text[pos] == '"':
                raw = text[start:pos+1]
                try:
                    value = None if dynamic else json.loads(raw)
                except ValueError:
                    value = None
                return pos + 1, value
            else:
                pos += 1
        raise ValueError('Unclosed HCL quoted string')

    while i < len(text):
        after = comment(i)
        if after != i:
            i = after
        elif text[i] in '\r\n':
            emit('newline', '\n', i, i + 1)
            i += 1
        elif text[i].isspace():
            i += 1
        elif text[i] == '"':
            start = i
            i, value = quoted(i)
            emit('string', value, start, i)
        elif text.startswith('<<', i):
            start = i
            i = heredoc(i)
            emit('heredoc', None, start, i)
        else:
            match = re.match(r'[A-Za-z_][A-Za-z0-9_-]*', text[i:])
            if match:
                emit('identifier', match.group(), i, i + len(match.group()))
                i += len(match.group())
            else:
                emit('symbol', text[i], i, i + 1)
                if brace_offsets is not None and text[i] == '{':
                    brace_offsets[id(tokens[-1])] = i
                i += 1
    return tokens


def hcl_entries(tokens, *, openings=None, spans=None):
    """Read direct attributes/blocks; nested expressions remain opaque tokens."""
    pairs = {'{': '}', '[': ']', '(': ')'}

    def expression_end(start):
        stack, pos = [], start
        while pos < len(tokens):
            kind, value = tokens[pos]
            if not stack and (kind == 'newline' or (kind == 'symbol' and value == ',')):
                break
            if kind == 'symbol':
                if value in pairs:
                    stack.append(pairs[value])
                elif value in pairs.values():
                    if not stack or stack.pop() != value:
                        raise ValueError('Unbalanced HCL expression')
            pos += 1
        if stack:
            raise ValueError('Unclosed HCL expression')
        return pos

    attrs, blocks, i = {}, [], 0
    while i < len(tokens):
        if tokens[i][0] == 'newline' or tokens[i] == ('symbol', ','):
            i += 1
            continue
        if tokens[i][0] not in ('identifier', 'string') or tokens[i][1] is None:
            raise ValueError('Unsupported HCL declaration; review the adapted configuration')
        start_token = tokens[i]
        name, i = tokens[i][1], i + 1
        if i < len(tokens) and tokens[i] == ('symbol', '='):
            end = expression_end(i + 1)
            if name in attrs:
                raise ValueError('Duplicate HCL attribute: ' + name)
            attrs[name], i = tokens[i+1:end], end
            continue
        labels = []
        while i < len(tokens) and tokens[i][0] == 'string':
            labels.append(tokens[i][1])
            i += 1
        if i == len(tokens) or tokens[i] != ('symbol', '{'):
            raise ValueError('Unsupported HCL block declaration')
        if openings is not None:
            openings.append(tokens[i])
        start, depth = i + 1, 1
        i += 1
        while i < len(tokens) and depth:
            if tokens[i] == ('symbol', '{'):
                depth += 1
            elif tokens[i] == ('symbol', '}'):
                depth -= 1
            i += 1
        if depth:
            raise ValueError('Unclosed HCL block')
        blocks.append((name, labels, tokens[start:i-1]))
        if spans is not None:
            spans.append((start_token, tokens[i-1]))
    return attrs, blocks


MIRRORED_TYPE_PREFIXES = ('alicloud_', 'random_')


def check_provider_source(main_tf, *, snapshot=True):
    """Conservative source/mirror check, not a replacement for terraform validate."""
    _, root = hcl_entries(hcl_tokens(main_tf))
    declarations = []

    def mirror_version(attrs):
        if snapshot and 'version' in attrs:
            values = attrs['version']
            if len(values) != 1 or values[0][0] != 'string' or values[0][1] not in ('0.0.1', '= 0.0.1'):
                raise ValueError('Use no published Provider version constraint; the snapshot mirror installs 0.0.1')

    for name, labels, body in root:
        if name == 'terraform' and not labels:
            _, terraform_blocks = hcl_entries(body)
            for kind, provider_labels, providers in terraform_blocks:
                if kind != 'required_providers' or provider_labels:
                    continue
                attrs, nested = hcl_entries(providers)
                if nested or not set(attrs) <= {'alicloud', 'random'}:
                    raise ValueError('Only the mirrored alicloud and random Providers are supported')
                if 'random' in attrs:
                    random = attrs['random']
                    if not random or random[0] != ('symbol', '{') or random[-1] != ('symbol', '}'):
                        raise ValueError('random must use a static required_providers object with source')
                    values, nested = hcl_entries(random[1:-1])
                    if nested or values.get('source') not in ([('string', 'hashicorp/random')],
                                                              [('string', 'registry.terraform.io/hashicorp/random')]):
                        raise ValueError('Declare source = "hashicorp/random" for the bundled mirror')
                if 'alicloud' not in attrs:
                    if not snapshot and not declarations:
                        declarations.append({})
                        continue
                    raise ValueError('Declare alicloud in the existing required_providers block')
                declaration = attrs['alicloud']
                if not declaration or declaration[0] != ('symbol', '{') or declaration[-1] != ('symbol', '}'):
                    raise ValueError('alicloud must use a static required_providers object with source')
                values, nested = hcl_entries(declaration[1:-1])
                allowed_sources = ([('string', 'aliyun/alicloud')], [('string', 'registry.terraform.io/aliyun/alicloud')])
                if nested or ((snapshot or 'source' in values) and values.get('source') not in allowed_sources):
                    raise ValueError('Declare source = "aliyun/alicloud" explicitly for the snapshot mirror')
                mirror_version(values)
                declarations.append(values)
        elif name == 'provider' and labels == ['alicloud']:
            attrs, _ = hcl_entries(body)
            mirror_version(attrs)
    if len(declarations) > 1 or snapshot and not declarations:
        raise ValueError('Require exactly one terraform.required_providers.alicloud source = "aliyun/alicloud" declaration')


def with_snapshot_source(text):
    """Insert only an omitted provider source, preserving all other HCL bytes."""
    offsets = {}
    _, root = hcl_entries(hcl_tokens(text, brace_offsets=offsets))
    entry = 'alicloud = { source = "aliyun/alicloud" }'
    for name, labels, body in root:
        if name != 'terraform' or labels:
            continue
        openings = []
        _, children = hcl_entries(body, openings=openings)
        for (kind, labels, providers), opening in zip(children, openings):
            if kind != 'required_providers' or labels:
                continue
            attrs, _ = hcl_entries(providers)
            insertion = entry
            if 'alicloud' in attrs:
                value = attrs['alicloud']
                if not value or value[0] != ('symbol', '{') or 'source' in hcl_entries(value[1:-1])[0]:
                    return text
                opening = value[0]
                insertion = 'source = "aliyun/alicloud"'
            pos = offsets[id(opening)] + 1
            return text[:pos] + '\n' + insertion + '\n' + text[pos:]
    return 'terraform {\n  required_providers {\n    ' + entry + '\n  }\n}\n' + text


MANIFEST_ROOT = 'ci/assets/document-examples/'
DOC_ROOTS = ('website/docs/r/', 'website/docs/d/')
NATIVE_CHECKS = ('lifecycle', 'import', 'cleanup')
APPLY_PHASES = ('build', 'init', 'validate', 'plan', 'apply', 'plan-after-apply')
LIFECYCLE_PHASES = APPLY_PHASES + ('destroy', 'state-list')
EXAMPLE_PHASES = APPLY_PHASES + ('import-generate', 'import-init', 'import-plan',
                                 'import-verify', 'import-apply', 'destroy',
                                 'state-list', 'plan-after-destroy')


def example_action(document):
    # Data sources are read through Terraform lifecycle operations and cannot be imported.
    return 'lifecycle' if document.startswith('website/docs/d/') else 'example'


def sha(text):
    return hashlib.sha256(text.encode('utf-8')).hexdigest()


def repository_path(value):
    if (not isinstance(value, str) or not value or value.startswith(('/', '-'))
            or any(part in ('', '.', '..') for part in value.split('/'))
            or not re.fullmatch(r'[A-Za-z0-9_./-]+', value)):
        raise ValueError('Require a literal repository-relative source path')
    return value


def manifest_path(doc):
    return MANIFEST_ROOT + doc.removeprefix('website/docs/').removesuffix('.html.markdown') + '.json'


def document_path(manifest):
    suffix = repository_path(manifest.removeprefix(MANIFEST_ROOT))
    if not suffix.startswith(('r/', 'd/')) or not suffix.endswith('.json'):
        raise ValueError('Unknown documentation scenario manifest: ' + manifest)
    return 'website/docs/' + suffix[:-5] + '.html.markdown'


def extract(doc, text, *, strict=True):
    """Keep exact fence bytes and source locations; never guess an incomplete scene.

    `strict=False` is for the base revision only. That side exists to prove a page
    did not change, and a page that already carried an unlabelled HCL fence must
    not block the change which finally labels it.
    """
    lines, blocks, heading, i = text.splitlines(keepends=True), [], '', 0
    fence_pattern = r' {0,3}([' + chr(96) + r'~]{3,})[ \t]*(.*?)[ \t]*\r?\n?'
    while i < len(lines):
        if lines[i].startswith('#'):
            heading = lines[i].strip()
        opening = re.fullmatch(fence_pattern, lines[i])
        if not opening or len(set(opening[1])) != 1:
            if re.match(r'^\s*(?:resource|data|provider|terraform|variable|locals|output|module|import)\b.*\{', lines[i]):
                raise ValueError('Review unfenced/indented HCL at ' + doc + ':' + str(i+1))
            i += 1
            continue
        fence, language = opening.groups()
        start = i + 1
        i += 1
        while i < len(lines) and not re.fullmatch(
                r' {0,3}' + re.escape(fence[0]) + '{' + str(len(fence)) + r',}[ \t]*\r?\n?', lines[i]):
            i += 1
        if i == len(lines):
            raise ValueError('Unclosed example fence: ' + doc + ':' + str(start))
        raw = ''.join(lines[start:i])
        if language.lower() in ('hcl', 'terraform', 'tf'):
            blocks.append(dict(index=len(blocks)+1, line=start+1, heading=heading,
                               content=raw, sha256=sha(raw)))
        elif strict and re.search(r'(?m)^\s*(?:resource|data|provider|terraform|variable|locals|output|module|import)\b.*\{', raw):
            raise ValueError('Label the HCL fence before execution: ' + doc + ':' + str(start))
        i += 1
    return blocks


def linked_sources(doc, text):
    result = set()
    targets = re.findall(r'\[[^\]]*\]\(([^)\s]+)(?:[ \t]+[^)\n]*)?\)', text)
    targets += re.findall(r'(?m)^ {0,3}\[[^\]]+\]:[ \t]*(\S+)', text)
    for target in targets:
        target = re.split('[?#]', target.strip('<>'), 1)[0]
        if not target.endswith(('.tf', '.hcl')):
            continue
        if '://' in target or target.startswith('//'):
            raise ValueError('Freeze external example source in the repository: ' + target)
        resolved = posixpath.normpath(posixpath.join(str(PurePosixPath(doc).parent), target))
        result.add(repository_path(resolved))
    return result


def same_example_inputs(doc, prior, current):
    """Compare the page inputs used by both CheckScope and the example planner."""
    return ([block['content'] for block in extract(doc, current)] ==
            [block['content'] for block in extract(doc, prior, strict=False)] and
            linked_sources(doc, current) == linked_sources(doc, prior))


def prose_only(base, head):
    """Check existing Markdown pages after the gate has ruled out non-page inputs."""
    # With renames disabled each raw record is a header and one NUL-delimited path.
    # Read the exact Git blobs, never files or symlink targets in the checkout.
    raw = subprocess.check_output(['git', 'diff', '--raw', '--no-abbrev', '--no-renames',
                                   '--no-ext-diff', '-z', base, head, '--', 'website/docs'])
    entries = iter(raw.split(b'\0')[:-1])
    for header in entries:
        old_mode, new_mode, old, new, status = header.split()
        path = next(entries)
        if (status != b'M' or old_mode != b':' + new_mode or new_mode not in (b'100644', b'100755')
                or not path.endswith((b'.markdown', b'.md'))):
            return False
        try:
            doc = repository_path(path.decode('utf-8'))
            prior, current = (subprocess.check_output(['git', 'cat-file', 'blob', oid]).decode('utf-8')
                              for oid in (old, new))
            if '\0' in prior or '\0' in current or not same_example_inputs(doc, prior, current):
                return False
        except ValueError:
            # Keep malformed pages in the full check for diagnostics.
            return False
    return bool(raw)


def is_identity_import(name, labels, attrs, children):
    identity = attrs.get('identity')
    return (name == 'import' and not labels and not children and 'to' in attrs and 'id' not in attrs
            and identity is not None and len(identity) >= 2
            and identity[0] == ('symbol', '{') and identity[-1] == ('symbol', '}'))


def identity_import_only(text):
    attrs, blocks = hcl_entries(hcl_tokens(text))
    if attrs or not blocks:
        return False
    for name, labels, body in blocks:
        block_attrs, children = hcl_entries(body)
        if not is_identity_import(name, labels, block_attrs, children):
            return False
    return True


def without_identity_imports(text):
    offsets = {}
    tokens = hcl_tokens(text, source_offsets=offsets)
    spans = []
    _, blocks = hcl_entries(tokens, spans=spans)
    removals = []
    for (name, labels, body), (start_token, end_token) in zip(blocks, spans):
        attrs, children = hcl_entries(body)
        if not is_identity_import(name, labels, attrs, children):
            continue
        start, end = offsets[id(start_token)][0], offsets[id(end_token)][1]
        line_start = text.rfind('\n', 0, start) + 1
        if not text[line_start:start].strip():
            start = line_start
        line_end = text.find('\n', end)
        if line_end >= 0 and not text[end:line_end].strip():
            end = line_end + 1
        removals.append((start, end))
    for start, end in reversed(removals):
        text = text[:start] + text[end:]
    return text


def validate_configuration(text, *, snapshot):
    check_provider_source(text, snapshot=snapshot)
    tokens = hcl_tokens(text)
    _, blocks = hcl_entries(tokens)
    executable = False
    for name, labels, body in blocks:
        attrs, children = hcl_entries(body)
        if name == 'import' and not snapshot and is_identity_import(name, labels, attrs, children):
            pass
        elif name in ('module', 'import', 'removed'):
            raise ValueError('Review unsupported example block: ' + name)
        if name == 'terraform' and any(child[0] in ('backend', 'cloud') for child in children):
            raise ValueError('Do not execute an example with remote/shared Terraform state')
        if name == 'provider' and labels not in (['alicloud'], ['random']):
            raise ValueError('Only the mirrored alicloud and random Providers are supported')
        if name in ('resource', 'data'):
            if len(labels) != 2 or not isinstance(labels[0], str) or not labels[0].startswith(MIRRORED_TYPE_PREFIXES):
                raise ValueError('Review implicit/extra Provider or dynamic resource type')
            executable = True
        if snapshot and name == 'variable' and 'default' not in attrs:
            raise ValueError('Adapt the required variable explicitly: ' + '/'.join(labels))
    if not executable:
        raise ValueError('A complete scenario must contain a resource or data-source operation')
    if snapshot:
        for index, (kind, value) in enumerate(tokens):
            if kind == 'identifier' and value in ('file', 'templatefile', 'fileset') and tokens[index+1:index+2] == [('symbol', '(')]:
                raise ValueError('Adapt file-dependent inputs into the frozen mainTf explicitly')
            if kind == 'string' and value and re.fullmatch(r'<[^>]+>|your[-_].*', value, re.I):
                raise ValueError('Adapt placeholder input before running the example')


def _inventory(ref, doc, read, *, strict=True):
    text = read(ref, doc)
    if text is None:
        return None
    blocks = extract(doc, text, strict=strict)
    import_only_blocks = {block['index'] for block in blocks if identity_import_only(block['content'])}
    runnable_blocks = [block for block in blocks if block['index'] not in import_only_blocks]
    metadata = read(ref, manifest_path(doc))
    if metadata is None:
        if not runnable_blocks or linked_sources(doc, text):
            raise ValueError('Add ' + manifest_path(doc) +
                             ' to describe linked HCL inputs or explain why this page has no runnable examples')
        # Each fence is an independent candidate. Never concatenate fences or
        # inject configuration without a reviewed manifest.
        specs = [dict(id=f'example-{block["index"]}', blocks=[block['index']],
                      originalSha256=block['sha256'], ready=True,
                      assertions=[dict(id=check, check=check) for check in NATIVE_CHECKS])
                 for block in runnable_blocks]
    else:
        manifest = json.loads(metadata)
        if (not isinstance(manifest, dict) or type(manifest.get('version')) is not int
                or manifest['version'] != 1 or set(manifest) - {'version', 'cases', 'notApplicableReason'}):
            raise ValueError('Require version=1 in ' + manifest_path(doc))
        if (not runnable_blocks and not linked_sources(doc, text)
                and isinstance(manifest.get('notApplicableReason'), str) and manifest['notApplicableReason'].strip()
                and manifest.get('cases') == []):
            return dict(cases={}, blocks=blocks, metadata=metadata, text=text,
                        notApplicableReason=manifest['notApplicableReason'])
        specs = manifest.get('cases')
        if not isinstance(specs, list) or not specs:
            raise ValueError('Require a complete cases inventory in ' + manifest_path(doc))
    cases, covered = {}, set(import_only_blocks)
    for spec in specs:
        if not isinstance(spec, dict) or set(spec) - {
                'id', 'blocks', 'sourceFiles', 'fixtures', 'mainTf', 'originalSha256', 'ready', 'assertions',
                'documentationOnly'}:
            raise ValueError('Unsupported scenario fields in ' + manifest_path(doc))
        identifier, indices = spec.get('id'), spec.get('blocks', [])
        if (not isinstance(identifier, str) or not re.fullmatch(r'[A-Za-z0-9_-]{1,64}', identifier)
                or identifier in cases or not isinstance(indices, list)
                or any(type(index) is not int or not 1 <= index <= len(blocks) for index in indices)
                or len(set(indices)) != len(indices)):
            raise ValueError('Invalid/duplicate scenario or block selection in ' + manifest_path(doc))
        doc_only_reason = spec.get('documentationOnly')
        if doc_only_reason is not None and (not isinstance(doc_only_reason, str)
                                            or not doc_only_reason.strip()):
            raise ValueError('Require a documentationOnly reason in ' + manifest_path(doc))
        if doc_only_reason and set(spec) & {'sourceFiles', 'fixtures', 'mainTf', 'assertions'}:
            raise ValueError('A documentationOnly scene executes no copy; remove execution fields in '
                             + manifest_path(doc))
        fragments = [blocks[index-1] for index in indices]
        covered.update(indices)
        sources, fixtures = [], []
        for field, destination in (('sourceFiles', sources), ('fixtures', fixtures)):
            paths = spec.get(field, [])
            if not isinstance(paths, list) or len(set(paths)) != len(paths):
                raise ValueError('Require unique scenario ' + field)
            for file in paths:
                file = repository_path(file)
                if not file.endswith(('.tf', '.hcl')):
                    raise ValueError('Only frozen HCL files can be composed into mainTf: ' + file)
                value = read(ref, file)
                if value is None:
                    raise ValueError('Missing scenario input: ' + file)
                destination.append(dict(path=file, sha256=sha(value), content=value))
        original = '\n'.join([block['content'] for block in fragments] + [source['content'] for source in sources])
        execution = without_identity_imports(original + ''.join('\n' + fixture['content'] for fixture in fixtures))
        main_tf = spec.get('mainTf', execution)
        if not isinstance(main_tf, str) or not main_tf.strip():
            raise ValueError('Require a nonempty scenario mainTf')
        try:
            main_tf = with_snapshot_source(main_tf)
        except ValueError:
            # Preserve per-scene validation and historical/changed scene classification.
            pass
        case = dict(name=doc+'#'+identifier, id=identifier, document=doc,
                    line=fragments[0]['line'] if fragments else 1,
                    sourceSpans=[{key:block[key] for key in ('index', 'line', 'heading', 'sha256')} for block in fragments],
                    originalMainTf=original, originalSha256=sha(original), mainTf=main_tf,
                    mainTfSha256=sha(main_tf),
                    adaptationDiff=''.join(difflib.unified_diff(
                        original.splitlines(keepends=True), main_tf.splitlines(keepends=True),
                        fromfile='document-original', tofile='test-main.tf')),
                    sources=[{key:source[key] for key in ('path', 'sha256')} for source in sources],
                    fixtures=[{key:fixture[key] for key in ('path', 'sha256')} for fixture in fixtures],
                    assertions=spec.get('assertions'), ready=spec.get('ready'),
                    documentationOnly=doc_only_reason,
                    expectedOriginalSha256=spec.get('originalSha256'))
        case['fingerprint'] = sha(json.dumps({key:case[key] for key in (
            'originalSha256', 'expectedOriginalSha256', 'mainTfSha256', 'sources', 'fixtures', 'assertions',
            'ready', 'documentationOnly')},
            sort_keys=True, separators=(',', ':')))
        cases[identifier] = case
    if covered != set(range(1, len(blocks)+1)):
        raise ValueError('Unassigned example fragments in ' + manifest_path(doc))
    declared_sources = {source['path'] for case in cases.values() for source in case['sources']}
    if not linked_sources(doc, text) <= declared_sources:
        raise ValueError('Declare all linked HCL source files in ' + manifest_path(doc))
    return dict(cases=cases, blocks=blocks, metadata=metadata, text=text)


def validate_standalone_dependencies(text):
    tokens = hcl_tokens(text)
    _, blocks = hcl_entries(tokens)
    declared = set()
    for kind, labels, body in blocks:
        if kind in ('resource', 'data'):
            declared.add(tuple((['data'] if kind == 'data' else []) + labels))
        elif kind == 'variable':
            declared.add(('var', *labels))
        elif kind == 'locals':
            declared.update(('local', name) for name in hcl_entries(body)[0])
    # Check ordinary traversals. Terraform validate still checks templates
    # and dynamic expressions when the extracted scene reaches the runner.
    missing = set()
    for index, (kind, name) in enumerate(tokens):
        if kind != 'identifier' or index and tokens[index-1] == ('symbol', '.'):
            continue
        if name not in ('data', 'var', 'local') and not name.startswith(MIRRORED_TYPE_PREFIXES):
            continue
        width = 3 if name == 'data' else 2
        parts = tokens[index:index+width*2-1]
        if (len(parts) == width*2-1 and all(t[0] == 'identifier' for t in parts[::2])
                and all(t == ('symbol', '.') for t in parts[1::2])):
            address = tuple(value for _, value in parts[::2])
            if address not in declared:
                missing.add('.'.join(address))
    if missing:
        raise ValueError('Reference is outside this HCL fence: ' + ', '.join(sorted(missing)))


def validate_case(case):
    if case['originalSha256'] != case['expectedOriginalSha256']:
        raise ValueError('Source scenario changed; refresh its reviewed originalSha256: ' + case['name'])
    if case.get('documentationOnly'):
        # The scene documents inputs that the provider cannot create (external tables, pre-existing
        # accounts, ...). Keep it syntax-checked and visible, but never submit it as a lifecycle task.
        try:
            validate_configuration(case['originalMainTf'], snapshot=False)
        except ValueError as error:
            raise ValueError('Fix the invalid configuration in the source document: ' + str(error)) from error
        return
    if case['ready'] is not True:
        raise ValueError('Review scene dependencies, inputs and authorization: ' + case['name'])
    assertions = case['assertions']
    if (not isinstance(assertions, list) or not assertions
            or any(not isinstance(row, dict) or not isinstance(row.get('id'), str)
                   or not re.fullmatch(r'[A-Za-z0-9_.-]{1,64}', row['id'])
                   or row.get('check') not in NATIVE_CHECKS or set(row) - {'id', 'check'} for row in assertions)
            or len({row['id'] for row in assertions}) != len(assertions)):
        raise ValueError('Declare native checks explicitly; other prose/API assertions require QA: ' + case['name'])
    try:
        validate_configuration(case['originalMainTf'], snapshot=False)
    except ValueError as error:
        raise ValueError('Fix the invalid configuration in the source document: ' + str(error)) from error
    validate_configuration(case['mainTf'], snapshot=True)


def renamed_example_page(doc, prior, full_docs, changed, base, head, read):
    """Match only a type rename. The new page still goes through the full planner."""
    if not prior or doc in full_docs:
        return None
    root, filename = doc.rsplit('/', 1)
    old = 'alicloud_' + filename.removesuffix('.html.markdown')
    kind = 'resource' if root.endswith('/r') else 'data'
    # Require an actual declaration rather than a mention in prose or a comment.
    if not any(name == kind and labels[:1] == [old]
               for block in extract(doc, prior)
               for name, labels, _ in hcl_entries(hcl_tokens(block['content']))[1]):
        return None

    matches = []
    for target in full_docs & changed:
        directory, filename = target.rsplit('/', 1)
        if directory != root or read(base, target) is not None:
            continue
        if any(read(ref, manifest_path(target)) is not None for ref in (base, head)):
            continue
        new = 'alicloud_' + filename.removesuffix('.html.markdown')
        if re.sub(r'\b' + re.escape(old) + r'\b', new, prior) == read(head, target):
            matches.append(target)
    return matches[0] if len(matches) == 1 else None


def plan(base, head, full_docs, git, read):
    changed = set(git('diff', '--no-renames', '--name-only', base, head).splitlines())
    docs = set(full_docs) | {file for file in changed if file.startswith(DOC_ROOTS) and file.endswith('.html.markdown')}
    docs.update(document_path(file) for file in changed if file.startswith(MANIFEST_ROOT) and file.endswith('.json'))
    dependencies = set()
    # Every executable external source is declared in a sidecar; follow its exact paths.
    if any(file.endswith(('.tf', '.hcl')) for file in changed):
        for file in git('ls-tree', '-r', '--name-only', head, '--', MANIFEST_ROOT).splitlines():
            if not file.endswith('.json'):
                continue
            try:
                manifest = json.loads(read(head, file))
                inputs = {value for case in manifest.get('cases', [])
                          for field in ('sourceFiles', 'fixtures') for value in case.get(field, [])}
                if inputs & changed:
                    dependencies.add(document_path(file))
            except (ValueError, TypeError, AttributeError):
                docs.add(document_path(file))
        patterns = sorted({PurePosixPath(file).name for file in changed if file.endswith(('.tf', '.hcl'))})
        args = ['grep', '-l', '-I', '-F']
        for pattern in patterns:
            args.extend(['-e', pattern])
        try:
            matches = git(*args, head, '--', *DOC_ROOTS).splitlines()
        except subprocess.CalledProcessError as error:
            if error.returncode != 1:
                raise
            matches = []
        for match in matches:
            doc = match.split(':', 1)[1]
            if doc.endswith('.html.markdown') and linked_sources(doc, read(head, doc)) & changed:
                dependencies.add(doc)
        docs.update(dependencies)
    result = dict(examples=[], blocked=[], blockedCases=[], proseReview=[], notApplicable=[], unverified=[],
                  documentationOnly=[])
    for doc in sorted(docs):
        manifest = manifest_path(doc)
        direct = doc in changed or doc in dependencies or manifest in changed
        implicit = False
        try:
            implicit = read(head, manifest) is None and read(base, manifest) is None
            current_text, prior_text = read(head, doc), read(base, doc)
            if current_text is None:
                target = implicit and renamed_example_page(doc, prior_text, full_docs, changed, base, head, read)
                if target:
                    result['proseReview'].append(dict(document=doc, status='NOT_VERIFIED',
                        reason='Type renamed. Review wording and migration to ' + target))
                    continue
                raise ValueError('Removed document requires explicit scope review: ' + doc)
            if doc in full_docs or prior_text is not None and current_text != prior_text:
                result['proseReview'].append(dict(document=doc, status='NOT_VERIFIED',
                    reason='Lifecycle results do not prove wording; QA must verify affected assertions'))
            # Prose-only edits do not activate historical unchanged example defects.
            if (doc not in full_docs and doc not in dependencies and prior_text is not None and
                    read(head, manifest_path(doc)) == read(base, manifest_path(doc)) and
                    same_example_inputs(doc, prior_text, current_text)):
                continue
            current = _inventory(head, doc, read)
            try:
                prior = _inventory(base, doc, read, strict=False)
            except (ValueError, KeyError, TypeError):
                prior = None
            if prior and prior['metadata'] is not None and current['metadata'] is None:
                raise ValueError('Do not remove the reviewed scenario contract: ' + manifest_path(doc))
            if prior and set(prior['cases']) - set(current['cases']) and not current.get('notApplicableReason'):
                raise ValueError('Removed scenarios require explicit scope review: ' + doc)
            if current.get('notApplicableReason'):
                result['notApplicable'].append(dict(document=doc, reason=current['notApplicableReason']))
            prior_hashes = {case['fingerprint'] for case in (prior or {}).get('cases', {}).values()}
            for identifier, case in current['cases'].items():
                old = (prior or {}).get('cases', {}).get(identifier)
                unchanged = (case['fingerprint'] in prior_hashes if implicit
                             else old and case['fingerprint'] == old['fingerprint'])
                if doc not in full_docs and unchanged:
                    continue
                try:
                    validate_case(case)
                    if implicit:
                        validate_standalone_dependencies(case['mainTf'])
                except ValueError as error:
                    if implicit:
                        reason = (f'{doc}:{case["line"]}: {error}. '
                                  f'Declare the dependencies in this fence or compose the required inputs in {manifest}.')
                        if not direct or unchanged:
                            result['unverified'].append(dict(document=doc, scene=case['name'],
                                                             status='NOT_VERIFIED', reason=reason))
                            continue
                    else:
                        reason = f'{doc}:{case["line"]} ({case["id"]}): {error}. Review the source fence and {manifest}.'
                    result['blockedCases'].append({**case, 'error': str(error)})
                    result['blocked'].append(reason)
                    continue
                case['selectionReason'] = 'affected implementation/service' if doc in full_docs else 'changed scene/input/assertion'
                if case.get('documentationOnly'):
                    result['documentationOnly'].append(dict(document=doc, scene=case['name'],
                                                             reason=case['documentationOnly']))
                    continue
                result['examples'].append(case)
        except (ValueError, KeyError, TypeError) as error:
            reason = doc + ': ' + str(error)
            if implicit and not direct:
                result['unverified'].append(dict(document=doc, status='NOT_VERIFIED', reason=reason))
            else:
                result['blocked'].append(reason)
    return result


def verify_compatible_receipt(receipt, status, request, task_id):
    """Verify ACube's approval and bind it to both the current request and the original task."""
    if not receipt or 'compatibleHclReceipt' not in receipt:
        return None
    proof = receipt['compatibleHclReceipt']
    authorization = re.fullmatch(r'code-ci:[1-9][0-9]*/mr/([1-9][0-9]*)', str(request.get('authorizationRef')))
    keys = {'sourceId': 64, 'checkBaseSourceId': 64, 'commitSha': 40, 'baseCommitSha': 40}
    candidate = {key: request.get(key) for key in keys}
    if (not isinstance(proof, dict) or proof.get('policy') != 'verified-hcl-revision-v1'
            or request.get('mode') != 'hcl' or authorization is None
            or str(proof.get('mr')) != authorization[1] or receipt.get('reused') is not True
            or str(proof.get('taskId')) != str(task_id) or str(status.get('taskId')) != str(task_id)
            or receipt.get('sourceId') != request.get('sourceId') or proof.get('candidate') != candidate
            or proof.get('hclAction') != request.get('hclAction')
            or proof.get('mainTfSha256') != sha(request['mainTf'])):
        raise ValueError('Invalid compatible HCL receipt')
    origin = proof.get('origin')
    run_id = str(proof.get('originRunId'))
    executed = status.get('request')
    if (not isinstance(origin, dict) or origin.keys() != keys.keys() or origin == candidate
            or any(not isinstance(origin[key], str) or not re.fullmatch('[a-f0-9]{%d}' % size, origin[key])
                   for key, size in keys.items())
            or not re.fullmatch(r'[1-9][0-9]*', run_id) or not isinstance(executed, dict)
            or executed.get('authorizationRef') != f'code-ci:{run_id}/mr/{authorization[1]}'
            or any(executed.get(key) != value for key, value in origin.items())
            or any(executed.get(key) != request.get(key) for key in ('mode', 'hclAction', 'headRepo', 'baseRepo'))):
        raise ValueError('Compatible HCL origin does not match the original task')
    return proof


def validate_result(result, request):
    hcl = result.get('hcl') or {}
    if not isinstance(hcl, dict) or not isinstance(hcl.get('provider'), dict):
        raise ValueError('Missing Example Provider evidence')
    action = request.get('hclAction', 'example')
    if action not in ('example', 'lifecycle') or hcl.get('action') != action or hcl.get('mainTfSha256') != sha(request['mainTf']):
        raise ValueError('Example identity mismatch')
    provider = hcl['provider']
    binary = provider.get('binarySha256')
    if provider.get('sourceId') != request['sourceId'] or not isinstance(binary, str) or not re.fullmatch('[a-f0-9]{64}', binary):
        raise ValueError('Example Provider source/binary evidence mismatch')
    phases = hcl.get('phases')
    required_phases = EXAMPLE_PHASES if action == 'example' else LIFECYCLE_PHASES
    if (not isinstance(phases, list) or any(not isinstance(row, dict) for row in phases)
            or [row.get('name') for row in phases] != list(required_phases)):
        raise ValueError(f'Missing or reordered phase evidence for {action} mode')
    for row in phases:
        if (row.get('status') != 'passed' or row.get('timedOut') is True
                or type(row.get('exitCode')) not in (int, float)
                or row['exitCode'] not in ((0, 2) if row['name'] == 'plan' else (0,))):
            raise ValueError('Example phase did not pass: ' + str(row.get('name')))
    imported, cleanup = hcl.get('importCheck'), hcl.get('cleanup')
    if action == 'example' and (not isinstance(imported, dict)
                                or type(imported.get('mutations')) not in (int, float)
                                or imported['mutations'] != 0 or imported.get('policy') != 'provider-docs-v1'):
        raise ValueError('Example Import verification missing')
    if (not isinstance(cleanup, dict) or cleanup.get('attempted') is not True
            or cleanup.get('stateEmpty') is not True or cleanup.get('status') != 'success'):
        raise ValueError('Example cleanup proof missing: require successful destroy and empty state')


def proof(case, task_id):
    skip_import = example_action(case['document']) == 'lifecycle'
    assertions = []
    for row in case['assertions']:
        skipped = skip_import and row['check'] == 'import'
        assertions.append(dict(id=row['id'], check=row['check'],
                               result='SKIP' if skipped else 'PASS', taskId=str(task_id),
                               **({'reason': 'Import is not applicable to data-source documentation'}
                                  if skipped else {'evidence': 'result.hcl'})))
    return dict(document=case['document'], scenario=case['id'],
                originalSha256=case['originalSha256'], mainTfSha256=case['mainTfSha256'],
                sourceSpans=case['sourceSpans'], fixtures=case['fixtures'], sources=case['sources'],
                adaptationSha256=sha(case['adaptationDiff']),
                importStatus='SKIPPED_NOT_APPLICABLE' if skip_import else 'PASS',
                assertions=assertions,
                proseAssertions='NOT_VERIFIED')


if __name__ == '__main__':
    print('prose-only' if prose_only(*sys.argv[1:]) else 'check')
