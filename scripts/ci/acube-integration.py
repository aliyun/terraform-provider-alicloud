#!/usr/bin/env python3
"""Exact-SHA Code integration checks. CI orchestrates; ACube/FC executes."""
import argparse
import copy
from datetime import datetime
from decimal import Decimal, InvalidOperation
import hashlib
import http.client
import importlib.util
import itertools
import json
import os
from pathlib import Path
import re
import socket
import subprocess
import sys
import time
import urllib.error
import urllib.request

from acube_diagnostics import (REUSE_SCAN_LIMIT, acc_execution_counts, publish_acc_summary, publish_failure_index,
                               publish_planning_failure, publish_report, redact, report_directory, terminal_report)
import doc_examples
import acctest_verdict
import integration_receipts

REPOSITORY = 'code.alibaba-inc.com/opensource-tools/terraform-provider-alicloud'
BASE_URL = 'https://acube.aliyun-inc.com'
TERMINAL = {'success', 'failed', 'cancelled'}
REUSE_SCAN_SKIP_REASON = f'scan-limit-{REUSE_SCAN_LIMIT}'
MAX_CASES_PER_TASK = 8  # Bound long-running suites within the FC task timeout.
# How long ACube may stay unavailable in a row, e.g. while preproduction redeploys, before a safe call fails.
UNAVAILABLE_WINDOW_SECONDS = 5 * 60
REUSE_SPLIT_WINDOW_SECONDS = 5 * 60
EXAMPLES_TASK_TIMEOUT_SECONDS = 60 * 60
EXAMPLES_WAIT_SECONDS = 65 * 60
LOG_INDEX_WINDOW_SECONDS = 60
NO_PROGRESS_WINDOW_SECONDS = 15 * 60


def digest(value):
    return hashlib.sha256(json.dumps(value, sort_keys=True, separators=(',', ':')).encode()).hexdigest()


def numeric_id(value):
    # Aone numeric expressions may arrive as scientific notation (3.1030653e+07).
    if not re.fullmatch(r'[0-9]+(?:\.[0-9]+)?(?:[eE][+-]?[0-9]+)?',value or ''):
        raise ValueError('Missing numeric CI/MR identity')
    try:
        number = Decimal(value)
        if not 0 < number < 10**18 or number != number.to_integral_value():
            raise ValueError('Invalid CI/MR identity')
        return str(int(number))
    except InvalidOperation:
        raise ValueError('Invalid CI/MR identity') from None


def git(*args):
    value = subprocess.check_output(['git', *args]).decode('utf-8')
    return value if args[0] == 'show' else value.strip()


def content(head, file):
    return git('show', head + ':' + file)


def source_file(ref, file):
    entry = git('ls-tree', ref, '--', doc_examples.repository_path(file))
    if not entry:
        return None
    if entry.split()[0] not in ('100644', '100755'):
        raise ValueError('Scenario input must be a tracked regular file: ' + file)
    return content(ref, file)


def acceptance_scope(base, head):
    """Parse Git snapshots with the Go standard library; never compile Provider code."""
    try:
        value = subprocess.check_output(
            ['go', 'run', str(Path(__file__).with_name('accscope')/'main.go'),
             str(Path(__file__).with_name('accscope')/'layout.go'),
             '-base', base, '-head', head], text=True, stderr=subprocess.PIPE,
            env={**os.environ, 'GO111MODULE': 'off', 'GOWORK': 'off'})
        return json.loads(value)
    except subprocess.CalledProcessError as error:
        raise ValueError('Cannot establish ACC impact scope; no cloud tasks submitted: '
                         + (error.stderr or '')[:4000]) from None


def scope_blockers(scope, kind):
    blocked = scope.get('blocked', [])
    if kind != 'examples':
        return list(blocked)
    acc_only = set(scope.get('coverageBlockers', [])) | set(scope.get('accOnlyBlockers', []))
    return [reason for reason in blocked if reason not in acc_only]


def planning_diagnostic(reason):
    """Keep original evidence, add stable categories and actionable repair steps."""
    guide = 'scripts/ci/provider-layout.md'
    if reason.startswith('[LAYOUT'):
        code = reason.split(']', 1)[0][1:]
        fix = reason.split(' Fix: ', 1)[-1].split(' Guide: ', 1)[0]
    elif 'No AccTest cases for affected resource:' in reason:
        code = 'ACC001'
        fix = ('Resolve this file through register.go TypeName/Factory. For an actual entrypoint, add or restore '
               'TestAcc functions in its companion *_test.go. For a private helper, merge it into the owning '
               'resource/data source and merge its tests into the owner test file. Do not add an empty or skipped '
               'AccTest just to satisfy discovery; real coverage is required.')
        if ' Fix: ' in reason:
            reason, fix = reason.split(' Fix: ', 1)
    elif reason.startswith(('website/docs/r/', 'website/docs/d/')):
        code = 'DOC001'
        guide = 'scripts/ci/README-scopes.md#documentation-scenes-and-source-evidence'
        fix = ('Correct the indicated fence or scenario input at the reported location. '
               'CI supplies an omitted aliyun/alicloud source in the execution copy. '
               'For missing references, declare each listed dependency or group the required inputs in the scenario manifest.')
    elif 'test helper consumers' in reason:
        code = 'ACC002'
        fix = ('Find references to the named helper in both the base and head commits. For methods, inspect the '
               'receiver and interface dispatch. Keep private test helpers with the owning '
               'TestUnit/TestAcc functions; use explicit receiver/interface types where possible. If valid interface '
               'dispatch is still unresolved, provide the caller chain for maintainer review and a scope regression; '
               'do not rename the method or remove the test to bypass impact analysis.')
    elif 'registration' in reason or ':ServicePackage' in reason:
        code = 'ACC003'
        fix = ('Use literal TypeName/Factory entries in register.go and ensure each Factory resolves to one '
               'implementation. Preserve aliases. Separate registration-map edits from initialization/control-flow '
               'changes; unresolved registration logic requires maintainer impact review.')
    elif 'removed/renamed AccTest' in reason:
        code = 'ACC004'
        fix = ('Restore the acceptance case or identify its replacement and retained assertions. A filename-only '
               'move should preserve the TestAcc function name. Renaming/removing a case requires replacement '
               'coverage review; do not convert it into TestUnit or skip it.')
    elif 'consumer' in reason or 'receiver' in reason or 'service impact' in reason:
        code = 'ACC005'
        fix = ('Trace the named symbol to its production/test consumers in both base and head. Put single-entity '
               'logic in the owning implementation; put genuinely shared logic in service.go/service_<purpose>.go. '
               'Retain tests for every affected entity. Resolve ambiguous receivers explicitly or request maintainer '
               'review with the caller chain; unresolved does not mean unused.')
    else:
        code = 'SCOPE001'
        fix = ('Inspect the exact source and blocker in diagnostics/scope.json. Resolve build/dependency/fixture '
               'or document-contract ambiguity before retrying. Follow scripts/ci/README-scopes.md for document '
               'contracts; unsupported dynamic code needs maintainer scope review, not a blanket skip.')
    return {'code': code, 'reason': reason, 'fix': fix, 'guide': guide}


def plan(base, head, include_examples=True):
    scope = acceptance_scope(base, head)
    docs = set()
    if include_examples:
        for file in scope['resourceFiles'] if not scope_blockers(scope, 'examples') else []:
            name = Path(file).name
            if file.startswith('alicloud/service/') and name.startswith(('resource_', 'data_source_')):
                resolved = subprocess.check_output(['go', 'run', 'scripts/title/title_check.go', '-resolve', file], text=True)
                for line in resolved.splitlines():
                    parts = line.split('\t')
                    if len(parts) == 3 and parts[2] in ('resource', 'data_source'):
                        docs.add('website/docs/' + ('r/' if parts[2] == 'resource' else 'd/') +
                                 parts[1].removeprefix('alicloud_') + '.html.markdown')
            elif name.startswith(('resource_alicloud_', 'data_source_alicloud_')):
                kind = 'r/' if name.startswith('resource_') else 'd/'
                stem = re.sub(r'^(resource|data_source)_alicloud_', '', name).removesuffix('.go')
                docs.add('website/docs/' + kind + stem + '.html.markdown')
    document_plan = doc_examples.plan(base, head, docs, git, source_file) if include_examples else {}
    return {'version': 1, 'repository': REPOSITORY, 'base': base, 'head': head,
            'packages': scope['packages'], 'examples': document_plan.get('examples', []),
            'documentationOnly': document_plan.get('documentationOnly', []),
            'documents': document_plan, 'scope': scope}


class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args, **kwargs):
        raise ValueError('ACube redirects are not allowed')


class ReuseMatches(dict):
    def __init__(self, matches, reason='complete'):
        super().__init__(matches)
        self.reason = reason


class ReuseScanLimitReached(ValueError):
    def __init__(self):
        super().__init__(f'ACube reuse skipped after {REUSE_SCAN_LIMIT} history candidates; no reusable evidence confirmed')


class Client:
    def __init__(self, token):
        if not token or len(token) < 32:
            raise ValueError('ACUBE_PROVIDER_RUN_TOKEN is not configured')
        self.token = token
        self.opener = urllib.request.build_opener(NoRedirect)

    def call(self, method, path, body=None, deadline=None):
        payload = None if body is None else json.dumps(body).encode()
        request = urllib.request.Request(BASE_URL + '/api/v1/provider_runs' + path, data=payload, method=method,
            headers={'X-Provider-Run-Token': self.token, 'Content-Type': 'application/json'})
        # Replay only read-only queries, immutable receipt writes, or server-fenced submissions.
        safe = method == 'GET' or path in ('/sources/import', '/acctest/reusable-cases',
                                         '/integration-checks/reusable', '/integration-checks/results') or body and body.get('idempotencyKey')
        # Callers may share an absolute monotonic deadline across a batch of queries.
        deadline = min(time.monotonic() + UNAVAILABLE_WINDOW_SECONDS, deadline) if deadline is not None \
            else time.monotonic() + UNAVAILABLE_WINDOW_SECONDS
        for attempt in itertools.count():
            try:
                with self.opener.open(request, timeout=max(1, min(90, deadline - time.monotonic()))) as response:
                    reuse_proof = response.headers.get('X-AccTest-Reuse-Query')
                    reuse_limit = response.headers.get('X-AccTest-Reuse-Scan-Limit')
                    value = json.load(response)
                if not isinstance(value, dict) or value.get('code') != 'SUCCESS':
                    raise ValueError('Invalid ACube response')
                data = value.get('data')
                if path == '/integration-checks/environment':
                    valid = isinstance(data, str) and re.fullmatch(r'[0-9a-f]{64}', data)
                elif path == '/integration-checks/results':
                    valid = data is True
                else:
                    valid = isinstance(data, dict)
                if not valid:
                    raise ValueError('Invalid ACube response')
                if path == '/acctest/reusable-cases':
                    if reuse_proof == 'skipped-scan-limit-v1':
                        if value['data'] or reuse_limit != str(REUSE_SCAN_LIMIT):
                            raise ValueError('Invalid ACube reuse scan-limit response')
                        raise ReuseScanLimitReached()
                    partial = {'partial-time-budget-v1': 'time-budget',
                               'partial-scan-limit-v1': 'scan-limit',
                               'skipped-time-budget-v1': 'time-budget'}
                    if reuse_proof in partial:
                        if (reuse_proof == 'skipped-time-budget-v1' and data
                                or reuse_proof == 'partial-scan-limit-v1' and reuse_limit != str(REUSE_SCAN_LIMIT)):
                            raise ValueError('Invalid ACube partial reuse response')
                        return ReuseMatches(data, partial[reuse_proof])
                    if reuse_proof != 'complete-v1':
                        raise ValueError('ACube reuse query returned an unrecognized completion status; no missing-case submission is authorized')
                return value['data']
            except urllib.error.HTTPError as error:
                error.close()
                reason = 'HTTP ' + str(error.code)
                if error.code == 409 and path in ('/integration-checks/reusable', '/integration-checks/results'):
                    raise integration_receipts.ReceiptConflict('ACube HTTP 409') from None
                # A 500 on a read-only query is a transient server error on the same request, so it
                # shares the bounded backoff window; POSTs keep the original 429/502/503/504-only set.
                retryable = error.code in (429, 502, 503, 504) or (error.code == 500 and method == 'GET')
                if not safe or not retryable or time.monotonic() >= deadline:
                    raise ValueError('ACube HTTP ' + str(error.code)) from None
            except (urllib.error.URLError, TimeoutError, socket.timeout, ConnectionError,
                    http.client.BadStatusLine, http.client.IncompleteRead) as error:
                reason = type(error).__name__
                if not safe or time.monotonic() >= deadline:
                    raise ValueError('ACube unavailable; rerun the same CI run to recover the original receipt') from None
            remaining = max(0, deadline - time.monotonic())
            delay = max(0, min(2 ** attempt, 20, remaining))
            print(json.dumps({'acubeRetry': attempt + 1, 'attempt': attempt + 1, 'reason': reason,
                              'method': method, 'path': path, 'delay': delay, 'remaining': remaining}), flush=True)
            time.sleep(delay)


def parse_heartbeat(value):
    if not isinstance(value, str) or not value:
        return None
    try:
        return datetime.fromisoformat(value.replace('Z', '+00:00')).timestamp()
    except (ValueError, OverflowError, OSError):
        return None


def validate_result(status, request, *, require_pass=False):
    if not isinstance(status, dict) or status.get('status') not in ('success', 'failed'):
        raise ValueError('ACube task did not succeed')
    task_status = status['status']
    if task_status == 'failed' and request['mode'] != 'acctest':
        raise ValueError('ACube task did not succeed')
    result = status.get('result') or {}
    if not isinstance(result, dict):
        raise ValueError('Invalid ACube result')
    if task_status == 'failed' and (
            result.get('error') != 'Command or acceptance checks failed'
            or result.get('exitCode') not in (0, 1) or result.get('timedOut') is True
            or result.get('infrastructureFailure') or result.get('finalizationErrors')):
        raise ValueError('ACube task did not succeed')
    for key in ('sourceId', 'checkBaseSourceId', 'commitSha', 'baseCommitSha', 'mode'):
        if result.get(key) != request[key]: raise ValueError('Result identity mismatch: ' + key)
    case_failure = task_status == 'failed' and result.get('exitCode') in (0, 1)
    if type(result.get('exitCode')) not in (int, float) or (result['exitCode'] != 0 and not case_failure) or result.get('timedOut') is True:
        raise ValueError('Invalid successful result')
    if request['mode'] == 'acctest':
        if (result.get('accountSite') or 'domestic') != request.get('accountSite', 'domestic'):
            raise ValueError('AccTest account site mismatch')
        tests = result.get('tests') or {}
        cases = tests.get('cases') if isinstance(tests, dict) else None
        if (not isinstance(cases, list) or any(not isinstance(c, dict) for c in cases)
                or len(cases) != len(request['testCases']) or {c.get('name') for c in cases} != set(request['testCases'])):
            raise ValueError('Missing or duplicate AccTest results')
        if result.get('testDirectory') != request['variables']['TEST']:
            raise ValueError('AccTest directory mismatch')
        skipped = None
        for case in cases:
            outcome = case.get('result')
            if outcome not in ('PASS', 'SKIP', 'FAIL'):
                raise ValueError(f"AccTest returned a failed or invalid case result: {case['name']}")
            if outcome == 'SKIP' and skipped is None:
                skipped = case['name']
        failed = [case['name'] for case in cases if case['result'] == 'FAIL']
        if failed:
            cleanup = result.get('workspaceCleanup') or {}
            statistics_cleanup = result.get('cleanup')
            if statistics_cleanup is not None and not isinstance(statistics_cleanup, dict):
                raise ValueError('AccTest returned invalid cleanup metadata')
            skipped_count = sum(case['result'] == 'SKIP' for case in cases)
            if (not case_failure or result.get('timedOut') is not False or result.get('signal')
                    or result.get('stage') != 'complete' or not result.get('endedAt')
                    or result.get('executionStatus') != 'failed' or result.get('status') != 'failed'
                    or not isinstance(cleanup, dict)
                    or cleanup.get('rootAbsent') is not True
                    or cleanup.get('status') not in ('removed', 'already-absent')
                    or tests.get('missing') != 0 or tests.get('failed') != len(failed)
                    or tests.get('passed') != len(cases) - len(failed) - skipped_count
                    or tests.get('skipped') != skipped_count or (require_pass and skipped_count)
                    or (statistics_cleanup or {}).get('statisticsError')):
                raise ValueError('AccTest returned a failed or invalid case result: ' + ', '.join(failed))
            raise acctest_verdict.CaseFailures(failed)
        if task_status == 'failed':
            # The runner also emits this failure when any selected case skips.
            workspace_cleanup = result.get('workspaceCleanup', {'status': 'not-created'})
            if (skipped is None or result['exitCode'] != 0 or result.get('signal')
                    or not isinstance(workspace_cleanup, dict)
                    or workspace_cleanup.get('status') not in ('removed', 'already-absent', 'not-created')):
                raise ValueError('ACube task did not succeed')
        if require_pass and skipped is not None:
            raise ValueError(f'Expanded AccTest scope requires PASS for every selected case; skipped: {skipped}')
    else:
        doc_examples.validate_result(result, request)
    return result


def reusable_cases(client, request, split_deadline=None):
    value = client.call('POST', '/acctest/reusable-cases', request)
    if (not isinstance(value, dict) or set(value) - set(request['testCases'])
            or any(type(task) not in (str, int) or not re.fullmatch(r'[1-9][0-9]{0,18}', str(task))
                   for task in value.values())):
        raise ValueError('Invalid ACube case reuse receipt')
    matches = ReuseMatches({name: str(task) for name, task in value.items()}, getattr(value, 'reason', 'complete'))
    if matches.reason != 'time-budget' or len(request['testCases']) <= 1:
        return matches

    # A time-limited lookup can stop before visiting valid receipts. Keep its verified
    # hits and query smaller scopes under one deadline for this batch.
    remaining = [name for name in request['testCases'] if name not in matches]
    if split_deadline is None:
        split_deadline = time.monotonic() + REUSE_SPLIT_WINDOW_SECONDS
    middle = (len(remaining) + 1) // 2
    matches.reason = 'complete'
    for cases in (remaining[:middle], remaining[middle:]):
        if not cases:
            continue
        if time.monotonic() >= split_deadline:
            matches.reason = 'time-budget'
            break
        try:
            subset = reusable_cases(client, {**request, 'testCases': cases}, split_deadline)
        except ReuseScanLimitReached:
            subset = ReuseMatches({}, 'scan-limit')
        matches.update(subset)
        if matches.reason == 'complete':
            matches.reason = subset.reason
    return matches


def acc_batches(packages, international_cases):
    for package, cases in packages.items():
        if not cases:
            raise ValueError('Empty AccTest package selection: ' + package)
        international = set(international_cases.get(package, []))
        groups = ((package, 'domestic', [case for case in cases if case not in international]),
                  (package + '#intl', 'intl', [case for case in cases if case in international]))
        for group, site, selected in groups:
            for start in range(0, len(selected), MAX_CASES_PER_TASK):
                name = group if len(selected) <= MAX_CASES_PER_TASK else f'{group}#{start // MAX_CASES_PER_TASK + 1}'
                yield name, package, selected[start:start + MAX_CASES_PER_TASK], site


def execute(client, frozen, kind, run_id, output, poll=time.sleep, *, environment=None, recovery=False):
    if not re.fullmatch(r'[a-zA-Z0-9._:-]{1,128}', run_id):
        raise ValueError('Stable CI run ID required; CI identity value=' + repr(run_id[:128]))
    output.mkdir(parents=True, exist_ok=True, mode=0o700)
    output.chmod(0o700)
    report_directory(output)
    items = []
    if kind == 'acctest':
        items = list(acc_batches(frozen['packages'], frozen.get('scope', {}).get('internationalCases', {})))
    else:
        items = [(e['name'], None, e, None) for e in frozen['examples']]
    (output / 'plan.json').write_text(json.dumps(frozen, indent=2))
    (output / 'plan.json').chmod(0o600)
    scope_errors = scope_blockers(frozen.get('scope', {}), kind)
    full_packages = frozen.get('scope', {}).get('fullPackages', {}) if kind == 'acctest' else {}
    blockers = list(scope_errors)
    unverified_coverage = frozen.get('scope', {}).get('unverifiedCoverage', [])
    if kind == 'acctest' and unverified_coverage:
        (output / 'diagnostics' / 'acc-unverified-coverage.json').write_text(
            json.dumps(unverified_coverage, indent=2))
        for gap in unverified_coverage:
            print('AccTest coverage unverified: ' + gap, flush=True)
    if kind == 'examples':
        blockers.extend(frozen.get('documents', {}).get('blocked', []))
        inventory = {key:frozen.get('documents', {}).get(key, []) for key in (
            'proseReview', 'notApplicable', 'documentationOnly', 'unverified')}
        (output / 'diagnostics' / 'document-review.json').write_text(json.dumps(inventory, indent=2))
        print('Document review: ' + json.dumps(inventory), flush=True)
    if blockers:
        reason = 'AccTest scope could not be determined' if scope_errors else 'Document example validation could not be planned'
        report = {'status': 'blocked', 'head': frozen['head'], 'base': frozen['base'],
                  'error': reason + '; no cloud tasks submitted',
                  'scope': frozen.get('scope', {}), 'blockers': blockers}
        report['diagnostics'] = [planning_diagnostic(blocker) for blocker in blockers]
        target = output / 'diagnostics' / 'scope.json'
        target.write_text(json.dumps(report, indent=2))
        target.chmod(0o600)
        publish_planning_failure(kind, frozen['head'], frozen['base'], report['diagnostics'])
        for item in report['diagnostics']:
            print(f"CI planning blocker: {item['reason']}\n  Code: {item['code']}\n"
                  f"  Repair: {item['fix']}\n  Guide: {item['guide']}", file=sys.stderr, flush=True)
        print(f"Local recheck (no cloud tasks): CI_CHECK_BASE={frozen['base']} make ci-check-quick. "
              'After committing, inspect scope with GO111MODULE=off GOWORK=off go run '
              'scripts/ci/accscope/main.go scripts/ci/accscope/layout.go '
              f"-base {frozen['base']} -head HEAD; blocked must be empty.", file=sys.stderr, flush=True)
        raise ValueError(f"{report['error']} ({len(blockers)} blocker(s); see scope.json in CI diagnostics)")
    for package, reasons in sorted(full_packages.items()):
        print(f'Planned all {len(frozen["packages"][package])} AccTests in {package}:', *reasons, sep='\n  ', flush=True)
    if not items:
        if kind == 'acctest':
            publish_acc_summary(output, frozen['head'], [])
            if unverified_coverage:
                print('No runnable AccTests found for indirectly affected resources; see acc-unverified-coverage.json')
                return
        if kind == 'examples' and frozen.get('documents', {}).get('unverified'):
            print('No runnable examples selected; see unverified scenes in document-review.json'); return
        print('Not applicable: no ' + kind + ' changes in the complete range'); return
    capabilities = client.call('GET', '/capabilities')
    if (capabilities.get('submissionIdempotency') != 'oss-admission-v1'
            or kind == 'acctest' and capabilities.get('accTestReuseQuery') != 'complete-v1'
            or kind == 'examples' and not {doc_examples.example_action(value['document'])
                                           for _, _, value, _ in items} <= set(capabilities.get('hclActions', []))):
        raise ValueError('ACube CI capability is not deployed; no cloud task submission authorized')
    sources = [client.call('POST', '/sources/import', {'repository': REPOSITORY, 'commitSha': frozen[key]}) for key in ('head','base')]
    if any(not re.fullmatch('[a-f0-9]{64}', s.get('sourceId', '')) for s in sources): raise ValueError('Invalid source import')
    failures = []
    failure_entries = []
    review_batches = []
    pending = []
    reuse_plans = []

    def record_failure(report, report_file):
        summary = (report.get('failureSummary') or report.get('error')
                   or report.get('validationError') or 'ACube task failed')
        failures.append({'name': report['name'], 'taskId': report['taskId'], 'error': summary})
        failure_entries.append({'taskId': report['taskId'], 'name': report['name'],
                                'failureCategory': report.get('failureCategory'),
                                'failedPhase': report.get('failedPhase'), 'failureSummary': summary,
                                'nextStep': report.get('nextStep'), 'reportFile': report_file})
        publish_failure_index(output, kind, run_id, failure_entries)
        event = {'runId': run_id, 'job': 'IntegrationTest' if kind == 'acctest' else 'DocsExampleTest',
                 'taskId': report['taskId'], 'name': report['name'],
                 'failedPhase': report.get('failedPhase'), 'failureSummary': summary}
        print('HIGHLIGHT__[ERROR] ' + redact(json.dumps(event, ensure_ascii=False), limit=4000), flush=True)

    def waiting_failure(item_file, task_id, record, status, message, last_heartbeat=None):
        item_file.write_text(json.dumps({**record, 'status': status, 'logs': {}}, indent=2))
        item_file.chmod(0o600)
        report = terminal_report(record['name'], task_id, status, record['request'], message, {})
        report['nextStep'] = ('Inspect the remote task and resume original receipt ' + task_id
                              + '; local waiting stopped without changing remote task state.')
        report['diagnosticWarning'] = 'Local wait ended before a terminal ACube result; original receipt retained'
        if last_heartbeat:
            report['lastHeartbeatAt'] = last_heartbeat[0]
        report_file = publish_report(output, report)
        record_failure(report, report_file)
    acc_rows = {name: dict(name=name, total=len(cases), reused=None, toRun=None,
                          reuseValidation='unconfirmed', originalTaskIds=[], stage='reuse-query',
                          executed=0, passed=0, failed=0, skipped=0, unknown=len(cases))
                for name, _, cases, _ in items} if kind == 'acctest' else {}
    receipt_directory = output
    if environment:
        receipt_directory = output / ('receipts-' + environment)
        receipt_directory.mkdir(exist_ok=True, mode=0o700)
    for name, package, value, site in items:
        request = {'sourceId': sources[0]['sourceId'], 'checkBaseSourceId': sources[1]['sourceId'],
                   'commitSha': frozen['head'], 'baseCommitSha': frozen['base'], 'headRepo': REPOSITORY, 'baseRepo': REPOSITORY,
                   'mode': 'acctest' if kind == 'acctest' else 'hcl',
                   'timeoutSeconds': EXAMPLES_TASK_TIMEOUT_SECONDS if kind == 'examples' else 21600,
                   'authorizationRef': 'code-ci:' + run_id + '/mr/' + str(frozen.get('mergeRequestId') or 'none')}
        if kind == 'acctest':
            request.update(testCases=value, variables={'TEST': package}, testConcurrency=2)
            if site == 'intl':
                request['accountSite'] = site
        else:
            request.update(mainTf=value['mainTf'], hclAction=doc_examples.example_action(value['document']))
        # A documentation inventory/contract cannot change an identical ACC submission key.
        identity = {'run':run_id, 'kind':kind, 'name':name, 'request':request}
        if environment:
            identity['environment'] = environment
        request['idempotencyKey'] = 'ci-v1-' + digest(identity)
        item_file = receipt_directory / (digest(name) + '.json')
        try:
            reused_cases = {}
            reuse_skip_reason = None
            reuse_query_status = 'complete'
            candidate = copy.deepcopy(request)
            saved = json.loads(item_file.read_text()) if item_file.exists() else None
            if saved is not None:
                if not isinstance(saved, dict) or saved.get('candidateRequest') != candidate:
                    raise ValueError('Saved submission identity differs; retain original evidence and use a new output directory')
                reused_cases = saved.get('reusedCases', {})
                reuse_skip_reason = saved.get('reuseSkipReason')
                reuse_query_status = saved.get('reuseQueryStatus', 'complete')
                if reuse_query_status not in ('complete', 'time-budget', 'scan-limit'):
                    raise ValueError('Invalid saved reuse query status')
                if (reuse_skip_reason not in (None, REUSE_SCAN_SKIP_REASON)
                        or reuse_skip_reason is not None and reused_cases):
                    raise ValueError('Invalid saved reuse skip reason; reconcile the original record')
                if (not isinstance(reused_cases, dict) or set(reused_cases) - set(candidate.get('testCases', []))
                        or any(not isinstance(task, str) or not re.fullmatch(r'[1-9][0-9]{0,18}', task)
                               for task in reused_cases.values())):
                    raise ValueError('Invalid saved reuse references; reconcile the original record')
            elif kind == 'acctest' and not recovery and (capabilities.get('accTestCaseReuse') == 'exact-source-v1'
                    or capabilities.get('accTestContentReuse') == 'whole-source-and-comments-v1'):
                try:
                    reused_cases = reusable_cases(client, candidate)
                    reuse_query_status = reused_cases.reason
                except ReuseScanLimitReached:
                    reuse_skip_reason = REUSE_SCAN_SKIP_REASON
            if kind == 'acctest':
                request = copy.deepcopy(candidate)
                request['testCases'] = [case for case in value if case not in reused_cases]
                if reused_cases:
                    print(json.dumps({'name': name, 'reusedCases': reused_cases}), flush=True)
            expected_request = None if kind == 'acctest' and not request['testCases'] else request
            if saved is not None and saved.get('request') != expected_request:
                raise ValueError('Saved remainder differs; reconcile the original submission')
            record = saved or {'name': name, 'candidateRequest': candidate, 'request': request,
                               'reusedCases': reused_cases, 'submission': 'UNKNOWN'}
            if reuse_skip_reason:
                record['reuseSkipReason'] = reuse_skip_reason
                print(f'ACC 复用已跳过：{name}，扫描达到 {REUSE_SCAN_LIMIT} 条上限，本计划全部执行', flush=True)
            if kind == 'acctest':
                record['reuseQueryStatus'] = reuse_query_status
                acc_rows[name].update(stage='execution', reuseQueryStatus=reuse_query_status,
                    reused=0 if not reused_cases else None, toRun=len(request['testCases']),
                    reuseValidation='pending' if reused_cases else 'skipped-limit' if reuse_skip_reason
                    else 'query-limited' if reuse_query_status != 'complete' else 'not-needed',
                    originalTaskIds=sorted(set(reused_cases.values())))
                acc_rows[name].update(executed=None, passed=None, failed=None, skipped=None,
                                      unknown=len(request['testCases']))
                if reuse_query_status != 'complete':
                    print('ACC 复用查询达到' + ('时间预算' if reuse_query_status == 'time-budget' else '扫描上限')
                          + '：保留已核验命中 ' + str(len(reused_cases)) + ' 项，仅补跑剩余 '
                          + str(len(request['testCases'])) + ' 项', flush=True)
                if not request['testCases']:
                    acc_rows[name].update(executed=0, passed=0, failed=0, skipped=0)
                print('ACC 用例分配：' + name + '，总数=' + str(len(value)) + '，复用候选='
                      + str(len(reused_cases)) + '，需执行（补跑）=' + str(len(request['testCases'])), flush=True)
            if reused_cases:
                reuse_plans.append((item_file, candidate, reused_cases))
            if kind == 'examples':
                record['example'] = value
            if kind == 'acctest' and not request['testCases']:
                record.update(request=None, submission='reused')
                item_file.write_text(json.dumps(record, indent=2))
                item_file.chmod(0o600)
                continue
            # Keep the original references even if the remainder's submission receipt is lost.
            item_file.write_text(json.dumps(record, indent=2))
            item_file.chmod(0o600)
            receipt = record.get('receipt') or client.call('POST', '', request)
            task_id = str(receipt.get('taskId', ''))
            if not re.fullmatch(r'[1-9][0-9]{0,18}', task_id):
                raise ValueError('Missing submission receipt; recover using the same run ID')
            record.update(receipt=receipt, submission='accepted')
            if kind == 'acctest': acc_rows[name]['taskId'] = task_id
            item_file.write_text(json.dumps(record, indent=2))
            submitted_at = time.monotonic()
            wait_seconds = EXAMPLES_WAIT_SECONDS if kind == 'examples' else 8 * 3600
            pending.append((item_file, task_id, record, submitted_at + wait_seconds,
                            submitted_at, None, submitted_at))
            print(json.dumps({'name': name, 'taskId': task_id, 'sourceId': request['sourceId'],
                              'reused': receipt.get('reused')}), flush=True)
        except ValueError as error:
            if kind == 'acctest':
                acc_rows[name]['error'] = redact(error)
            failures.append({'name': name, 'error': str(error)})

    # FC admits each batch according to its capacity. Observe every receipt
    # without making the next submission wait for this batch to finish.
    while pending:
        running = []
        round_deadline = time.monotonic() + UNAVAILABLE_WINDOW_SECONDS
        for item_file, task_id, record, deadline, submitted_at, last_heartbeat, heartbeat_changed_at in pending:
            try:
                status = client.call('GET', '/' + task_id, deadline=round_deadline)
                now = time.monotonic()
                if status.get('status') not in TERMINAL:
                    result = status.get('result') or {}
                    heartbeat = result.get('heartbeatAt') if isinstance(result, dict) else None
                    parsed_heartbeat = parse_heartbeat(heartbeat)
                    if parsed_heartbeat is not None:
                        if last_heartbeat is None or parsed_heartbeat > last_heartbeat[1]:
                            last_heartbeat = (heartbeat, parsed_heartbeat)
                            heartbeat_changed_at = now
                        elif now - heartbeat_changed_at >= NO_PROGRESS_WINDOW_SECONDS:
                            waiting_failure(
                                item_file, task_id, record, status,
                                f'NO_PROGRESS: heartbeat did not advance for {NO_PROGRESS_WINDOW_SECONDS} seconds; '
                                + 'resume original receipt ' + task_id, last_heartbeat)
                            continue
                    if now >= deadline:
                        waiting_failure(item_file, task_id, record, status,
                                        'CI wait expired; resume original receipt ' + task_id)
                        continue
                    row = {'acubeHeartbeat': 'IntegrationTest' if kind == 'acctest' else 'DocsExampleTest',
                           'pending': len(pending), 'taskId': task_id, 'name': redact(record['name']),
                           'status': redact(status.get('status', 'unknown')),
                           'elapsed': max(0, int(now - submitted_at)),
                           'remaining': max(0, int(deadline - now))}
                    if isinstance(result, dict):
                        for key in ('startedAt', 'heartbeatAt', 'lastLogAt'):
                            if result.get(key) is not None:
                                row[key] = redact(result[key], limit=200)
                    print(json.dumps(row, ensure_ascii=False), flush=True)
                    running.append((item_file, task_id, record, deadline, submitted_at,
                                    last_heartbeat, heartbeat_changed_at))
                    continue
                logs = {}
                log_warning = None
                try:
                    logs = client.call('GET', '/' + task_id + '/logs',
                                       deadline=time.monotonic() + LOG_INDEX_WINDOW_SECONDS)
                except ValueError:
                    log_warning = 'Remote log index unavailable; original task result retained'
                item_file.write_text(json.dumps({**record, 'status': status, 'logs': logs}, indent=2))
                item_file.chmod(0o600)
                validation_error = None
                failed_cases = []
                reuse_proof = None
                try:
                    request = record['request']
                    reuse_proof = doc_examples.verify_compatible_receipt(record.get('receipt'), status, request, task_id)
                    executed_request = {**request, **reuse_proof['origin']} if reuse_proof else request
                    validate_result(status, executed_request,
                                    require_pass=request.get('variables', {}).get('TEST') in full_packages)
                except acctest_verdict.CaseFailures as error:
                    validation_error = str(error)
                    failed_cases = error.names
                except ValueError as error:
                    validation_error = str(error)
                report = terminal_report(record['name'], task_id, status, record['request'], validation_error, logs)
                if kind == 'acctest':
                    acc_rows[record['name']].update(acc_execution_counts(status, record['request']['testCases']))
                if not validation_error and report['taskStatus'] == 'failed':
                    report['status'] = 'success'
                    report['taskError'] = report.pop('error')
                if record.get('example') and not validation_error:
                    report['example'] = doc_examples.proof(record['example'], task_id)
                    if reuse_proof:
                        report['example']['reusedFrom'] = {
                            'taskId': str(task_id), 'runId': str(reuse_proof['originRunId']), **reuse_proof['origin'],
                        }
                if log_warning:
                    report['diagnosticWarning'] = log_warning
                report_file = publish_report(output, report)
                if validation_error:
                    record_failure(report, report_file)
                    if failed_cases and report.get('logExcerpt'):
                        review_batches.append(dict(package=request['variables']['TEST'], taskId=task_id,
                                                   failedCases=failed_cases, logExcerpt=report['logExcerpt'],
                                                   caseErrors=report.get('caseErrors', {}),
                                                   executedCases={c['name']: c['result'] for c in status['result']['tests']['cases']},
                                                   reusedCases=record['reusedCases']))
            except ValueError as error:
                failures.append({'name': record['name'], 'taskId': task_id, 'error': redact(error)})
        pending = running
        if pending:
            poll(30)
    for item_file, candidate, initial in reuse_plans:
        validation_status = 'unconfirmed'
        try:
            # The service rechecks runner epochs, newer failures and independent PASS invocations.
            validation_request = copy.deepcopy(candidate)
            validation_request['testCases'] = sorted(initial)
            current = reusable_cases(client, validation_request)
            validation_status = current.reason
            if not set(initial) <= set(current):
                if current.reason != 'complete':
                    raise ValueError('Reused AccTest evidence revalidation incomplete (' + current.reason
                                     + '); original references retained, validity unconfirmed')
                raise ValueError('Reused AccTest evidence was revoked/invalidated; original references retained')
            record = json.loads(item_file.read_text())
            record['currentReusedCases'] = {name:current[name] for name in initial}
            record['reuseValidation'] = 'passed'
            acc_rows[record['name']].update(reused=len(initial), reuseValidation='verified')
            record.pop('reuseValidationError', None)
            item_file.write_text(json.dumps(record, indent=2))
            item_file.chmod(0o600)
            report = dict(status='success', candidateCommitSha=candidate['commitSha'],
                          evidenceScope='REUSED_CASES_ONLY', initialReusedCases=initial,
                          currentReusedCases=record['currentReusedCases'])
            (output/'diagnostics'/('reuse-'+item_file.name)).write_text(json.dumps(report, indent=2))
            print('ACC reuse verified: ' + json.dumps(report), flush=True)
        except ValueError as error:
            record = json.loads(item_file.read_text())
            record.update(reuseValidation='invalid' if validation_status == 'complete' else 'unconfirmed',
                          reuseRevalidationStatus=validation_status, reuseValidationError=str(error))
            acc_rows[record['name']].update(reused=None, reuseValidation='unconfirmed')
            item_file.write_text(json.dumps(record, indent=2))
            (output/'diagnostics'/('reuse-'+item_file.name)).write_text(json.dumps(
                dict(status='blocked', candidateCommitSha=candidate['commitSha'],
                     initialReusedCases=initial, error=str(error)), indent=2))
            failures.append(dict(reusedCases=initial, error=str(error)))
    if kind == 'acctest':
        rows = list(acc_rows.values())
        if (review_batches and len(review_batches) == len(failures) and frozen.get('mergeRequestId')
                and not unverified_coverage and all(row.get('unknown') == 0 for row in rows)
                and any(row['passed'] or row['reused'] for row in rows)):
            if acctest_verdict.review(client, frozen, run_id, rows, review_batches, output, poll):
                failures.clear()
        publish_acc_summary(output, frozen['head'], rows, bool(failures))
    if failures: raise ValueError(json.dumps(failures))


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument('--kind', choices=['acctest','examples'], required=True)
    parser.add_argument('--plan-only', action='store_true')
    parser.add_argument('--output', default='.acube-ci')
    args = parser.parse_args()
    spec = importlib.util.spec_from_file_location('change_range', Path(__file__).with_name('aone-range.py'))
    ranges = importlib.util.module_from_spec(spec); spec.loader.exec_module(ranges)
    base = None
    try:
        base, head = ranges.resolve(os.environ)
        frozen = plan(base, head, include_examples=args.kind == 'examples' or args.plan_only)
    except (ValueError, subprocess.CalledProcessError) as error:
        if not args.plan_only:
            checkout = subprocess.run(['git', 'rev-parse', '--verify', 'HEAD'], capture_output=True, text=True)
            reason = str(error) if isinstance(error, ValueError) else f'{error.cmd[0]} failed (exit {error.returncode})'
            fix = ('Verify the checkout SHA and fetch the MR target and comparison base before retrying.'
                   if base is None else 'Run the failed planning step at this commit with the same base. '
                   'Inspect the planner error in the job log, correct the indicated input, and retry.')
            publish_planning_failure(args.kind, checkout.stdout.strip() or '无法解析', base or '无法解析',
                                     [dict(code='PLAN001', reason=reason, fix=fix)])
        raise
    mr_id = os.environ.get('CODE_MR_ID','')
    frozen['mergeRequestId'] = None if mr_id in ('','null') else numeric_id(mr_id)
    if args.plan_only:
        print(json.dumps(frozen, indent=2)); return
    integration_receipts.run(Client(os.environ.get('ACUBE_PROVIDER_RUN_TOKEN')), frozen, args.kind,
            numeric_id(os.environ.get('ACUBE_CI_RUN_ID','')), Path(args.output), execute)

if __name__ == '__main__':
    try: main()
    except (ValueError, subprocess.CalledProcessError) as error:
        print('Integration check failed: ' + (str(error) if isinstance(error,ValueError) else 'Cannot resolve exact source plan'), file=sys.stderr)
        sys.exit(1)
