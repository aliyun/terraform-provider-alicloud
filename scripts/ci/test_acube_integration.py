import importlib.util
import contextlib
import http.client
import io
import json
import os
import subprocess
import tempfile
from pathlib import Path
import unittest
from unittest.mock import Mock, patch

import acube_diagnostics as diagnostics

spec = importlib.util.spec_from_file_location('integration', Path(__file__).with_name('acube-integration.py'))
m = importlib.util.module_from_spec(spec); spec.loader.exec_module(m)


class FakeClock:
    """Monotonic time that moves only while the client sleeps."""

    def __init__(self):
        self.now, self.sleeps = 0, []

    def monotonic(self):
        return self.now

    def sleep(self, seconds):
        self.sleeps.append(seconds)
        self.now += seconds


def unavailable(code):
    return m.urllib.error.HTTPError(m.BASE_URL, code, 'unavailable', {}, io.BytesIO())


class UnavailableTest(unittest.TestCase):
    def call(self, acube, method='GET', path='/42', body=None):
        """Call ACube through a fake transport on a fake clock; return the result or error, clock and attempts."""
        client, clock = m.Client('test-token-' + 'x' * 32), FakeClock()
        with patch.object(client.opener, 'open', side_effect=lambda *_args, **_kwargs: acube(clock)) as opened, \
                patch.object(m.time, 'monotonic', clock.monotonic), patch.object(m.time, 'sleep', clock.sleep), \
                contextlib.redirect_stdout(io.StringIO()):
            try:
                result = client.call(method, path, body)
            except ValueError as error:
                result = error
        return result, clock, opened.call_count

    def test_integration_receipt_posts_retry_identical_requests(self):
        for path, data in [('/integration-checks/reusable', {'reusable': False}),
                           ('/integration-checks/results', True)]:
            for failure in (429, 502, 503, 504, 'network'):
                with self.subTest(path=path, failure=failure):
                    calls = []
                    def transport(clock):
                        calls.append(clock.now)
                        if len(calls) == 1:
                            if failure == 'network': raise ConnectionResetError()
                            raise unavailable(failure)
                        response = io.BytesIO(json.dumps(dict(code='SUCCESS', data=data)).encode())
                        response.headers = {}
                        return response
                    result, clock, attempts = self.call(transport, 'POST', path, {'runId': '99'})
                    self.assertEqual(data, result)
                    self.assertEqual(2, attempts)
                    self.assertEqual([1], clock.sleeps)

    def test_only_receipt_endpoints_identify_conflicts_for_recovery(self):
        for path in ('/integration-checks/results', '/integration-checks/reusable', '/sources/import'):
            def conflict(clock):
                raise unavailable(409)
            error, clock, attempts = self.call(conflict, 'POST', path, {})
            self.assertEqual(path.startswith('/integration-checks/'),
                             isinstance(error, m.integration_receipts.ReceiptConflict))
            self.assertEqual(1, attempts)

    def test_safe_calls_wait_out_five_minutes_of_unavailability(self):
        def redeploy(clock):
            if clock.now == 0:
                raise http.client.BadStatusLine('invalid status line')
            if clock.now == 1:
                response = io.BytesIO()
                response.headers = {}
                response.read = Mock(side_effect=http.client.IncompleteRead(b'{', 10))
                return response
            # Down for four minutes, longer than the earlier three-minute window.
            if clock.now < 240:
                raise unavailable(502)
            response = io.BytesIO(b'{"code":"SUCCESS","data":{"status":"running"}}')
            response.headers = {}
            return response
        result, clock, _ = self.call(redeploy)
        self.assertEqual({'status': 'running'}, result)
        self.assertEqual(251, clock.now)
        self.assertEqual(20, max(clock.sleeps))

        def down(clock):
            raise unavailable(503)

        def unreachable(clock):
            raise ConnectionResetError()
        for acube, message in [(down, 'ACube HTTP 503'),
                               (unreachable, 'ACube unavailable; rerun the same CI run to recover the original receipt')]:
            with self.subTest(message):
                result, clock, attempts = self.call(acube)
                self.assertEqual(message, str(result))
                self.assertEqual(5 * 60, m.UNAVAILABLE_WINDOW_SECONDS)
                self.assertEqual(m.UNAVAILABLE_WINDOW_SECONDS, clock.now, 'gives up exactly when the window ends')
                self.assertGreater(attempts, 10)

    def test_client_errors_and_unfenced_submissions_fail_at_once(self):
        def not_found(clock):
            raise unavailable(404)

        def down(clock):
            raise unavailable(503)

        def unreachable(clock):
            raise ConnectionResetError()

        def truncated(clock):
            raise http.client.IncompleteRead(b'{', 10)

        for acube, method, path, body, message in [
                (not_found, 'GET', '/42', None, 'ACube HTTP 404'),
                (down, 'POST', '', {'mode': 'acctest'}, 'ACube HTTP 503'),
                (unreachable, 'POST', '', {'mode': 'acctest'},
                 'ACube unavailable; rerun the same CI run to recover the original receipt'),
                (truncated, 'POST', '', {'mode': 'acctest'},
                 'ACube unavailable; rerun the same CI run to recover the original receipt')]:
            with self.subTest(message, method=method):
                result, clock, attempts = self.call(acube, method, path, body)
                self.assertEqual(message, str(result))
                self.assertEqual((1, 0), (attempts, clock.now))

    def test_read_only_get_500_recovers_by_retrying_the_same_request(self):
        client, clock = m.Client('test-token-' + 'x' * 32), FakeClock()
        responses = [unavailable(500), io.BytesIO(b'{"code":"SUCCESS","data":{"status":"running"}}')]
        requests_seen = []
        output = io.StringIO()
        def open_(request, timeout=None):
            requests_seen.append(id(request))
            item = responses.pop(0)
            if isinstance(item, Exception):
                raise item
            item.headers = {}
            return item
        with patch.object(client.opener, 'open', side_effect=open_), \
                patch.object(m.time, 'monotonic', clock.monotonic), patch.object(m.time, 'sleep', clock.sleep), \
                contextlib.redirect_stdout(output):
            result = client.call('GET', '/42')
        self.assertEqual({'status': 'running'}, result)
        self.assertEqual(2, len(requests_seen))
        self.assertEqual(requests_seen[0], requests_seen[1], 'the bounded retry replays the identical request object')
        retries = [json.loads(line) for line in output.getvalue().splitlines()
                   if line.startswith('{"acubeRetry"')]
        self.assertEqual(1, len(retries))
        self.assertEqual('HTTP 500', retries[0]['reason'])
        self.assertEqual('GET', retries[0]['method'])
        self.assertEqual('/42', retries[0]['path'])

    def test_persistent_get_500_exhausts_the_bounded_window_and_fails(self):
        def down(clock):
            raise unavailable(500)
        result, clock, attempts = self.call(down, 'GET', '/42')
        self.assertEqual('ACube HTTP 500', str(result))
        self.assertEqual(m.UNAVAILABLE_WINDOW_SECONDS, clock.now, 'gives up exactly when the window ends')
        self.assertGreater(attempts, 10)

    def test_http_500_never_replays_submissions(self):
        def down(clock):
            raise unavailable(500)
        for label, body in [('unfenced submission', {'mode': 'acctest'}),
                            ('server-fenced submission', {'mode': 'acctest', 'idempotencyKey': 'run-1'})]:
            with self.subTest(label):
                result, clock, attempts = self.call(down, 'POST', '', body)
                self.assertEqual('ACube HTTP 500', str(result))
                self.assertEqual((1, 0), (attempts, clock.now), 'fails at once instead of replaying the POST')


class IntegrationTest(unittest.TestCase):
    def test_scope_errors_have_stable_self_service_guidance(self):
        for reason, code, repair in [
            ('No AccTest cases for affected resource: example.go', 'ACC001', 'companion'),
            ('cannot resolve test helper consumers for mock.go:RpcPostWithContext', 'ACC002', 'receiver'),
            ('manual ACC scope decision required for public code: register.go:ServicePackage', 'ACC003', 'Factory'),
            ('removed/renamed AccTest example.go:TestAccDemo', 'ACC004', 'replacement'),
            ('cannot resolve production helper consumers for helper.go:decode', 'ACC005', 'consumers'),
        ]:
            with self.subTest(code=code):
                result = m.planning_diagnostic(reason)
                self.assertEqual(result['code'], code)
                self.assertEqual(result['reason'], reason)
                self.assertIn(repair, result['fix'])
                self.assertEqual(result['guide'], 'scripts/ci/provider-layout.md')

    def test_planner_exposes_companion_repair_and_document_guide(self):
        reason = 'No AccTest cases for affected resource: data_source_demo.go (data.alicloud_demo).'
        fix = 'Create or update data_source_demo_test.go with a runnable TestAcc case.'
        result = m.planning_diagnostic(reason + ' Fix: ' + fix)
        self.assertEqual((result['code'], result['reason'], result['fix']), ('ACC001', reason, fix))
        result = m.planning_diagnostic('website/docs/d/demo.html.markdown:19: Reference is outside this HCL fence')
        self.assertEqual(result['code'], 'DOC001')
        self.assertIn('missing references', result['fix'])
        self.assertIn('README-scopes.md#documentation-scenes', result['guide'])

    def setUp(self):
        # Synthetic regression receipts must never appear in the real CI Summary.
        summary = patch.dict(os.environ, {'AONE_CI_SUMMARY_MD': ''})
        summary.start()
        self.addCleanup(summary.stop)

    def test_numeric_context_identity_is_exact_and_canonical(self):
        self.assertEqual(m.numeric_id('3.1030653e+07'),'31030653')
        self.assertEqual(m.numeric_id('87263872'),'87263872')
        for value in ['', 'null', '-1', '0', '31030653.5', '1e999999']:
            with self.subTest(value=value),self.assertRaises(ValueError):m.numeric_id(value)
    def request(self):
        return dict(mode='acctest',sourceId='a'*64,checkBaseSourceId='b'*64,commitSha='c'*40,
                    baseCommitSha='d'*40,variables={'TEST':'alicloud/service/rocketmq'},testCases=['TestAccOne','TestAccTwo'])

    def test_integration_receipt_scalar_response_contracts(self):
        for path, data, valid in [('/integration-checks/environment', 'a'*64, True),
                                  ('/integration-checks/environment', {}, False),
                                  ('/integration-checks/results', True, True),
                                  ('/integration-checks/results', False, False),
                                  ('/integration-checks/results', 1, False),
                                  ('/capabilities', True, False)]:
            with self.subTest(path=path, data=data):
                client = m.Client('test-token-' + 'x'*32)
                response = io.BytesIO(json.dumps(dict(code='SUCCESS', data=data)).encode())
                response.headers = {}
                with patch.object(client.opener, 'open', return_value=response):
                    if valid:
                        self.assertEqual(client.call('GET', path), data)
                    else:
                        with self.assertRaisesRegex(ValueError, 'Invalid ACube response'):
                            client.call('GET', path)

    def test_reuse_transport_requires_completion_proof_even_for_empty_results(self):
        for proof in (None, 'complete-v1'):
            client = m.Client('test-token-' + 'x' * 32)
            response = io.BytesIO(b'{"code":"SUCCESS","data":{}}')
            response.headers = {} if proof is None else {'X-AccTest-Reuse-Query': proof}
            with patch.object(client.opener, 'open', return_value=response) as opened:
                if proof:
                    self.assertEqual(m.reusable_cases(client, self.request()), {})
                else:
                    with self.assertRaisesRegex(ValueError, 'unrecognized completion status'):
                        m.reusable_cases(client, self.request())
                self.assertEqual(opened.call_count, 1)

    def test_partial_query_transport_keeps_verified_cases_and_reason(self):
        for proof, reason in [('partial-time-budget-v1', 'time-budget'),
                              ('partial-scan-limit-v1', 'scan-limit')]:
            client = m.Client('test-token-' + 'x' * 32)
            response = io.BytesIO(b'{"code":"SUCCESS","data":{"TestAccOne":42}}')
            response.headers = {'X-AccTest-Reuse-Query': proof, 'X-AccTest-Reuse-Scan-Limit': '1024'}
            with patch.object(client.opener, 'open', return_value=response):
                result = m.reusable_cases(client, {**self.request(), 'testCases': ['TestAccOne']})
            self.assertEqual(result, {'TestAccOne': '42'})
            self.assertEqual(result.reason, reason)

    def test_partial_query_rejects_unknown_cases_and_invalid_receipts(self):
        for data in [{'TestAccOther': 42}, {'TestAccOne': 0}, {'TestAccOne': True}]:
            client = m.Client('test-token-' + 'x' * 32)
            response = io.BytesIO(json.dumps({'code': 'SUCCESS', 'data': data}).encode())
            response.headers = {'X-AccTest-Reuse-Query': 'partial-time-budget-v1'}
            with patch.object(client.opener, 'open', return_value=response):
                with self.assertRaisesRegex(ValueError, 'Invalid ACube case reuse receipt'):
                    m.reusable_cases(client, self.request())

    def test_reuse_query_recovers_beyond_old_retry_window_and_never_posts_a_task(self):
        client = m.Client('test-token-' + 'x' * 32)
        response = io.BytesIO(b'{"code":"SUCCESS","data":{"TestAccOne":28427}}')
        response.headers = {'X-AccTest-Reuse-Query': 'complete-v1'}
        failures = [m.urllib.error.HTTPError(m.BASE_URL, 502, 'gateway', {}, io.BytesIO()) for _ in range(5)]
        failures.append(m.socket.timeout('read operation timed out'))
        with patch.object(client.opener, 'open', side_effect=failures + [response]) as opened, patch.object(m.time, 'sleep') as sleep:
            self.assertEqual(m.reusable_cases(client, self.request()), {'TestAccOne': '28427'})
            self.assertEqual(sleep.call_count, 6)
            self.assertTrue(all(c.args[0].full_url.endswith('/acctest/reusable-cases') for c in opened.call_args_list))

    def test_explicit_scan_limit_is_not_retried_or_returned_as_a_completed_miss(self):
        client = m.Client('test-token-' + 'x' * 32)
        response = io.BytesIO(b'{"code":"SUCCESS","data":{}}')
        response.headers = {'X-AccTest-Reuse-Query': 'skipped-scan-limit-v1',
                            'X-AccTest-Reuse-Scan-Limit': '1024'}
        with patch.object(client.opener, 'open', return_value=response) as opened, patch.object(m.time, 'sleep') as sleep:
            with self.assertRaises(m.ReuseScanLimitReached):
                m.reusable_cases(client, self.request())
            self.assertEqual(opened.call_count, 1)
            sleep.assert_not_called()

    def test_scan_limit_proof_rejects_partial_hits_unknown_limits_and_malformed_responses(self):
        for limit, data, expected in [(None, {}, 'Invalid ACube reuse scan-limit response'),
                                      ('2048', {}, 'Invalid ACube reuse scan-limit response'),
                                      ('1024', {'TestAccOne': 42}, 'Invalid ACube reuse scan-limit response'),
                                      ('1024', [], 'Invalid ACube response')]:
            with self.subTest(limit=limit, data=data):
                client = m.Client('test-token-' + 'x' * 32)
                response = io.BytesIO(json.dumps({'code': 'SUCCESS', 'data': data}).encode())
                response.headers = {'X-AccTest-Reuse-Query': 'skipped-scan-limit-v1'}
                if limit is not None:
                    response.headers['X-AccTest-Reuse-Scan-Limit'] = limit
                with patch.object(client.opener, 'open', return_value=response):
                    with self.assertRaisesRegex(ValueError, '^' + expected + '$') as error:
                        m.reusable_cases(client, self.request())
                    self.assertNotIsInstance(error.exception, m.ReuseScanLimitReached)

    def test_reuse_http_failure_cannot_become_a_miss_or_submit_acc(self):
        real = m.Client('test-token-' + 'x' * 32)
        calls = []
        class Client:
            def call(_, method, path, body=None, deadline=None):
                calls.append((method, path))
                if path == '/capabilities':
                    return {'submissionIdempotency': 'oss-admission-v1', 'accTestReuseQuery': 'complete-v1',
                            'accTestContentReuse': 'whole-source-and-comments-v1'}
                if path == '/sources/import': return {'sourceId': ('a' if body['commitSha'][0] == 'a' else 'b') * 64}
                if path == '/acctest/reusable-cases': return real.call(method, path, body)
                raise AssertionError('No task submission is authorized')
        error = m.urllib.error.HTTPError(m.BASE_URL, 503, 'unavailable', {}, io.BytesIO())
        clock = FakeClock()
        with tempfile.TemporaryDirectory() as root, patch.object(real.opener, 'open', side_effect=error), \
                patch.object(m.time, 'monotonic', clock.monotonic), patch.object(m.time, 'sleep', clock.sleep), \
                contextlib.redirect_stdout(io.StringIO()):
            with self.assertRaises(ValueError):
                m.execute(Client(), {'head': 'a' * 40, 'base': 'b' * 40, 'packages': {'alicloud': ['TestAccOne']}},
                          'acctest', 'run-123', Path(root))
        self.assertNotIn(('POST', ''), calls)
    def result(self):
        r=self.request()
        return dict(status='success', result=dict(r,exitCode=0,testDirectory=r['variables']['TEST'],tests={
            'cases':[{'name':n,'result':'PASS'} for n in r['testCases']]}))
    def test_missing_failed_duplicate_and_foreign_results_fail(self):
        m.validate_result(self.result(), self.request())
        for defect in ['failure','missing','duplicate','source','directory','malformed']:
            r=self.result()
            if defect=='failure': r['result']['tests']['cases'][0]['result']='FAIL'
            if defect=='missing': r['result']['tests']['cases'].pop()
            if defect=='duplicate': r['result']['tests']['cases'][1]=r['result']['tests']['cases'][0]
            if defect=='source': r['result']['sourceId']='wrong'
            if defect=='directory': r['result']['testDirectory']='alicloud'
            if defect=='malformed': r['result']['tests']['cases']=[None]
            with self.subTest(defect=defect),self.assertRaises(ValueError): m.validate_result(r,self.request())
    def test_plan_deduplicates_complete_package_cases_and_preserves_example(self):
        scope = dict(packages={'alicloud':['TestAccOne','TestAccTwo']},
                     resourceFiles=['alicloud/resource_alicloud_demo.go'], blocked=[])
        documents = {'examples': [{'name': 'demo', 'mainTf': 'frozen scene'}], 'blocked': []}
        with patch.object(m, 'acceptance_scope', return_value=scope), patch.object(m.doc_examples, 'plan', return_value=documents) as planner:
            p=m.plan('a'*40,'b'*40)
        self.assertEqual(p['packages'],{'alicloud':['TestAccOne','TestAccTwo']})
        self.assertEqual(p['examples'], documents['examples'])
        self.assertEqual(planner.call_args.args[2], {'website/docs/r/demo.html.markdown'})
    def test_plan_excludes_unit_tests_and_keeps_resource_coverage(self):
        resource = 'alicloud/service/rds/resource_alicloud_db_instance'
        doc = 'website/docs/r/db_instance.html.markdown'

        resolved = 'db_instance.go\talicloud_db_instance\tresource\n'
        scope = dict(packages={'alicloud/service/rds':['TestAccDBInstance']}, resourceFiles=[resource+'.go'], blocked=[])
        with patch.object(m, 'acceptance_scope', return_value=scope), patch.object(m.doc_examples, 'plan', return_value={'examples': []}) as planner, patch.object(m.subprocess, 'check_output', return_value=resolved) as run:
            result = m.plan('base', 'head')
        self.assertEqual(result['packages'], {'alicloud/service/rds': ['TestAccDBInstance']})
        self.assertEqual(planner.call_args.args[2], {doc})
        run.assert_called_once_with(['go', 'run', 'scripts/title/title_check.go', '-resolve', resource + '.go'], text=True)

    def test_plan_has_no_integration_scope_for_unit_test_only_change(self):
        scope = dict(packages={}, resourceFiles=[], blocked=[])
        with patch.object(m, 'acceptance_scope', return_value=scope), patch.object(m, 'git', return_value='alicloud/resource_alicloud_demo_unit_test.go') as git:
            result = m.plan('base', 'head')
        self.assertEqual(result['packages'], {})
        self.assertEqual(result['examples'], [])
        git.assert_called_once_with('diff', '--no-renames', '--name-only', 'base', 'head')

    def test_unresolved_scope_is_saved_and_never_submits_cloud_tasks(self):
        scope = dict(packages={}, resourceFiles=[], blocked=['manual ACC scope decision required for public code'])
        with patch.object(m, 'acceptance_scope', return_value=scope), patch.object(m, 'git', return_value=''):
            frozen = m.plan('base', 'head')
        with tempfile.TemporaryDirectory() as root, patch.object(m.Client, 'call') as call, contextlib.redirect_stderr(io.StringIO()) as stderr:
            for kind in ['acctest', 'examples']:
                with self.assertRaisesRegex(ValueError, 'no cloud tasks submitted'):
                    m.execute(None, frozen, kind, 'run-123', Path(root))
            call.assert_not_called()
            self.assertIn('CI planning blocker: ' + scope['blocked'][0], stderr.getvalue())
            report = json.loads((Path(root)/'diagnostics/scope.json').read_text())
            self.assertEqual(report['status'], 'blocked')
            self.assertEqual(report['blockers'], scope['blocked'])

    def test_summary_contains_only_blockers_for_the_requested_job(self):
        acc = 'No AccTest cases for affected resource: data_source_demo.go. Fix: Move TestAccDemo into data_source_demo_test.go.'
        doc = 'website/docs/d/demo.html.markdown:19: Reference is outside this HCL fence: alicloud_demo.default'
        frozen = dict(base='1'*40, head='2'*40, packages={}, examples=[],
                      scope=dict(blocked=[acc], coverageBlockers=[acc]), documents=dict(blocked=[doc]))
        for kind, code, other, action in [('acctest', 'ACC001', 'DOC001', 'Move TestAccDemo'),
                                          ('examples', 'DOC001', 'ACC001', 'declare each listed dependency')]:
            with self.subTest(kind=kind), tempfile.TemporaryDirectory() as directory:
                root = Path(directory)
                summary = root/'summary.md'
                with patch.dict(os.environ, {'AONE_CI_SUMMARY_MD': str(summary)}), self.assertRaises(ValueError):
                    m.execute(None, frozen, kind, 'run', root)
                body = summary.read_text()
                for expected in (frozen['head'], frozen['base'], code, action, '已提交云端任务：0'):
                    self.assertIn(expected, body)
                self.assertNotIn(other, body)
                self.assertNotIn('ACube task', body)

    def test_acc_only_plan_does_not_load_docs_or_invoke_title_resolver(self):
        scope = dict(packages={'alicloud/service/vpc':['TestAccVpc']},
                     resourceFiles=['alicloud/service/vpc/resource_vpc.go'], blocked=[])
        with patch.object(m, 'acceptance_scope', return_value=scope), patch.object(m, 'git') as git, patch.object(m.subprocess, 'check_output') as run:
            result = m.plan('base', 'head', include_examples=False)
        self.assertEqual(result['packages'], {'alicloud/service/vpc': ['TestAccVpc']})
        self.assertEqual(result['examples'], [])
        run.assert_not_called()
        git.assert_not_called()

    def test_test_only_change_does_not_select_document_examples(self):
        scope = dict(packages={'alicloud':['TestAccDemo_changed']}, resourceFiles=[], blocked=[])
        with patch.object(m, 'acceptance_scope', return_value=scope), patch.object(m, 'git', return_value='alicloud/resource_alicloud_demo_test.go'):
            result = m.plan('base', 'head')
        self.assertEqual(result['packages'], {'alicloud':['TestAccDemo_changed']})
        self.assertEqual(result['examples'], [])

    def test_acc_scope_source_only_regressions(self):
        root = Path(__file__).resolve().parent/'accscope'
        subprocess.run(['go', 'test', '-v', *map(str, sorted(root.glob('*.go')))],
                       check=True, env={**os.environ, 'GO111MODULE':'off', 'GOWORK':'off'})

    def test_same_output_recovers_receipt_without_resubmission(self):
        request=self.request()
        frozen={'head':request['commitSha'],'base':request['baseCommitSha'],'packages':{'alicloud/service/rocketmq':['TestAccOne','TestAccTwo']},'examples':[]}
        keys=[]
        observed=[]
        class Client:
            def call(_,method,path,body=None,deadline=None):
                if path=='/capabilities': return {'submissionIdempotency':'oss-admission-v1','accTestReuseQuery':'complete-v1','hclActions':['example']}
                if path=='/sources/import': return {'sourceId':request['sourceId'] if body['commitSha']==request['commitSha'] else request['checkBaseSourceId']}
                if path=='': keys.append(body['idempotencyKey']); return {'taskId':123,'reused':len(keys)>1}
                if path=='/123/logs': return {}
                if path=='/123': observed.append(path); return self.result()
                raise AssertionError(path)
        with tempfile.TemporaryDirectory() as root:
            for _ in range(2): m.execute(Client(),frozen,'acctest','ci-123',Path(root))
        self.assertEqual(len(keys), 1)
        self.assertEqual(len(observed), 2)
        with tempfile.TemporaryDirectory() as root:
            for environment in ('b'*64, 'a'*64, 'a'*64):
                m.execute(Client(), frozen, 'acctest', 'ci-123', Path(root),
                          environment=environment, recovery=environment == 'a'*64)
        self.assertEqual(3, len(keys))
        self.assertNotEqual(keys[-2], keys[-1])
    def test_packages_are_submitted_before_polling(self):
        submitted=[]
        class Client:
            def call(_,method,path,body=None,deadline=None):
                if path=='/capabilities':return {'submissionIdempotency':'oss-admission-v1','accTestReuseQuery':'complete-v1','hclActions':['example']}
                if path=='/sources/import':return {'sourceId':'a'*64}
                if path=='':submitted.append(body);return {'taskId':len(submitted)}
                if path.endswith('/logs'):return {}
                if method=='GET':
                    self.assertEqual(len(submitted), 2)
                    return {'status':'failed'}
                raise AssertionError(path)
        cases=['TestAccOne', 'TestAccTwo']
        with tempfile.TemporaryDirectory() as root,self.assertRaises(ValueError):
            m.execute(Client(),{'head':'a'*40,'base':'b'*40,'packages':{'alicloud/service/rocketmq':cases[:1],'alicloud/service/ecs':cases[1:]},'examples':[]},'acctest','run-123',Path(root))
        self.assertEqual([x['testConcurrency'] for x in submitted],[2,2])
        self.assertCountEqual([n for x in submitted for n in x['testCases']],cases)
        self.assertEqual([x['variables']['TEST'] for x in submitted], ['alicloud/service/rocketmq', 'alicloud/service/ecs'])

    def test_reuses_only_proven_cases_and_submits_the_rest(self):
        request = self.request()
        request['testCases'] = ['TestAccTwo']
        final = self.result()
        final['result']['tests']['cases'] = [{'name': 'TestAccTwo', 'result': 'PASS'}]
        submitted = []
        class Client:
            def call(_, method, path, body=None, deadline=None):
                if path == '/capabilities':
                    return {'submissionIdempotency': 'oss-admission-v1', 'accTestReuseQuery':'complete-v1', 'hclActions': ['example'],
                            'accTestCaseReuse': 'exact-source-v1'}
                if path == '/sources/import':
                    return {'sourceId': request['sourceId'] if body['commitSha'] == request['commitSha']
                            else request['checkBaseSourceId']}
                if path == '/acctest/reusable-cases':
                    self.assertEqual(body['testCases'], ['TestAccOne'] if submitted else ['TestAccOne', 'TestAccTwo'])
                    return {'TestAccOne': 42}
                if path == '':
                    submitted.extend(body['testCases'])
                    return {'taskId': 43}
                if path == '/43/logs':
                    return {}
                if path == '/43':
                    return final
                raise AssertionError(path)
        plan = {'head': request['commitSha'], 'base': request['baseCommitSha'],
                'packages': {'alicloud/service/rocketmq': ['TestAccOne', 'TestAccTwo']}, 'examples': []}
        with tempfile.TemporaryDirectory() as root:
            m.execute(Client(), plan, 'acctest', 'run-123', Path(root))
        self.assertEqual(submitted, ['TestAccTwo'])

    def test_failed_task_does_not_resubmit(self):
        calls=[]
        class Client:
            def call(_,method,path,body=None,deadline=None):
                calls.append((method,path))
                if path=='/capabilities': return {'submissionIdempotency':'oss-admission-v1','accTestReuseQuery':'complete-v1','hclActions':['example']}
                if path=='/sources/import': return {'sourceId':'a'*64}
                if path=='': return {'taskId':123}
                if path=='/123': return {'status':'failed'}
                if path=='/123/logs': return {}
        with tempfile.TemporaryDirectory() as root,self.assertRaises(ValueError):
            m.execute(Client(),{'head':'a'*40,'base':'b'*40,'packages':{'alicloud':['TestAccOne']},'examples':[]},'acctest','run-123',Path(root))
        self.assertEqual(calls.count(('POST','')),1)

    def test_remote_failure_is_visible_in_console_summary_and_only_public_artifacts(self):
        token = 'private-ci-token-' + 'x' * 32
        url = ('https://test-bucket.oss-cn-beijing.aliyuncs.com/provider-runs/v2/123/stdout.log'
               '?OSSAccessKeyId=private-id&Signature=private-signature')
        status = {'status': 'failed', 'result': {
            'exitCode': 1, 'error': 'HCL destroy failed (exit 1); inspect stdout.log',
            'hcl': {'phases': [{'name': 'apply', 'status': 'passed', 'exitCode': 0},
                               {'name': 'destroy', 'status': 'failed', 'exitCode': 1}],
                    'cleanup': {'status': 'failed', 'stateEmpty': None}},
            'privatePayload': token}}
        class Client:
            def call(_, method, path, body=None, deadline=None):
                if path == '/capabilities': return {'submissionIdempotency': 'oss-admission-v1', 'accTestReuseQuery':'complete-v1', 'hclActions': ['example']}
                if path == '/sources/import': return {'sourceId': 'a' * 64}
                if path == '': return {'taskId': 123}
                if path == '/123': return status
                if path == '/123/logs': return {'stdout.log': url}
                raise AssertionError(path)
        stdout = ('=== destroy (exit 1) ===\nError: QueryAvailableInstances failed\n'
                  'Code: InternalError\nMessage: account not exists.pk:1234567890123456\n'
                  'Authorization: Bearer ' + token + '\n'
                  'Data: {"RequestId":"01A1BE4B-B86C-33C7-B545-56DAD40E98C6","password":"private-password"}\n')
        with tempfile.TemporaryDirectory() as root, contextlib.redirect_stdout(io.StringIO()) as console:
            summary = Path(root) / 'summary.md'
            with patch.dict(os.environ, {'ACUBE_PROVIDER_RUN_TOKEN': token, 'AONE_CI_SUMMARY_MD': str(summary)}), \
                    patch.object(diagnostics, 'read_stdout', return_value=stdout), self.assertRaisesRegex(ValueError, 'HCL destroy failed'):
                m.execute(Client(), {'head': 'a' * 40, 'base': 'b' * 40, 'packages': {},
                                     'examples': [{'name': 'website/docs/r/demo.html.markdown#0',
                                                   'document': 'website/docs/r/demo.html.markdown',
                                                   'mainTf': 'private HCL'}]},
                          'examples', 'run-123', Path(root))
            reports = [p for p in (Path(root) / 'diagnostics').glob('*.json')
                       if p.name not in ('document-review.json', 'failure-index.json')]
            self.assertEqual(len(reports), 1)
            report = json.loads(reports[0].read_text())
            self.assertEqual(report['phases'][-1]['name'], 'destroy')
            self.assertEqual(report['cleanup']['status'], 'failed')
            public = console.getvalue() + summary.read_text() + reports[0].read_text()
            for expected in ['InternalError', 'QueryAvailableInstances', '01A1BE4B-B86C-33C7-B545-56DAD40E98C6',
                             'DocsExampleTest failed at destroy', 'Check the cleanup log']:
                self.assertIn(expected, public)
            for secret in [token, url, 'private-signature', 'private-password', 'private HCL', '1234567890123456']:
                self.assertNotIn(secret, public)

    def test_datasource_import_failure_points_to_ci_update(self):
        result = {'status': 'failed', 'result': {
            'error': 'Missing import plan evidence',
            'hcl': {'phases': [{'name': 'import-verify', 'status': 'failed', 'exitCode': 0}],
                    'cleanup': {'status': 'success', 'stateEmpty': True}}}}
        report = diagnostics.terminal_report('website/docs/d/reserved_instances.html.markdown#example-1',
                                             33948, result, {'mode': 'hcl'}, 'ACube task did not succeed')
        self.assertEqual(report['failedPhase'], 'import-verify')
        self.assertIn('Missing import plan evidence', report['failureSummary'])
        self.assertIn('33948', report['failureSummary'])
        self.assertIn('lifecycle mode without import', report['nextStep'])

    def test_log_index_failure_does_not_replace_remote_failure(self):
        class Client:
            def call(_, method, path, body=None, deadline=None):
                if path == '/capabilities': return {'submissionIdempotency': 'oss-admission-v1', 'accTestReuseQuery':'complete-v1', 'hclActions': ['example']}
                if path == '/sources/import': return {'sourceId': 'a' * 64}
                if path == '': return {'taskId': 123}
                if path == '/123': return {'status': 'failed', 'result': {'error': 'Original remote failure', 'exitCode': 1}}
                if path == '/123/logs': raise ValueError('ACube HTTP 503')
                raise AssertionError(path)
        with tempfile.TemporaryDirectory() as root, contextlib.redirect_stdout(io.StringIO()) as console:
            with self.assertRaisesRegex(ValueError, 'Original remote failure'):
                m.execute(Client(), {'head': 'a' * 40, 'base': 'b' * 40,
                                     'packages': {'alicloud': ['TestAccOne']}, 'examples': []},
                          'acctest', 'run-123', Path(root))
            self.assertIn('Remote log index unavailable', console.getvalue())

    def test_success_has_case_counts_and_does_not_download_logs(self):
        result = self.result()
        result['result']['tests'].update(passed=2, failed=0, skipped=0, missing=0)
        with patch.object(diagnostics, 'read_stdout') as download:
            report = diagnostics.terminal_report('alicloud/service/rocketmq', '123', result, self.request(),
                                                 logs={'stdout.log': 'must-not-be-downloaded'})
        self.assertEqual(report['tests'], {'passed': 2, 'failed': 0, 'skipped': 0, 'missing': 0})
        self.assertEqual(report['unsuccessfulCases'], [])
        download.assert_not_called()

    def test_failed_cases_and_log_download_failures_remain_visible(self):
        status = {'status': 'failed', 'result': {'error': 'Acceptance checks failed', 'exitCode': 1,
                  'tests': {'passed': 0, 'failed': 1, 'skipped': 1,
                            'cases': [{'name': 'TestAccOne', 'result': 'FAIL'},
                                      {'name': 'TestAccTwo', 'result': 'SKIP'}]}}}
        with patch.object(diagnostics, 'read_stdout', side_effect=OSError('private URL must not be printed')):
            report = diagnostics.terminal_report('alicloud', '123', status, self.request(),
                                                 'ACube task did not succeed', {'stdout.log': 'private URL'})
        self.assertEqual([c['result'] for c in report['unsuccessfulCases']], ['FAIL', 'SKIP'])
        self.assertEqual(report['error'], 'Acceptance checks failed')
        self.assertIn('unavailable', report['diagnosticWarning'])
        self.assertNotIn('private URL', json.dumps(report))

    def test_remote_success_with_skipped_case_preserves_skip(self):
        status = self.result()
        status['result']['tests']['cases'][0]['result'] = 'SKIP'
        m.validate_result(status, self.request())
        report = diagnostics.terminal_report('alicloud', '123', status, self.request())
        self.assertEqual(report['status'], 'success')
        self.assertEqual(report['taskStatus'], 'success')
        self.assertEqual(report['unsuccessfulCases'], [{'name': 'TestAccOne', 'result': 'SKIP'}])

    def test_full_package_requires_pass_for_every_case_without_reusable_evidence(self):
        request = self.request()
        directory = request['variables']['TEST']
        frozen = {'head': request['commitSha'], 'base': request['baseCommitSha'],
                  'packages': {directory: request['testCases']},
                  'scope': {'fullPackages': {directory: ['unresolved receiver']}}}
        for outcome in ('PASS', 'SKIP', 'FAIL', 'missing'):
            with self.subTest(outcome=outcome), tempfile.TemporaryDirectory() as root:
                status = self.result()
                cases = status['result']['tests']['cases']
                if outcome == 'missing':
                    cases.pop()
                else:
                    cases[0]['result'] = outcome
                submitted = []

                def call(method, path, body=None, deadline=None):
                    if path == '/capabilities':
                        return {'submissionIdempotency': 'oss-admission-v1', 'accTestReuseQuery': 'complete-v1',
                                'accTestCaseReuse': 'exact-source-v1'}
                    if path == '/sources/import':
                        return {'sourceId': request['sourceId'] if body['commitSha'] == request['commitSha']
                                else request['checkBaseSourceId']}
                    if path == '/acctest/reusable-cases':
                        return {}
                    if (method, path) == ('POST', ''):
                        submitted.append(body['testCases'])
                        return {'taskId': 123}
                    return {'/123': status, '/123/logs': {}}[path]

                with patch.object(m.Client, 'call', side_effect=call):
                    client = m.Client('test-token-' + 'x' * 32)
                    if outcome == 'PASS':
                        m.execute(client, frozen, 'acctest', 'run-full', Path(root))
                    else:
                        with self.assertRaises(ValueError):
                            m.execute(client, frozen, 'acctest', 'run-full', Path(root))
                self.assertEqual(submitted, [request['testCases']])
                summary = json.loads((Path(root) / 'diagnostics/acc-summary.json').read_text())
                self.assertEqual(summary['status'], 'success' if outcome == 'PASS' else 'blocked')

    def test_account_failure_category_requires_failure_evidence(self):
        for text in ('QuotaExceeded', 'Quota.Exhausted', 'InvalidAccountStatus', 'ServiceNotActivated',
                     'ProductNotPurchased', 'AccountArrears', 'OperationDenied.NoStock', 'Forbidden.SubUser',
                     'NoPermission', 'CreateKey: insufficient quota', 'VPC.Quota', 'OSS Bucket Quota exhausted'):
            status = {'status': 'failed', 'result': {'outputTail': text}}
            report = diagnostics.terminal_report('demo', '1', status, self.request(), 'failed')
            self.assertEqual(report['failureCategory'], 'ACCOUNT_QUOTA_OR_ENTITLEMENT')
        for text in ('plan still contains a diff', 'build failed: undefined: x', 'InvalidParameter',
                     'InvalidParameter: VPC quota must be positive', ''):
            self.assertIsNone(diagnostics.classify_failure_category(text))
        self.assertNotIn('failureCategory', diagnostics.terminal_report('demo', '1', status, self.request()))

    def test_large_suites_use_stable_receipts_and_the_original_test_directory(self):
        request = self.request()
        package = request['variables']['TEST']
        cases = [f'TestAccDemo{i:04}' for i in range(15)]
        self.assertEqual(list(m.acc_batches({package: cases[:8]}, {})), [(package, package, cases[:8], 'domestic')])
        frozen = {'head': request['commitSha'], 'base': request['baseCommitSha'], 'packages': {package: cases},
                  'scope': {'fullPackages': {package: ['uncertain receiver']}}}
        for skipped in (None, cases[0], cases[-1]):
            with self.subTest(skipped=skipped), tempfile.TemporaryDirectory() as root:
                submitted = {}

                def call(method, path, body=None, deadline=None):
                    if path == '/capabilities':
                        return {'submissionIdempotency': 'oss-admission-v1', 'accTestReuseQuery': 'complete-v1'}
                    if path == '/sources/import':
                        return {'sourceId': request['sourceId'] if body['commitSha'] == frozen['head']
                                else request['checkBaseSourceId']}
                    if (method, path) == ('POST', ''):
                        task = str(len(submitted) + 1)
                        submitted[task] = body
                        return {'taskId': task}
                    if path.endswith('/logs'):
                        return {}
                    batch = submitted[path.removeprefix('/')]
                    results = [{'name': n, 'result': 'SKIP' if n == skipped else 'PASS'} for n in batch['testCases']]
                    return {'status': 'success', 'result': {**batch, 'exitCode': 0, 'testDirectory': package,
                                                            'tests': {'cases': results}}}

                client = Mock()
                client.call.side_effect = call
                output = Path(root)
                for _ in range(2):
                    if skipped is None:
                        m.execute(client, frozen, 'acctest', 'batch-check', output)
                    else:
                        with self.assertRaisesRegex(ValueError, skipped):
                            m.execute(client, frozen, 'acctest', 'batch-check', output)
                self.assertEqual([b['testCases'] for b in submitted.values()], [cases[:8], cases[8:]])
                self.assertEqual({b['variables']['TEST'] for b in submitted.values()}, {package})
                self.assertEqual(len({b['idempotencyKey'] for b in submitted.values()}), 2)
                for i in (1, 2):
                    record = json.loads((output / (m.digest(f'{package}#{i}') + '.json')).read_text())
                    self.assertEqual(record['receipt']['taskId'], str(i))
                    self.assertEqual(record['request'], submitted[str(i)])

    def test_expanded_scope_preserves_failure_diagnosis(self):
        for outcome, expected in (('FAIL', 'failed or invalid'), (None, 'failed or invalid'),
                                  ('SKIP', 'TestAccOne')):
            status = self.result()
            status['result']['tests']['cases'][0]['result'] = outcome
            with self.subTest(outcome=outcome), self.assertRaisesRegex(ValueError, expected):
                m.validate_result(status, self.request(), require_pass=True)
        for problem in ({'signal': 'SIGTERM'}, {'workspaceCleanup': {'status': 'failed'}}):
            status = self.result()
            status['result']['tests']['cases'][0]['result'] = 'SKIP'
            status['status'] = 'failed'
            result = {**status['result'], 'error': 'Command or acceptance checks failed', **problem}
            with self.subTest(problem=problem), self.assertRaisesRegex(ValueError, 'ACube task did not succeed'):
                m.validate_result({**status, 'result': result}, self.request(), require_pass=True)

    def test_legacy_runner_failure_for_skip_does_not_mask_other_failures(self):
        status = self.result()
        status['status'] = 'failed'
        result = status['result']
        result['error'] = 'Command or acceptance checks failed'
        result['tests']['cases'][0]['result'] = 'SKIP'
        m.validate_result(status, self.request())
        for defect in (
            {'exitCode': 1}, {'timedOut': True}, {'signal': 'SIGTERM'},
            {'error': 'Provider result publication failed'},
            {'infrastructureFailure': {'code': 'WORKSPACE_CLEANUP'}},
            {'finalizationErrors': [{'stage': 'output-write'}]},
            {'workspaceCleanup': {'status': 'unverified'}},
        ):
            with self.subTest(defect=defect), self.assertRaises(ValueError):
                m.validate_result(dict(status, result=dict(result, **defect)), self.request())
        result['tests']['cases'][1]['result'] = 'FAIL'
        with self.assertRaises(ValueError):
            m.validate_result(status, self.request())

    def test_parallel_case_errors_are_not_attributed_to_a_neighbour(self):
        stdout = ('=== RUN   TestAccFirst\n=== PAUSE TestAccFirst\n=== RUN   TestAccSecond\n'
                  'Error: second failed\n--- FAIL: TestAccSecond\n=== CONT  TestAccFirst\n'
                  'Error: first failed\n--- FAIL: TestAccFirst')
        errors = diagnostics.case_errors(stdout, ['TestAccFirst', 'TestAccSecond'])
        self.assertIn('first failed', errors['TestAccFirst'])
        self.assertNotIn('second failed', errors['TestAccFirst'])
        self.assertIn('second failed', errors['TestAccSecond'])
        self.assertNotIn('first failed', errors['TestAccSecond'])

    def test_multiprocess_case_errors_retain_remaining_active_worker_and_anchor_by_line(self):
        stdout = '\n'.join([
            '=== RUN   TestAccAlpha',
            '=== RUN   TestAccBeta',
            '    resource_demo_test.go:120: Step 1/2 error: Error: beta failed',
            '    resource_demo_test.go:40: Step 2/2 error: Error: alpha failed',
            '--- FAIL: TestAccAlpha (10.00s)',
            '--- FAIL: TestAccBeta (11.00s)',
            '=== RUN   TestAccNeighborPass',
            '=== RUN   TestAccStillRunning',
            '--- PASS: TestAccNeighborPass (2.00s)',
            '    resource_demo_test.go:220: Step 1/3 error: Error: still running failed',
            '--- FAIL: TestAccStillRunning (8.00s)',
        ])
        source_index = {
            'resource_demo_test.go': [
                (10, 'TestAccAlpha'),
                (100, 'TestAccBeta'),
                (200, 'TestAccStillRunning'),
            ]
        }
        errors = diagnostics.case_errors(
            stdout,
            ['TestAccAlpha', 'TestAccBeta', 'TestAccStillRunning'],
            source_index=source_index,
        )
        self.assertIn('alpha failed', errors['TestAccAlpha'])
        self.assertNotIn('beta failed', errors['TestAccAlpha'])
        self.assertIn('beta failed', errors['TestAccBeta'])
        self.assertNotIn('alpha failed', errors['TestAccBeta'])
        self.assertIn('still running failed', errors['TestAccStillRunning'])

    def test_redact_preserves_testacc_names_with_sensitive_words_but_redacts_secrets(self):
        name = 'TestAccAliCloudInstanceImageOptionsAndKmsPassword'
        self.assertEqual(diagnostics.redact(name), name)
        self.assertEqual(
            diagnostics.redact('--- FAIL: ' + name + ' (42.00s)'),
            '--- FAIL: ' + name + ' (42.00s)',
        )
        self.assertEqual(
            diagnostics.redact('AccTest returned a failed case result: ' + name),
            'AccTest returned a failed case result: ' + name,
        )
        self.assertEqual(
            diagnostics.redact(name + ': password="super-secret"'),
            '[credential-bearing line omitted]',
        )
        self.assertEqual(
            diagnostics.redact('ALICLOUD_ACCESS_KEY=LTAI12345678901234'),
            '[credential-bearing line omitted]',
        )

    def test_partial_case_failure_review_is_bound_to_complete_batch_and_verdict(self):
        request = self.request()
        request['testCases'].append('TestAccThree')
        package = request['variables']['TEST']
        status = self.result()
        status['status'] = 'failed'
        result = status['result']
        result.update(exitCode=1, timedOut=False, error='Command or acceptance checks failed',
                      stage='complete', endedAt='2026-11-24T10:00:00Z', status='failed', executionStatus='failed',
                      workspaceCleanup={'status': 'removed', 'rootAbsent': True})
        result['tests']['cases'][0]['result'] = 'FAIL'
        result['tests']['cases'].append(dict(name='TestAccThree', result='FAIL'))
        result['tests'].update(failed=2, passed=1, skipped=0, missing=0)
        for malformed in (True, 42, 'invalid', ['invalid'], False, []):
            with self.subTest(cleanup=malformed):
                result['cleanup'] = malformed
                with self.assertRaisesRegex(ValueError, 'invalid cleanup metadata'):
                    m.validate_result(status, request)
        result.pop('cleanup')
        frozen = dict(head=request['commitSha'], base=request['baseCommitSha'], mergeRequestId='31362117',
                      packages={package: request['testCases']})
        for decision in ('ACCEPT', 'BLOCK', 'STALE', 'MISSING', 'RELATED', 'EMPTY', 'NULL_EXECUTION'):
            identity = []
            def call(method, path, body=None, deadline=None):
                if path == '/capabilities':
                    return dict(submissionIdempotency='oss-admission-v1', accTestReuseQuery='complete-v1')
                if path == '/sources/import':
                    return {'sourceId': request['sourceId'] if body['commitSha'] == frozen['head'] else request['checkBaseSourceId']}
                if path == '':
                    return {'taskId': '123'}
                if path == '/123':
                    return status
                if path == '/123/logs':
                    return {'stdout.log': 'fixture'}
                if path == '/acctest/verdicts':
                    identity.append(body['idempotencyKey'])
                    return {'executionId': None if decision == 'NULL_EXECUTION' else '00000000-0000-0000-0000-000000000000'}
                self.assertTrue(path.endswith('/' + identity[0]))
                finding = dict(taskId='123', case='TestAccOne', attribution='UNRELATED',
                               failureStep='Create instance.', directCause='API rejected the request.',
                               mrChange='Table attributes.', relationshipCheck='The changed path is unused.',
                               cleanupCheck='Unchanged.', limitations='Quota usage unknown.',
                               failureEvidence='失败步骤：Create instance.\n直接原因：API rejected the request.\n--- FAIL: TestAccOne',
                               changeAnalysis='MR 改动：Table attributes.\n关联核查：The changed path is unused.\n清理逻辑：Unchanged.\n证据限制：Quota usage unknown.\n详细证据：' + 'a' * 1100 + ' unchanged fixture setup')
                findings = [finding, dict(finding, case='TestAccThree',
                                         failureEvidence='直接原因：Project quota exhausted.', directCause='Project quota exhausted.')]
                if decision == 'RELATED':
                    finding['attribution'] = 'RELATED'
                if decision == 'EMPTY':
                    finding['changeAnalysis'] = ' '
                return dict(status='SUCCEEDED', verdict=dict(decision='BLOCK' if decision == 'BLOCK' else 'ACCEPT',
                    evidenceId='other' if decision == 'STALE' else identity[0], reviewedFiles=['test.go'],
                    findings=[] if decision == 'MISSING' else findings))
            with self.subTest(decision=decision), tempfile.TemporaryDirectory() as root, \
                    patch.object(diagnostics, 'read_stdout', return_value='=== RUN TestAccOne\nError: original incident\n--- FAIL: TestAccOne'), \
                    patch.object(m.acctest_verdict, 'test_locations', return_value={'TestAccOne': 'test.go'}), \
                    patch.object(m.acctest_verdict, 'change_manifest', return_value=['test.go']):
                client = Mock()
                client.call.side_effect = call
                if decision == 'ACCEPT':
                    summary_md = Path(root) / 'summary.md'
                    with patch.dict(os.environ, {'AONE_CI_SUMMARY_MD': str(summary_md)}):
                        m.execute(client, frozen, 'acctest', 'run-1', Path(root))
                    report = summary_md.read_text()
                    self.assertTrue(report.lstrip().startswith('### ACC 用例统计 · ⚠️ 2 条用例执行失败'))
                    start = report.index('#### ⚠️ 1. TestAccOne')
                    self.assertLess(report.index('Error: original incident', start), report.index('**为什么失败**', start))
                    self.assertIn('- **直接原因**　API rejected the request.', report)
                    self.assertIn('- **关联核查**　The changed path is unused.', report)
                    second = report[report.index('#### ⚠️ 2. TestAccThree'):]
                    self.assertIn('- **直接原因**　Project quota exhausted.', second)
                    self.assertIn('**复核结论**　与本次改动无关，可放行。', second)
                    self.assertNotIn('a' * 1100, report)
                    self.assertIn('a' * 1100, (Path(root) / 'diagnostics/acc-verdict.json').read_text())
                else:
                    with self.assertRaises(ValueError):
                        m.execute(client, frozen, 'acctest', 'run-1', Path(root))
                summary = json.loads((Path(root) / 'diagnostics/acc-summary.json').read_text())
                self.assertEqual(('success' if decision == 'ACCEPT' else 'blocked', 1, 2),
                                 (summary['status'], summary['passed'], summary['failed']))
                self.assertEqual(len(identity), 1)
                if decision == 'NULL_EXECUTION':
                    receipt = json.loads((Path(root) / 'diagnostics/acc-verdict.json').read_text())
                    self.assertEqual(receipt['status'], 'blocked')
                    self.assertEqual(receipt['error'], 'Invalid reviewer execution receipt')

    def test_execute_passes_when_legacy_runner_only_rejected_a_skip(self):
        request = self.request()
        directory = request['variables']['TEST']
        status = self.result()
        status['status'] = 'failed'
        status['result']['error'] = 'Command or acceptance checks failed'
        status['result']['tests']['cases'][0]['result'] = 'SKIP'
        status['result']['tests'].update(passed=1, failed=0, skipped=1, missing=0)
        responses = {
            ('GET', '/capabilities'): {
                'submissionIdempotency': 'oss-admission-v1', 'accTestReuseQuery': 'complete-v1',
            },
            ('POST', ''): {'taskId': 31800},
            ('GET', '/31800'): status,
            ('GET', '/31800/logs'): {},
        }

        class Client:
            def call(self, method, path, body=None, deadline=None):
                if path == '/sources/import':
                    return {'sourceId': request['sourceId'] if body['commitSha'] == request['commitSha']
                            else request['checkBaseSourceId']}
                return responses[method, path]

        frozen = {'head': request['commitSha'], 'base': request['baseCommitSha'],
                  'packages': {directory: request['testCases']}}
        with tempfile.TemporaryDirectory() as root, patch.object(m, 'publish_report') as publish:
            m.execute(Client(), frozen, 'acctest', 'run-123', Path(root))
            report = publish.call_args.args[1]
            self.assertEqual(report['status'], 'success')
            self.assertEqual(report['taskStatus'], 'failed')
            self.assertEqual(report['tests']['skipped'], 1)
            summary = Path(root) / 'diagnostics' / 'acc-summary.json'
            self.assertEqual(json.loads(summary.read_text())['status'], 'success')

    def test_integration_summary_includes_each_failed_case_and_concrete_api_error(self):
        cases = [{'name': 'TestAccRocketmq' + str(i), 'result': 'FAIL'} for i in range(5)]
        status = {'status': 'failed', 'result': {'error': 'Command or acceptance checks failed', 'exitCode': 1,
                  'tests': {'passed': 6, 'failed': 5, 'skipped': 0, 'missing': 0, 'cases': cases}}}
        stdout = '\n'.join('''=== RUN   {name}
resource_instance_test.go:2231: Step 2/2 error running import: exit status 1
Error: QueryAvailableInstances Failed
Code: InternalError
Message: account not exists
RequestId: 01A1BE4B-B86C-33C7-B545-56DAD40E98C6
--- FAIL: {name} (1.00s)
'''.format(**case) for case in cases)
        with tempfile.TemporaryDirectory() as root, contextlib.redirect_stdout(io.StringIO()) as console:
            summary = Path(root) / 'summary.md'
            with patch.dict(os.environ, {'AONE_CI_SUMMARY_MD': str(summary)}), \
                    patch.object(diagnostics, 'read_stdout', return_value=stdout):
                report = diagnostics.terminal_report('alicloud/service/rocketmq', '123', status, self.request(),
                                                     'ACube task did not succeed', {'stdout.log': 'private URL'})
                diagnostics.publish_report(Path(root), report)
            for output in [console.getvalue(), summary.read_text(), next((Path(root) / 'diagnostics').glob('*.json')).read_text()]:
                for case in cases:
                    self.assertIn(case['name'], output)
                for detail in ['Step 2/2 error running import', 'QueryAvailableInstances', 'InternalError',
                               'account not exists', '01A1BE4B-B86C-33C7-B545-56DAD40E98C6']:
                    self.assertIn(detail, output)

    def test_presigned_log_reader_is_bounded_and_never_sends_acube_credentials(self):
        from unittest.mock import MagicMock
        opener = MagicMock()
        response = opener.open.return_value.__enter__.return_value
        response.read.return_value = b'Error: fixture failure'
        url = 'https://test-bucket.oss-cn-beijing.aliyuncs.com/provider-runs/v2/123/stdout.log?Signature=private'
        with patch.object(diagnostics.urllib.request, 'build_opener', return_value=opener):
            self.assertEqual(diagnostics.read_stdout(url, '123'), 'Error: fixture failure')
        request = opener.open.call_args.args[0]
        self.assertEqual(request.header_items(), [('Range', 'bytes=-' + str(diagnostics.MAX_LOG_BYTES))])
        response.read.assert_called_once_with(diagnostics.MAX_LOG_BYTES + 1)
        for invalid in ['http://test-bucket.oss-cn-beijing.aliyuncs.com/provider-runs/v2/123/stdout.log',
                        'https://attacker.example/provider-runs/v2/123/stdout.log',
                        url.replace('/123/', '/456/'), url.replace('stdout.log', 'run.log')]:
            with self.subTest(url=invalid), self.assertRaises(ValueError):
                diagnostics.read_stdout(invalid, '123')
        response.read.return_value = b'x' * (diagnostics.MAX_LOG_BYTES + 1)
        with patch.object(diagnostics.urllib.request, 'build_opener', return_value=opener), self.assertRaises(ValueError):
            diagnostics.read_stdout(url, '123')

    def test_client_deadline_limits_retry_window_and_explains_retries(self):
        client, clock = m.Client('test-token-' + 'x' * 32), FakeClock()
        output = io.StringIO()
        with patch.object(client.opener, 'open', side_effect=unavailable(503)), \
                patch.object(m.time, 'monotonic', clock.monotonic), \
                patch.object(m.time, 'sleep', clock.sleep), contextlib.redirect_stdout(output):
            with self.assertRaisesRegex(ValueError, 'ACube HTTP 503'):
                client.call('GET', '/42', deadline=30)
        self.assertEqual(30, clock.now)
        retries = [json.loads(line) for line in output.getvalue().splitlines()
                   if line.startswith('{"acubeRetry"')]
        self.assertTrue(retries)
        self.assertEqual(retries[0]['reason'], 'HTTP 503')
        self.assertEqual(retries[0]['attempt'], 1)
        self.assertEqual(retries[0]['delay'], 1)
        self.assertLessEqual(retries[0]['remaining'], 30)

    def test_empty_error_match_falls_back_to_failed_phase_and_output_tail(self):
        status = {'status': 'failed', 'result': {
            'exitCode': 1, 'error': 'HCL import verification failed',
            'hcl': {'phases': [{'name': 'apply', 'status': 'passed', 'exitCode': 0},
                               {'name': 'import-verify', 'status': 'failed', 'exitCode': 1}],
                    'cleanup': {'status': 'success', 'stateEmpty': True}},
            'outputTail': 'runner outputTail: import produced a mutation'}}
        stdout = ('=== apply ===\napply complete\n=== import-verify ===\n'
                  'Import plan would create, update or destroy resources\n=== destroy ===\ncleanup complete\n')
        with patch.object(diagnostics, 'read_stdout', return_value=stdout):
            report = diagnostics.terminal_report(
                'website/docs/r/demo.html.markdown#0', '123', status, {'mode': 'hcl'},
                'ACube task did not succeed', {'stdout.log': 'private URL'})
        self.assertEqual(report['logExcerptSource'], 'failed-phase')
        self.assertIn('Import plan would create', report['logExcerpt'])
        self.assertNotIn('cleanup complete', report['logExcerpt'])

        with patch.object(diagnostics, 'read_stdout', return_value=''):
            report = diagnostics.terminal_report(
                'website/docs/r/demo.html.markdown#0', '123', status, {'mode': 'hcl'},
                'ACube task did not succeed', {'stdout.log': 'private URL'})
        self.assertEqual(report['logExcerptSource'], 'status-outputTail')
        self.assertIn('import produced a mutation', report['logExcerpt'])

        status['result'].pop('outputTail')
        with patch.object(diagnostics, 'read_stdout', return_value=''):
            report = diagnostics.terminal_report(
                'website/docs/r/demo.html.markdown#0', '123', status, {'mode': 'hcl'},
                'ACube task did not succeed', {'stdout.log': 'private URL'})
        self.assertEqual(report['logExcerpt'], '')
        self.assertEqual(report['logExcerptSource'], 'empty')

    def test_examples_share_round_deadline_and_publish_failures_without_cancelling_siblings(self):
        clock = FakeClock()
        calls, submitted = [], []
        rounds = {1: 0, 2: 0}

        class Client:
            def call(_, method, path, body=None, deadline=None):
                calls.append({'method': method, 'path': path, 'deadline': deadline, 'now': clock.now})
                if path == '/capabilities':
                    return {'submissionIdempotency': 'oss-admission-v1', 'hclActions': ['example']}
                if path == '/sources/import':
                    return {'sourceId': 'a' * 64}
                if path == '':
                    submitted.append(body)
                    return {'taskId': len(submitted)}
                if path.endswith('/logs'):
                    return {}
                task = int(path.removeprefix('/'))
                rounds[task] += 1
                if rounds[task] == 1:
                    return {'status': 'running', 'result': {}}
                if task == 2:
                    print('CLIENT second-round /2', flush=True)
                return {'status': 'failed', 'result': {
                    'exitCode': 1, 'error': 'HCL apply failed',
                    'outputTail': 'ServiceNotActivated' if task == 1 else 'InvalidParameter',
                    'hcl': {'phases': [{'name': 'apply', 'status': 'failed', 'exitCode': 1}],
                            'cleanup': {'status': 'success', 'stateEmpty': True, 'attempted': True}}}}

        examples = [{'name': f'website/docs/r/demo.html.markdown#{index}',
                     'document': 'website/docs/r/demo.html.markdown', 'mainTf': 'fixture'}
                    for index in range(2)]
        frozen = {'head': 'a' * 40, 'base': 'b' * 40, 'packages': {}, 'examples': examples}
        output = io.StringIO()
        with tempfile.TemporaryDirectory() as root:
            with contextlib.redirect_stdout(output), patch.object(m.time, 'monotonic', clock.monotonic), \
                    self.assertRaises(ValueError):
                m.execute(Client(), frozen, 'examples', 'run-123', Path(root), poll=clock.sleep)
            index = json.loads((Path(root) / 'diagnostics/failure-index.json').read_text())

        self.assertEqual([body['timeoutSeconds'] for body in submitted], [3600, 3600])
        first_round = [call for call in calls if call['path'] in ('/1', '/2') and call['now'] == 0]
        self.assertEqual(len(first_round), 2)
        self.assertEqual({call['deadline'] for call in first_round}, {300})
        log_calls = [call for call in calls if call['path'].endswith('/logs')]
        self.assertTrue(all(call['deadline'] - call['now'] <= 60 for call in log_calls))
        heartbeats = [json.loads(line) for line in output.getvalue().splitlines()
                      if line.startswith('{"acubeHeartbeat"')]
        self.assertEqual(len(heartbeats), 2)
        self.assertTrue(all(row['pending'] == 2 and row['status'] == 'running' for row in heartbeats))
        self.assertTrue(all({'taskId', 'elapsed', 'remaining'} <= set(row) for row in heartbeats))
        self.assertEqual(output.getvalue().count('HIGHLIGHT__[ERROR]'), 2)
        self.assertLess(output.getvalue().index('HIGHLIGHT__[ERROR]'),
                        output.getvalue().index('CLIENT second-round /2'))
        self.assertEqual(index['runId'], 'run-123')
        self.assertEqual(index['job'], 'DocsExampleTest')
        self.assertEqual({entry['taskId'] for entry in index['failures']}, {'1', '2'})
        self.assertEqual([entry.get('failureCategory') for entry in index['failures']],
                         ['ACCOUNT_QUOTA_OR_ENTITLEMENT', None])
        self.assertTrue(all(entry['reportFile'].endswith('.json') for entry in index['failures']))

    def test_examples_wait_deadline_is_65_minutes_without_heartbeat(self):
        clock = FakeClock()

        class Client:
            def call(_, method, path, body=None, deadline=None):
                if path == '/capabilities':
                    return {'submissionIdempotency': 'oss-admission-v1', 'hclActions': ['example']}
                if path == '/sources/import':
                    return {'sourceId': 'a' * 64}
                if path == '':
                    return {'taskId': 1}
                if path == '/1':
                    return {'status': 'running', 'result': {'stage': 'apply'}}
                raise AssertionError(path)

        frozen = {'head': 'a' * 40, 'base': 'b' * 40, 'packages': {},
                  'examples': [{'name': 'website/docs/r/demo.html.markdown#0',
                                'document': 'website/docs/r/demo.html.markdown', 'mainTf': 'fixture'}]}
        with tempfile.TemporaryDirectory() as root, contextlib.redirect_stdout(io.StringIO()), \
                patch.object(m.time, 'monotonic', clock.monotonic), \
                self.assertRaisesRegex(ValueError, 'CI wait expired'):
            m.execute(Client(), frozen, 'examples', 'run-123', Path(root), poll=clock.sleep)
        self.assertEqual(clock.now, 3900)

    def test_stalled_heartbeat_fails_without_claiming_remote_cancellation(self):
        clock = FakeClock()

        class Client:
            def call(_, method, path, body=None, deadline=None):
                if path == '/capabilities':
                    return {'submissionIdempotency': 'oss-admission-v1', 'hclActions': ['example']}
                if path == '/sources/import':
                    return {'sourceId': 'a' * 64}
                if path == '':
                    return {'taskId': 1}
                if path == '/1':
                    return {'status': 'running', 'result': {'heartbeatAt': '2026-12-01T00:00:00Z'}}
                raise AssertionError(path)

        frozen = {'head': 'a' * 40, 'base': 'b' * 40, 'packages': {},
                  'examples': [{'name': 'website/docs/r/demo.html.markdown#0',
                                'document': 'website/docs/r/demo.html.markdown', 'mainTf': 'fixture'}]}
        with tempfile.TemporaryDirectory() as root:
            with contextlib.redirect_stdout(io.StringIO()), patch.object(m.time, 'monotonic', clock.monotonic), \
                    self.assertRaisesRegex(ValueError, 'NO_PROGRESS') as raised:
                m.execute(Client(), frozen, 'examples', 'run-123', Path(root), poll=clock.sleep)
            reports = [path for path in (Path(root) / 'diagnostics').glob('*.json')
                       if path.name not in ('document-review.json', 'failure-index.json')]
            report = json.loads(reports[0].read_text())

        self.assertEqual(clock.now, 900)
        self.assertNotIn('cancel', str(raised.exception).lower())
        self.assertEqual(report['status'], 'failed')
        self.assertEqual(report['taskStatus'], 'running')
        self.assertEqual(report['lastHeartbeatAt'], '2026-12-01T00:00:00Z')
        self.assertIn('NO_PROGRESS', report['validationError'])
        self.assertIn('remote task', report['nextStep'])

    def test_docs_example_job_has_two_hour_backstop(self):
        config = Path(__file__).parents[2] / 'ci/templates/provider-integration.yaml'
        text = config.read_text()
        integration = text.split('  IntegrationTest:', 1)[1].split('  DocsExampleTest:', 1)[0]
        examples = text.split('  DocsExampleTest:', 1)[1]
        self.assertIn('timeout: 9h', integration)
        self.assertIn('timeout: 2h', examples)


if __name__=='__main__': unittest.main()
