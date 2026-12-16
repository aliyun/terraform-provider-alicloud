import contextlib
import copy
import importlib.util
import io
import json
import os
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch

spec = importlib.util.spec_from_file_location('reuse_integration', Path(__file__).with_name('acube-integration.py'))
m = importlib.util.module_from_spec(spec)
spec.loader.exec_module(m)

CASES = ['TestAccOne', 'TestAccTwo']
PACKAGE = 'alicloud/service/demo'


class Client:
    def __init__(self, lookups, capabilities=None, submission_error=None):
        self.lookups = iter(lookups)
        self.capabilities = capabilities or {'accTestContentReuse': 'whole-source-and-comments-v1'}
        self.submission_error = submission_error
        self.calls, self.submissions, self.queries = [], [], []

    def call(self, method, path, body=None, deadline=None):
        self.calls.append((method, path))
        if path == '/capabilities':
            return {'submissionIdempotency': 'oss-admission-v1', 'accTestReuseQuery': 'complete-v1', **self.capabilities}
        if path == '/sources/import':
            return {'sourceId': ('a' if body['commitSha'] == 'c'*40 else 'b')*64}
        if path == '/acctest/reusable-cases':
            self.queries.append(copy.deepcopy(body))
            value = next(self.lookups)
            if isinstance(value, Exception):
                raise value
            return value
        if path == '':
            self.submissions.append(copy.deepcopy(body))
            if self.submission_error:
                raise self.submission_error
            return {'taskId': 43}
        if path == '/43/logs':
            return {}
        if path == '/43':
            request = self.submissions[-1]
            return {'status': 'success', 'result': {**request, 'exitCode': 0,
                    'testDirectory': request['variables']['TEST'],
                    'tests': {'cases': [{'name': name, 'result': 'PASS'} for name in request['testCases']]}}}
        raise AssertionError((method, path))


class ReuseTest(unittest.TestCase):
    def setUp(self):
        summary = patch.dict(os.environ, {'AONE_CI_SUMMARY_MD': ''})
        summary.start()
        self.addCleanup(summary.stop)

    def frozen(self):
        return dict(head='c'*40, base='d'*40, mergeRequestId='123', packages={PACKAGE: CASES[:]},
                    examples=[], documents={'blocked': ['Unreviewed documentation scene']}, scope={'blocked': []})

    def run_plan(self, client, frozen=None, expected_error=None):
        frozen = frozen or self.frozen()
        original = copy.deepcopy(frozen)
        with tempfile.TemporaryDirectory() as root, contextlib.redirect_stdout(io.StringIO()):
            output = Path(root)
            if expected_error:
                with self.assertRaisesRegex(ValueError, expected_error):
                    m.execute(client, frozen, 'acctest', 'run-123', output)
            else:
                m.execute(client, frozen, 'acctest', 'run-123', output)
            record_file = output / (m.digest(PACKAGE) + '.json')
            record = json.loads(record_file.read_text()) if record_file.exists() else None
            reports = [json.loads(path.read_text()) for path in (output/'diagnostics').glob('reuse-*.json')]
            if record_file.exists():
                self.assertEqual(record_file.stat().st_mode & 0o777, 0o600)
        self.assertEqual(frozen, original)
        return record, reports

    def test_fully_reused_shard_does_not_skip_remaining_cases(self):
        cases = [f'TestAccDemo{i:02}' for i in range(15)]
        frozen = self.frozen()
        frozen['packages'] = {PACKAGE: cases}
        hits = dict.fromkeys(cases[:8], 41)
        client = Client([hits, {}, hits])
        with tempfile.TemporaryDirectory() as root:
            m.execute(client, frozen, 'acctest', 'run-123', Path(root))
            summary = json.loads((Path(root) / 'diagnostics/acc-summary.json').read_text())
        self.assertEqual([q['testCases'] for q in client.queries], [cases[:8], cases[8:], cases[:8]])
        self.assertEqual([s['testCases'] for s in client.submissions], [cases[8:]])
        self.assertEqual([row['name'] for row in summary['packages']], [PACKAGE + '#1', PACKAGE + '#2'])
        self.assertEqual((summary['total'], summary['reused'], summary['passed']), (15, 8, 7))

    def test_expanded_package_accepts_complete_revalidated_pass_evidence(self):
        frozen = self.frozen()
        frozen['scope']['fullPackages'] = {PACKAGE: ['unresolved receiver']}
        hits = {name: 41 for name in CASES}
        for remaining in (CASES, CASES[1:], []):
            with self.subTest(remaining=remaining):
                reusable = {name: task for name, task in hits.items() if name not in remaining}
                client = Client([reusable, reusable])
                self.run_plan(client, frozen)
                self.assertEqual([r['testCases'] for r in client.submissions], [remaining] if remaining else [])
                if reusable:
                    self.assertEqual(client.queries[1], {**client.queries[0], 'testCases': sorted(reusable)})
        revoked = Client([hits, {}])
        self.run_plan(revoked, frozen, expected_error='revoked/invalidated')
        self.assertEqual(revoked.submissions, [])

    def test_all_hits_keep_original_task_references_without_submitting_or_inspecting_whole_batch(self):
        for capability in ({'accTestCaseReuse': 'exact-source-v1'},
                           {'accTestContentReuse': 'whole-source-and-comments-v1'}):
            with self.subTest(capability=capability):
                client = Client([{'TestAccOne': 41, 'TestAccTwo': 42}]*2, capabilities=capability)
                record, reports = self.run_plan(client)
                self.assertEqual(client.submissions, [])
                self.assertEqual(client.queries[0]['testCases'], CASES)
                self.assertEqual(client.queries[0], client.queries[1])
                self.assertEqual(record['submission'], 'reused')
                self.assertIsNone(record['request'])
                self.assertEqual(record['candidateRequest']['commitSha'], 'c'*40)
                self.assertEqual(record['reusedCases'], {'TestAccOne': '41', 'TestAccTwo': '42'})
                self.assertEqual(reports[0]['evidenceScope'], 'REUSED_CASES_ONLY')
                self.assertFalse(any(path in ('/41', '/42') for _, path in client.calls))

    def test_partial_hits_run_only_missing_cases_and_keep_full_frozen_request(self):
        client = Client([{'TestAccOne': 42}]*2)
        record, reports = self.run_plan(client)
        self.assertEqual([request['testCases'] for request in client.submissions], [['TestAccTwo']])
        self.assertEqual(record['candidateRequest']['testCases'], CASES)
        self.assertEqual(record['request']['testCases'], ['TestAccTwo'])
        self.assertEqual(record['reusedCases'], {'TestAccOne': '42'})
        self.assertEqual(record['status']['status'], 'success')
        self.assertEqual(reports[0]['status'], 'success')

    def test_28562_mixed_site_suite_uses_intl_reuse_or_submits_only_the_intl_remainder(self):
        domestic = [f'TestAccDomestic{i}' for i in range(9)]
        international = 'TestAccIntlAccount'
        frozen = self.frozen()
        frozen['packages'] = {PACKAGE: [*domestic, international]}
        frozen['scope']['internationalCases'] = {PACKAGE: [international]}
        domestic_hits = [dict.fromkeys(domestic[:8], 41), dict.fromkeys(domestic[8:], 41)]
        domestic_queries = [('domestic', domestic[:8]), ('domestic', domestic[8:])]
        for reused in (True, False):
            with self.subTest(reused=reused), tempfile.TemporaryDirectory() as root, contextlib.redirect_stdout(io.StringIO()):
                intl_hits = {international: 40516} if reused else {}
                lookups = domestic_hits + [intl_hits] + domestic_hits + ([intl_hits] if reused else [])
                client = Client(lookups)
                output = Path(root)
                m.execute(client, frozen, 'acctest', '28562', output)
                self.assertEqual(
                    [(q.get('accountSite', 'domestic'), q['testCases']) for q in client.queries],
                    domestic_queries + [('intl', [international])] + domestic_queries
                    + ([('intl', [international])] if reused else []))
                record = json.loads((output / (m.digest(PACKAGE + '#intl') + '.json')).read_text())
                self.assertEqual(record['candidateRequest'], client.queries[2])
                self.assertEqual(len(client.submissions), 0 if reused else 1)
                if reused:
                    self.assertEqual(record['reusedCases'], {international: '40516'})
                else:
                    self.assertEqual(client.submissions[0], client.queries[2])

    def test_intl_result_requires_an_intl_account(self):
        request = {'mode': 'acctest', 'sourceId': 'a'*64, 'checkBaseSourceId': 'b'*64,
                   'commitSha': 'c'*40, 'baseCommitSha': 'd'*40, 'accountSite': 'intl'}
        for site in ('domestic', None):
            with self.subTest(site=site), self.assertRaisesRegex(ValueError, 'AccTest account site mismatch'):
                result = {**request, 'exitCode': 0, 'accountSite': site}
                m.validate_result({'status': 'success', 'result': result}, request)

    def test_scan_limit_runs_every_case_and_preserves_skip_reason_when_resuming(self):
        client = Client([m.ReuseScanLimitReached()])
        with tempfile.TemporaryDirectory() as root, contextlib.redirect_stdout(io.StringIO()) as log:
            output, summary = Path(root) / 'output', Path(root) / 'summary.md'
            with patch.dict(os.environ, {'AONE_CI_SUMMARY_MD': str(summary)}):
                for _ in range(2):
                    m.execute(client, self.frozen(), 'acctest', 'run-123', output)
            record = json.loads((output / (m.digest(PACKAGE) + '.json')).read_text())
            report = json.loads((output / 'diagnostics/acc-summary.json').read_text())
            self.assertIn('超限不复用（1024 条）', summary.read_text())
            self.assertIn('本计划全部执行', log.getvalue())
        self.assertEqual(len(client.queries), 1)
        self.assertEqual(len(client.submissions), 1)
        self.assertEqual(client.submissions[0]['testCases'], CASES)
        self.assertEqual(record['reusedCases'], {})
        self.assertEqual(record['reuseSkipReason'], 'scan-limit-1024')
        self.assertEqual(record['receipt']['taskId'], 43)
        self.assertEqual((report['total'], report['reused'], report['toRun']), (2, 0, 2))
        self.assertEqual(report['packages'][0]['reuseValidation'], 'skipped-limit')

    def test_resume_rejects_unknown_skip_reasons_without_replaying_or_rewriting_original_receipt(self):
        for invalid in ('', 'scan-limit-2048', 1024, False, [], ['scan-limit-1024'], {}):
            with self.subTest(reason=invalid), tempfile.TemporaryDirectory() as root:
                client = Client([m.ReuseScanLimitReached()])
                output = Path(root)
                with contextlib.redirect_stdout(io.StringIO()):
                    m.execute(client, self.frozen(), 'acctest', 'run-123', output)
                    path = output / (m.digest(PACKAGE) + '.json')
                    record = json.loads(path.read_text())
                    record['reuseSkipReason'] = invalid
                    path.write_text(json.dumps(record, indent=2))
                    original = path.read_bytes()
                    with self.assertRaisesRegex(ValueError, 'Invalid saved reuse skip reason'):
                        m.execute(client, self.frozen(), 'acctest', 'run-123', output)
                self.assertEqual(path.read_bytes(), original)
                self.assertEqual(len(client.submissions), 1)
                self.assertEqual(len(client.queries), 1)

    def test_resume_rejects_skip_reason_with_reused_receipts_without_submitting_replacements(self):
        client = Client([{'TestAccOne': 42}] * 2)
        with tempfile.TemporaryDirectory() as root, contextlib.redirect_stdout(io.StringIO()):
            output = Path(root)
            m.execute(client, self.frozen(), 'acctest', 'run-123', output)
            path = output / (m.digest(PACKAGE) + '.json')
            record = json.loads(path.read_text())
            record['reuseSkipReason'] = 'scan-limit-1024'
            path.write_text(json.dumps(record, indent=2))
            original = path.read_bytes()
            with self.assertRaisesRegex(ValueError, 'Invalid saved reuse skip reason'):
                m.execute(client, self.frozen(), 'acctest', 'run-123', output)
            self.assertEqual(path.read_bytes(), original)
        self.assertEqual(len(client.submissions), 1)
        self.assertEqual(len(client.queries), 2)

    def test_scan_limit_during_revalidation_preserves_original_references_without_new_submissions(self):
        client = Client([{'TestAccOne': 42}, m.ReuseScanLimitReached(), m.ReuseScanLimitReached()])
        with tempfile.TemporaryDirectory() as root, contextlib.redirect_stdout(io.StringIO()):
            output = Path(root)
            for _ in range(2):
                with self.assertRaisesRegex(ValueError, '1024 history candidates'):
                    m.execute(client, self.frozen(), 'acctest', 'run-123', output)
            record = json.loads((output / (m.digest(PACKAGE) + '.json')).read_text())
        self.assertEqual(len(client.submissions), 1)
        self.assertEqual(client.submissions[0]['testCases'], ['TestAccTwo'])
        self.assertEqual(record['reusedCases'], {'TestAccOne': '42'})
        self.assertEqual(record['receipt']['taskId'], 43)
        self.assertEqual(record['reuseValidation'], 'unconfirmed')

    def test_ci_summary_counts_cases_not_receipts_for_all_partial_and_no_hits(self):
        for hits, counts in [({'TestAccOne': 42, 'TestAccTwo': 42}, (2, 0)),
                             ({'TestAccOne': 42}, (1, 1)), ({}, (0, 2))]:
            with self.subTest(hits=hits), tempfile.TemporaryDirectory() as root:
                output, summary = Path(root) / 'output', Path(root) / 'summary.md'
                client = Client([hits] * 2)
                with patch.dict(os.environ, {'AONE_CI_SUMMARY_MD': str(summary)}), contextlib.redirect_stdout(io.StringIO()) as log:
                    m.execute(client, self.frozen(), 'acctest', 'run-123', output)
                report = json.loads((output / 'diagnostics/acc-summary.json').read_text())
                self.assertEqual((report['total'], report['reused'], report['toRun']), (2, *counts))
                self.assertEqual((report['executed'], report['passed'], report['failed'], report['unknown']),
                                 (counts[1], counts[1], 0, 0))
                self.assertEqual(report['packages'][0]['originalTaskIds'], ['42'] if hits else [])
                self.assertEqual(len(client.submissions), int(counts[1] > 0))
                text = '总数=2，已确认复用=' + str(counts[0]) + '，需执行（补跑）=' + str(counts[1])
                self.assertIn(text, log.getvalue())
                self.assertIn(text, summary.read_text())
                self.assertIn(PACKAGE, summary.read_text())
                self.assertIn('复用核验', summary.read_text())

    def test_budget_retains_verified_hits_and_only_submits_remainder(self):
        for reason in ('time-budget', 'scan-limit'):
            with self.subTest(reason=reason):
                lookups = [m.ReuseMatches({'TestAccOne': 42}, reason)]
                if reason == 'time-budget':
                    lookups.append(m.ReuseMatches({}, reason))
                client = Client(lookups + [{'TestAccOne': 42}])
                record, reports = self.run_plan(client)
                self.assertEqual(client.submissions[0]['testCases'], ['TestAccTwo'])
                self.assertEqual(record['reuseQueryStatus'], reason)
                self.assertEqual(record['reusedCases'], {'TestAccOne': '42'})
                self.assertEqual(record['reuseValidation'], 'passed')
                self.assertEqual(client.queries[-1]['testCases'], ['TestAccOne'])

    def test_time_budget_queries_smaller_scopes_at_admission_and_revalidation(self):
        cases = [f'TestAccCase{i:02d}' for i in range(64)]
        task_ids = {case: 41 + i for i, case in enumerate(cases)}
        frozen = self.frozen()
        frozen['packages'][PACKAGE] = cases

        class TimeLimitedClient(Client):
            def call(self, method, path, body=None, deadline=None):
                if path != '/acctest/reusable-cases':
                    return super().call(method, path, body)
                self.queries.append(copy.deepcopy(body))
                selected = body['testCases']
                hits = {name: task_ids[name] for name in selected[:19]}
                return m.ReuseMatches(hits, 'time-budget') if len(selected) > 19 else hits

        client = TimeLimitedClient([])
        # Exercise recursive lookup splitting independently of task sharding.
        with patch.object(m, 'MAX_CASES_PER_TASK', len(cases)):
            record, reports = self.run_plan(client, frozen)
        self.assertEqual(client.submissions, [])
        expected = {case: str(task) for case, task in task_ids.items()}
        self.assertEqual(record['reuseQueryStatus'], 'complete')
        self.assertEqual(record['reusedCases'], expected)
        self.assertEqual(reports[0]['currentReusedCases'], expected)
        scopes = [query['testCases'] for query in client.queries]
        self.assertEqual(scopes.count(cases), 2)
        self.assertTrue(all(set(scope).isdisjoint(cases[:19]) for scope in scopes if scope != cases))
        self.assertTrue(all({**query, 'testCases': cases} == record['candidateRequest'] for query in client.queries))

    def test_unavailable_query_reports_not_submitted_instead_of_unknown_execution(self):
        client = Client([ValueError('ACube HTTP 503')])
        with tempfile.TemporaryDirectory() as root, contextlib.redirect_stdout(io.StringIO()):
            summary = Path(root) / 'summary.md'
            with patch.dict(os.environ, {'AONE_CI_SUMMARY_MD': str(summary)}):
                with self.assertRaises(ValueError):
                    m.execute(client, self.frozen(), 'acctest', 'run-123', Path(root))
            report = json.loads((Path(root) / 'diagnostics/acc-summary.json').read_text())
            self.assertEqual(report['executed'], 0)
            self.assertEqual(report['unknown'], 2)
            self.assertIsNone(report['toRun'])
            self.assertIn('尚未提交补跑', summary.read_text())
            self.assertIn('503', summary.read_text())
        self.assertEqual(client.submissions, [])

    def test_poll_error_does_not_report_zero_failures(self):
        client = Client([{'TestAccOne': 42}] * 2)
        original = client.call
        def call(method, path, body=None, deadline=None):
            if path == '/43':
                raise ValueError('ACube HTTP 502')
            return original(method, path, body)
        client.call = call
        with tempfile.TemporaryDirectory() as root, contextlib.redirect_stdout(io.StringIO()) as log:
            with self.assertRaisesRegex(ValueError, '502'):
                m.execute(client, self.frozen(), 'acctest', 'run-123', Path(root))
            report = json.loads((Path(root) / 'diagnostics/acc-summary.json').read_text())
        self.assertEqual((report['total'], report['reused'], report['toRun'], report['unknown']), (2, 1, 1, 1))
        self.assertIsNone(report['failed'])
        self.assertIsNone(report['executed'])
        self.assertIn('失败=未确认', log.getvalue())

    def test_thirteen_cases_with_ten_reused_and_three_new_passes(self):
        frozen = self.frozen()
        cases = ['TestAccCase' + str(i) for i in range(13)]
        frozen['packages'][PACKAGE] = cases
        client = Client([dict.fromkeys(cases[:8], 42), dict.fromkeys(cases[8:10], 42)] * 2)
        with tempfile.TemporaryDirectory() as root, contextlib.redirect_stdout(io.StringIO()) as log:
            m.execute(client, frozen, 'acctest', 'run-123', Path(root))
            report = json.loads((Path(root) / 'diagnostics/acc-summary.json').read_text())
        self.assertEqual((report['total'], report['reused'], report['executed'], report['failed']), (13, 10, 3, 0))
        self.assertIn('总数=13，已确认复用=10，需执行（补跑）=3，本次执行=3，本次通过=3，失败=0', log.getvalue())

    def test_execution_counts_distinguish_failure_skip_missing_and_duplicates(self):
        cases = [{'name': name, 'result': result} for name, result in
                 [('a', 'PASS'), ('a', 'PASS'), ('b', 'FAIL'), ('c', 'SKIP'),
                  ('d', 'PASS'), ('d', 'FAIL'), ('unrequested', 'PASS')]]
        counts = m.acc_execution_counts({'result': {'tests': {'cases': cases}}}, list('abcde'))
        self.assertEqual(counts, dict(executed=3, passed=1, failed=1, skipped=1, unknown=2))

    def test_ci_summary_aggregates_packages_and_zero_scope_without_cloud_calls(self):
        frozen = self.frozen()
        frozen['packages']['alicloud/service/other'] = ['TestAccOne']
        with tempfile.TemporaryDirectory() as root, contextlib.redirect_stdout(io.StringIO()):
            output = Path(root)
            client = Client([{'TestAccOne': 42, 'TestAccTwo': 42}, {'TestAccOne': 42},
                             {'TestAccOne': 42, 'TestAccTwo': 42}, {'TestAccOne': 42}])
            m.execute(client, frozen, 'acctest', 'run-123', output)
            report = json.loads((output / 'diagnostics/acc-summary.json').read_text())
            self.assertEqual((report['total'], report['reused'], report['toRun']), (3, 3, 0))
            self.assertEqual(len(report['packages']), 2)
            empty = self.frozen(); empty['packages'] = {}
            client = Client([])
            m.execute(client, empty, 'acctest', 'run-456', output)
            report = json.loads((output / 'diagnostics/acc-summary.json').read_text())
            self.assertEqual((report['total'], report['reused'], report['toRun']), (0, 0, 0))
            self.assertEqual(client.calls, [])

    def test_ci_summary_marks_query_and_revalidation_failures_unconfirmed(self):
        for lookups, planned, submitted in [([ValueError('ACube HTTP 503')], None, 0),
                                             ([{'TestAccOne': 42}, {}], 1, 1)]:
            with self.subTest(lookups=lookups), tempfile.TemporaryDirectory() as root:
                output, summary = Path(root) / 'output', Path(root) / 'summary.md'
                client = Client(lookups)
                with patch.dict(os.environ, {'AONE_CI_SUMMARY_MD': str(summary)}), contextlib.redirect_stdout(io.StringIO()):
                    with self.assertRaises(ValueError):
                        m.execute(client, self.frozen(), 'acctest', 'run-123', output)
                report = json.loads((output / 'diagnostics/acc-summary.json').read_text())
                self.assertEqual(report['status'], 'blocked')
                self.assertIsNone(report['reused'])
                self.assertEqual(report['toRun'], planned)
                self.assertIn('已确认复用=未确认', summary.read_text())
                self.assertEqual(len(client.submissions), submitted)

    def test_empty_partial_query_reports_limited_search_but_runs_remaining_cases(self):
        for reason in ('time-budget', 'scan-limit'):
            with self.subTest(reason=reason), tempfile.TemporaryDirectory() as root:
                output, summary = Path(root) / 'output', Path(root) / 'summary.md'
                lookups = [m.ReuseMatches({}, reason)]
                if reason == 'time-budget':
                    lookups.extend([m.ReuseMatches({}, reason)] * 2)
                client = Client(lookups)
                with patch.dict(os.environ, {'AONE_CI_SUMMARY_MD': str(summary)}), contextlib.redirect_stdout(io.StringIO()):
                    m.execute(client, self.frozen(), 'acctest', 'run-123', output)
                report = json.loads((output / 'diagnostics/acc-summary.json').read_text())
                self.assertEqual((report['reused'], report['toRun'], report['passed']), (0, 2, 2))
                self.assertEqual(client.submissions[0]['testCases'], CASES)
                self.assertIn('查询提前结束，未确认命中', summary.read_text())
                self.assertNotIn('无需复用', summary.read_text())

    def test_partial_revalidation_is_incomplete_not_revoked(self):
        for reason in ('time-budget', 'scan-limit'):
            lookups = [dict.fromkeys(CASES, 41), m.ReuseMatches({}, reason)]
            if reason == 'time-budget':
                lookups.extend([m.ReuseMatches({}, reason)] * 2)
            client = Client(lookups)
            record, reports = self.run_plan(client, expected_error='revalidation incomplete')
            self.assertEqual(client.submissions, [])
            self.assertEqual(record['reusedCases'], dict.fromkeys(CASES, '41'))
            self.assertEqual(record['reuseValidation'], 'unconfirmed')
            self.assertEqual(record['reuseRevalidationStatus'], reason)
            self.assertIn(reason, reports[0]['error'])
            self.assertNotIn('revoked/invalidated', reports[0]['error'])

    def test_split_deadline_retains_verified_hits(self):
        client = Client([m.ReuseMatches({'TestAccOne': 42}, 'time-budget')])
        with patch.object(m, 'REUSE_SPLIT_WINDOW_SECONDS', 0):
            matches = m.reusable_cases(client, {'testCases': CASES})
        self.assertEqual(matches, {'TestAccOne': '42'})
        self.assertEqual(matches.reason, 'time-budget')

    def test_split_scan_limit_preserves_prior_hits(self):
        client = Client([m.ReuseMatches({'TestAccOne': 42}, 'time-budget'), m.ReuseScanLimitReached()])
        matches = m.reusable_cases(client, {'testCases': CASES})
        self.assertEqual(matches, {'TestAccOne': '42'})
        self.assertEqual(matches.reason, 'scan-limit')

    def test_query_blocked_notice_keeps_table_separate_and_error_on_one_line(self):
        for error, expected in [('first line\nsecond line', 'first line second line'), ('', '复用查询未完成')]:
            with self.subTest(error=error), tempfile.TemporaryDirectory() as root:
                output, summary = Path(root) / 'output', Path(root) / 'summary.md'
                with patch.dict(os.environ, {'AONE_CI_SUMMARY_MD': str(summary)}), contextlib.redirect_stdout(io.StringIO()):
                    with self.assertRaises(ValueError):
                        m.execute(Client([ValueError(error)]), self.frozen(), 'acctest', 'run-123', output)
                self.assertIn('- ' + PACKAGE + '：' + expected + '\n\n| 包 |', summary.read_text())

    def test_resume_summary_retains_original_split_without_counting_execution_twice(self):
        client = Client([{'TestAccOne': 42}, {'TestAccOne': 42}, {'TestAccOne': 42}])
        with tempfile.TemporaryDirectory() as root, contextlib.redirect_stdout(io.StringIO()):
            output = Path(root)
            for _ in range(2):
                m.execute(client, self.frozen(), 'acctest', 'run-123', output)
                report = json.loads((output / 'diagnostics/acc-summary.json').read_text())
                self.assertEqual((report['total'], report['reused'], report['toRun']), (2, 1, 1))
                self.assertEqual(report['packages'][0]['taskId'], '43')
            self.assertEqual(len(client.submissions), 1)

    def test_server_can_rebind_valid_evidence_without_rewriting_initial_receipt(self):
        client = Client([{'TestAccOne': 41, 'TestAccTwo': 42}, {'TestAccOne': 51, 'TestAccTwo': 52}])
        record, _ = self.run_plan(client)
        self.assertEqual(record['reusedCases'], {'TestAccOne': '41', 'TestAccTwo': '42'})
        self.assertEqual(record['currentReusedCases'], {'TestAccOne': '51', 'TestAccTwo': '52'})

    def test_revocation_blocks_without_automatic_rerun_and_keeps_original_evidence(self):
        client = Client([{'TestAccOne': 41, 'TestAccTwo': 42}, {'TestAccOne': 41}])
        record, reports = self.run_plan(client, expected_error='revoked/invalidated')
        self.assertEqual(client.submissions, [])
        self.assertEqual(record['reuseValidation'], 'invalid')
        self.assertEqual(record['reusedCases'], {'TestAccOne': '41', 'TestAccTwo': '42'})
        self.assertEqual(reports[0]['status'], 'blocked')

    def test_query_failure_or_malformed_receipt_never_falls_back_to_cloud_submission(self):
        for receipt in (ValueError('ACube HTTP 503'), [], {'TestAccOther': 42},
                        {'TestAccOne': True}, {'TestAccOne': 0}, {'TestAccOne': 'unknown'}):
            with self.subTest(receipt=receipt):
                client = Client([receipt])
                self.run_plan(client, expected_error='ACube')
                self.assertEqual(client.submissions, [])

    def test_lost_partial_submission_receipt_persists_unknown_intent_and_reused_cases(self):
        client = Client([{'TestAccOne': 42}]*2, submission_error=ValueError('Missing submission receipt'))
        record, _ = self.run_plan(client, expected_error='Missing submission receipt')
        self.assertEqual(len(client.submissions), 1)
        self.assertEqual(record['submission'], 'UNKNOWN')
        self.assertEqual(record['candidateRequest']['testCases'], CASES)
        self.assertEqual(record['request']['testCases'], ['TestAccTwo'])
        self.assertEqual(record['reusedCases'], {'TestAccOne': '42'})

    def test_document_contract_and_unrelated_metadata_do_not_change_acc_key(self):
        first = self.frozen()
        second = self.frozen()
        second.update(documents={'blocked': ['Different document rule'], 'proseReview': [DOC]},
                      examples=[{'name': 'new-document-scene'}], scope={'blocked': [], 'reasons': ['new evidence']})
        clients = [Client([{}]), Client([{}])]
        self.run_plan(clients[0], first)
        self.run_plan(clients[1], second)
        self.assertEqual(clients[0].submissions[0]['idempotencyKey'], clients[1].submissions[0]['idempotencyKey'])

    def test_same_run_replay_keeps_key_for_missing_case_submission(self):
        clients = [Client([{'TestAccOne': 42}]*2), Client([{'TestAccOne': 42}]*2)]
        for client in clients:
            self.run_plan(client)
        self.assertEqual(clients[0].submissions, clients[1].submissions)

    def test_same_output_resumes_original_partial_receipt_even_when_reuse_inventory_changes(self):
        client = Client([{'TestAccOne': 42}, {'TestAccOne': 42}, {}])
        with tempfile.TemporaryDirectory() as root, contextlib.redirect_stdout(io.StringIO()):
            output = Path(root)
            m.execute(client, self.frozen(), 'acctest', 'run-123', output)
            with self.assertRaisesRegex(ValueError, 'revoked/invalidated'):
                m.execute(client, self.frozen(), 'acctest', 'run-123', output)
            record = json.loads((output / (m.digest(PACKAGE) + '.json')).read_text())
        self.assertEqual(len(client.submissions), 1)
        self.assertEqual(client.submissions[0]['testCases'], ['TestAccTwo'])
        self.assertEqual(record['receipt']['taskId'], 43)
        self.assertEqual(record['reusedCases'], {'TestAccOne': '42'})
        self.assertEqual(record['reuseValidation'], 'invalid')

    def test_same_output_all_reused_evidence_revocation_never_creates_a_new_task(self):
        client = Client([{'TestAccOne': 41, 'TestAccTwo': 42}]*2 + [{}])
        with tempfile.TemporaryDirectory() as root, contextlib.redirect_stdout(io.StringIO()):
            m.execute(client, self.frozen(), 'acctest', 'run-123', Path(root))
            with self.assertRaisesRegex(ValueError, 'revoked/invalidated'):
                m.execute(client, self.frozen(), 'acctest', 'run-123', Path(root))
        self.assertEqual(client.submissions, [])

    def test_same_output_rejects_changed_candidate_without_overwriting_original_evidence(self):
        client = Client([{'TestAccOne': 41, 'TestAccTwo': 42}]*2)
        with tempfile.TemporaryDirectory() as root, contextlib.redirect_stdout(io.StringIO()):
            output = Path(root)
            m.execute(client, self.frozen(), 'acctest', 'run-123', output)
            record_file = output / (m.digest(PACKAGE) + '.json')
            original = record_file.read_bytes()
            changed = self.frozen()
            changed['head'] = 'e'*40
            with self.assertRaisesRegex(ValueError, 'Saved submission identity differs'):
                m.execute(client, changed, 'acctest', 'run-123', output)
            self.assertEqual(record_file.read_bytes(), original)
        self.assertEqual(client.submissions, [])


DOC = 'website/docs/r/demo.html.markdown'

if __name__ == '__main__':
    unittest.main()
