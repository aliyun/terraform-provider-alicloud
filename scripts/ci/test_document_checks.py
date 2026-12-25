"""Regression tests for failure propagation and complete check reporting."""
import contextlib
import importlib.util
import io
import json
import os
from pathlib import Path
import re
import shlex
import shutil
import subprocess
import sys
import tempfile
import unittest
from unittest import mock

spec = importlib.util.spec_from_file_location(
    'document_checks', Path(__file__).with_name('run-document-checks.py')
)
checks = importlib.util.module_from_spec(spec)
spec.loader.exec_module(checks)


class DocumentChecksTest(unittest.TestCase):
    def run_link_failure(self, directory, message, recover=False, name='markdown-link'):
        attempts = Path(directory) / 'attempts'
        command = ('echo attempt >> ' + shlex.quote(str(attempts)) + '\n' +
                   ('if [[ $(wc -l < ' + shlex.quote(str(attempts)) + ') -ge 3 ]]; then echo recovered; exit 0; fi\n'
                    if recover else '') +
                   'echo ' + shlex.quote(message) + '; exit 1')
        output = io.StringIO()
        with contextlib.redirect_stdout(output), mock.patch.object(checks.time, 'sleep') as sleep:
            status = checks.run_checks({name: command})
        return status, len(attempts.read_text().splitlines()), output.getvalue(), sleep.call_args_list

    def test_transient_link_failure_recovers_and_keeps_failed_attempt_logs(self):
        with tempfile.TemporaryDirectory() as directory:
            status, attempts, output, delays = self.run_link_failure(
                directory, '[✖] https://example.invalid/ -> Status: 0 ETIMEDOUT', recover=True)
        self.assertEqual((status, attempts), (0, 3))
        self.assertEqual(output.count('Status: 0 ETIMEDOUT'), 2)
        self.assertIn('recovered', output)
        self.assertEqual(delays, [mock.call(2), mock.call(5)])

    def test_npm_download_network_failure_recovers_and_keeps_failed_attempt_logs(self):
        with tempfile.TemporaryDirectory() as directory:
            status, attempts, output, delays = self.run_link_failure(
                directory, 'npm error code ETIMEDOUT', recover=True)
            self.assertEqual((status, attempts), (0, 3))
            self.assertEqual(output.count('npm error code ETIMEDOUT'), 2)
            self.assertIn('recovered', output)
            self.assertEqual(delays, [mock.call(2), mock.call(5)])

    def test_persistent_network_failure_still_fails_after_three_attempts(self):
        with tempfile.TemporaryDirectory() as directory:
            status, attempts, _, _ = self.run_link_failure(
                directory, '[✖] https://example.invalid/ -> Status: 0 ECONNRESET')
        self.assertEqual((status, attempts), (1, 3))

    def test_whole_run_retry_uses_the_same_transport_vocabulary(self):
        # The outer retry classifies the global sweep; it has to share the
        # per-page vocabulary, or a word added there is silently ignored here.
        with tempfile.TemporaryDirectory() as directory:
            status, attempts, _, _ = self.run_link_failure(
                directory, '[✖] https://example.invalid/ -> Status: 0 Error: socket hang up',
                recover=True)
        self.assertEqual((status, attempts), (0, 3))

    def test_http_failure_is_not_retried_even_with_a_second_network_failure(self):
        with tempfile.TemporaryDirectory() as directory:
            status, attempts, _, delays = self.run_link_failure(
                directory, '[✖] https://example.invalid/missing -> Status: 404\n'
                           '[✖] https://example.invalid/slow -> Status: 0 ETIMEDOUT')
        self.assertEqual((status, attempts), (1, 1))
        self.assertEqual(delays, [])

    def test_tool_failure_and_other_checks_are_not_retried(self):
        for name, message in [('markdown-link', 'npm error code EACCES'),
                              ('markdown-lint', '[✖] https://example.invalid/ -> Status: 0 ETIMEDOUT')]:
            with self.subTest(name=name, message=message), tempfile.TemporaryDirectory() as directory:
                status, attempts, _, delays = self.run_link_failure(directory, message, name=name)
            self.assertEqual((status, attempts), (1, 1))
            self.assertEqual(delays, [])

    def test_failure_does_not_skip_sibling_and_is_reported(self):
        with tempfile.TemporaryDirectory() as directory:
            sibling = Path(directory) / 'sibling-finished'
            summary = Path(directory) / 'summary.md'
            output = io.StringIO()
            with contextlib.redirect_stdout(output):
                status = checks.run_checks({
                    'fails': 'echo failed-check; exit 7',
                    'sibling': 'sleep 0.1; echo finished > ' + shlex.quote(str(sibling)),
                }, summary)
            self.assertEqual(status, 1)
            self.assertEqual(sibling.read_text().strip(), 'finished')
            self.assertIn('failed-check', output.getvalue())
            self.assertIn('| fails | 7 |', summary.read_text())
            self.assertIn('| sibling | 0 |', summary.read_text())

    def test_success_preserves_each_check_log(self):
        output = io.StringIO()
        with contextlib.redirect_stdout(output):
            status = checks.run_checks({'first': 'echo first-result', 'second': 'echo second-result'})
        self.assertEqual(status, 0)
        self.assertIn('first-result', output.getvalue())
        self.assertIn('second-result', output.getvalue())


class ContentScopeTest(unittest.TestCase):
    INDEX = 'website/docs/index.html.markdown'

    def setUp(self):
        self.directory = tempfile.TemporaryDirectory()
        self.addCleanup(self.directory.cleanup)
        self.original = Path.cwd()
        os.chdir(self.directory.name)
        self.addCleanup(os.chdir, self.original)

    def create(self, *paths):
        for path in paths:
            target = Path(self.directory.name) / path
            target.parent.mkdir(parents=True, exist_ok=True)
            target.write_text('# Example\n')
        return list(paths)

    def test_provider_index_skips_the_resource_page_template(self):
        [index] = self.create(self.INDEX)
        content = checks.scoped_commands([index])['Content']
        self.assertNotIn('document_check.go', content)
        self.assertNotIn(index, content)
        self.assertIn('No resource or data source documentation files changed.', content)

    def test_provider_index_keeps_its_remaining_documentation_checks(self):
        [index] = self.create(self.INDEX)
        commands = checks.scoped_commands([index])
        self.assertNotIn('npx', commands['markdown-link'])
        for name in ('markdown-lint', 'misspell', 'terrafmt'):
            self.assertIn('./' + index, commands[name])

    def test_resource_documentation_still_uses_the_page_template(self):
        [resource] = self.create('website/docs/r/demo.html.markdown')
        content = checks.scoped_commands([resource])['Content']
        self.assertIn('scripts/document/document_check.go', content)
        self.assertIn('./' + resource, content)

    def test_mixed_changes_only_template_check_resource_pages(self):
        resource, index = self.create('website/docs/r/demo.html.markdown', self.INDEX)
        content = checks.scoped_commands([index, resource])['Content']
        self.assertIn('./' + resource, content)
        self.assertNotIn('./' + index, content)

    def test_all_resource_pages_run_in_one_checker_process(self):
        # The checker builds one registration index for alicloud/service, so
        # every changed page must reach the single "$checker" invocation; a
        # per-document loop would also stop at the first failing page under
        # bash -e and leave the pages behind it unchecked.
        first, second = self.create('website/docs/r/first.html.markdown',
                                    'website/docs/r/second.html.markdown')
        content = checks.scoped_commands([first, second])['Content']
        self.assertEqual(content.count('document_check.go'), 1)
        self.assertIn('"$checker" ./' + first, content)
        self.assertIn('./' + second, content)
        self.assertNotIn('for doc in', content)

    def test_changed_pages_share_one_markdown_lint_invocation(self):
        # markdown-lint.py renders the findings of every changed page in one
        # markdownlint-cli report, so the npx startup is paid once instead of
        # once per page, and a failing page no longer leaves the pages behind
        # it unchecked.
        first, second = self.create('website/docs/r/first.html.markdown',
                                    'website/docs/d/second.html.markdown')
        lint = checks.scoped_commands([first, second])['markdown-lint']
        self.assertEqual(lint.count('markdown-lint.py'), 1)
        self.assertIn('./' + first, lint)
        self.assertIn('./' + second, lint)
        self.assertNotIn('for doc in', lint)


class LocalDocumentContentCheckTest(unittest.TestCase):
    """The local quick content check batches pages into one checker process.

    go run recompiles the checker for every invocation, and the checker
    builds its alicloud/service registration index once per process, so a
    per-document go run pays both costs once per changed page.
    """

    SECTION_START = '# 2.6 Documentation content check'
    SECTION_END = '# 2.7 Consistency check'

    @classmethod
    def setUpClass(cls):
        script = (Path(__file__).resolve().parents[1] / 'local-ci-check.sh').read_text()
        section = script[script.index(cls.SECTION_START):script.index(cls.SECTION_END)]
        cls.code = '\n'.join(
            line for line in section.splitlines() if not line.lstrip().startswith('#'))

    def test_changed_pages_share_one_checker_invocation(self):
        self.assertEqual(self.code.count('document_check.go'), 1)
        self.assertIn('"${doc_check_targets[@]}"', self.code)
        self.assertNotIn('document_check.go" "$doc"', self.code)


class LocalQuickMisspellCheckTest(unittest.TestCase):
    """The quick misspell check follows the formal document CI.

    The formal document CI (scripts/ci/run-document-checks.py, wired up by
    .aoneci/document-check.yml and .github/workflows/document-check.yml) runs
    misspell v0.3.4 with the shared ignore list and no -locale, so legitimate
    API or provider literal values such as the enum "Cancelled" are not
    flagged as misspellings of "Canceled". The local quick check
    (scripts/local-ci-check.sh) must apply the same rule in both strict and
    smart mode.
    """

    SECTION_START = '# 2.3 Misspell check'
    SECTION_END = '# 4. Build Check'

    @classmethod
    def setUpClass(cls):
        script = (Path(__file__).resolve().parents[1] / 'local-ci-check.sh').read_text()
        section = script[script.index(cls.SECTION_START):script.index(cls.SECTION_END)]
        # Comments explain the rule and may mention the removed flags; only the
        # executed lines carry the contract being asserted.
        cls.section = '\n'.join(
            line for line in section.splitlines() if not line.lstrip().startswith('#'))

    def formal_ignore_list(self):
        match = re.search(r"-i '([^']+)'", checks.COMMANDS['misspell'])
        self.assertIsNotNone(match, 'formal document CI misspell rule missing its ignore list')
        return match.group(1)

    # Both formal document workflows install misspell from the same pinned
    # module path; listing them here lets the version test read the pins
    # instead of hardcoding v0.3.4 again.
    WORKFLOW_PINS = ('.github/workflows/document-check.yml', '.aoneci/document-check.yml')

    def formal_misspell_version(self):
        """Return the misspell version both formal document workflows pin.

        The version is read from the actual go install command of each
        workflow, so bumping either pin is what turns the related tests
        red; the cache-key line in the GitHub workflow also mentions the
        version and must not satisfy the lookup.
        """
        repo = Path(__file__).resolve().parents[2]
        versions = set()
        for workflow in self.WORKFLOW_PINS:
            text = (repo / workflow).read_text()
            found = re.findall(r'cmd/misspell@(v\d+\.\d+\.\d+)', text)
            self.assertTrue(found, 'misspell go install pin missing from ' + workflow)
            versions.update(found)
        self.assertEqual(
            len(versions), 1,
            'the document workflows pin different misspell versions: %s' % sorted(versions))
        return versions.pop()

    def test_installs_the_same_misspell_version_as_the_formal_ci(self):
        version = self.formal_misspell_version()
        self.assertIn('MISSPELL_VERSION="%s"' % version, self.section)
        self.assertIn('misspell@${MISSPELL_VERSION}', self.section)
        self.assertNotIn('@latest', self.section)

    def test_reinstalls_when_the_installed_misspell_is_not_pinned(self):
        # An existing misspell of another version must not satisfy the
        # install gate: the section compares the module the installed
        # binary was built from with the pinned version and reinstalls
        # on mismatch.
        self.assertIn('go version -m "$(command -v misspell)"', self.section)
        self.assertIn('version="$MISSPELL_VERSION"', self.section)

    def test_uses_the_shared_ignore_list_without_locale(self):
        self.assertNotIn('-locale', self.section)
        self.assertIn('MISSPELL_IGNORE_LIST="%s"' % self.formal_ignore_list(), self.section)

    def test_every_misspell_invocation_shares_the_formal_arguments(self):
        # Strict, smart and the executable guardrail (two misspell runs on one
        # line) all carry the shared ignore list; no invocation may spell out
        # a different -i argument.
        self.assertEqual(
            self.section.count(r'misspell -error -i \"$MISSPELL_IGNORE_LIST\"'), 4,
            'strict, smart and the two guardrail misspell runs must share one argument set')
        self.assertNotIn("-i '", self.section)

    def test_guardrail_actually_executes_misspell_on_fixtures(self):
        # The guardrail is the executable regression for the rule: it must run
        # misspell on a real misspelling (expecting failure) and on the enum
        # literal "Cancelled" (expecting success), instead of only asserting
        # on the command text.
        self.assertIn('MISSPELL_GUARDRAIL_DIR=$(mktemp -d)', self.section)
        self.assertIn('recieve', self.section)
        self.assertIn('Cancelled', self.section)
        self.assertIn('failed to flag an injected misspelling', self.section)


class ScopedMisspellIgnoreListTest(unittest.TestCase):
    """Every copy of the misspell ignore list must stay identical.

    run-document-checks.py spells the ignore list out twice (COMMANDS and the
    scoped branch), and the local quick check keeps a third copy. A drift in
    any single literal silently changes which words that path tolerates, so
    the scoped command is compared against the formal COMMANDS rule.
    """

    def test_scoped_misspell_command_uses_the_formal_ignore_list(self):
        with tempfile.TemporaryDirectory() as directory:
            original = Path.cwd()
            os.chdir(directory)
            try:
                doc = Path('website/docs/r/demo.html.markdown')
                doc.parent.mkdir(parents=True)
                doc.write_text('# Example\n')
                scoped = checks.scoped_commands([str(doc)])['misspell']
            finally:
                os.chdir(original)
        formal = re.search(r"-i '([^']+)'", checks.COMMANDS['misspell'])
        scoped_list = re.search(r"-i '([^']+)'", scoped)
        self.assertIsNotNone(formal, 'formal misspell rule missing its ignore list')
        self.assertIsNotNone(scoped_list, 'scoped misspell command missing its ignore list')
        self.assertEqual(scoped_list.group(1), formal.group(1))


class DocumentToolDirectoryTest(unittest.TestCase):
    def test_default_home_tools_work_without_new_environment_variable(self):
        self.check_tool_directory(override=False)

    def test_explicit_tool_directory_overrides_home_for_scoped_and_full_checks(self):
        self.check_tool_directory(override=True)

    def check_tool_directory(self, override):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            home = root / 'home'
            default = home / '.cache' / 'terraform-doc-tools'
            alternate = root / 'explicit tools with spaces'
            for tools in (default, alternate):
                tools.mkdir(parents=True)
                for tool in ('misspell', 'terrafmt'):
                    binary = tools / tool
                    binary.write_text('#!/bin/sh\nprintf "%s\\n" "$0" >> "$DOC_TOOL_LOG"\n')
                    binary.chmod(0o755)
            doc = root / 'website/docs/r/example.html.markdown'
            doc.parent.mkdir(parents=True)
            doc.write_text('# Example\n')
            log = root / 'invoked-tools'
            env = dict(os.environ, HOME=str(home), DOC_TOOL_LOG=str(log))
            env.pop('TF_DOC_TOOLS_DIR', None)
            if override:
                env['TF_DOC_TOOLS_DIR'] = str(alternate)
            previous = Path.cwd()
            try:
                os.chdir(root)
                for full in (False, True):
                    with self.subTest(full=full):
                        commands = checks.scoped_commands(['website/docs/r/example.html.markdown'], full=full)
                        log.write_text('')
                        for tool in ('misspell', 'terrafmt'):
                            subprocess.run(['bash', '-e', '-c', commands[tool]], env=env, check=True)
                        expected = alternate if override else default
                        self.assertEqual(log.read_text().splitlines(),
                                         [str(expected / tool) for tool in ('misspell', 'terrafmt')])
            finally:
                os.chdir(previous)


class ResolvedLinkCheckTest(unittest.TestCase):
    """The link check resolves one pinned library and checks every page once."""

    def command_for(self, *paths):
        with tempfile.TemporaryDirectory() as directory:
            for path in paths:
                doc = Path(directory) / path
                doc.parent.mkdir(parents=True, exist_ok=True)
                doc.write_text('# Example\n')
            previous = Path.cwd()
            os.chdir(directory)
            try:
                return checks.scoped_commands(list(paths))['markdown-link']
            finally:
                os.chdir(previous)

    def test_changed_pages_are_checked_by_one_batch_process(self):
        command = self.command_for('website/docs/r/first.html.markdown',
                                   'website/docs/r/second.html.markdown')
        self.assertEqual(command.count('npm install'), 1)
        self.assertIn('markdown-link-check@3.14.2', command)
        self.assertIn('markdown-link-check-batch.js', command)
        self.assertIn('MARKDOWN_LINK_CHECK_PREFIX="$link_check_dir"', command)
        self.assertIn('website/docs/r/first.html.markdown', command)
        self.assertIn('website/docs/r/second.html.markdown', command)
        # One process replaces the per-page xargs pipeline and the per-page
        # transport retry; the retry now lives inside the batch script.
        self.assertNotIn('npx', command)
        self.assertNotIn('xargs', command)
        self.assertNotIn('for doc in', command)
        self.assertNotIn('Network failure, retrying', command)

    def test_the_parallelism_is_configurable_in_the_environment(self):
        command = self.command_for('website/docs/r/demo.html.markdown')
        self.assertIn('--jobs "${LINK_CHECK_JOBS:-8}"', command)

    def test_no_matching_pages_short_circuits_without_an_install(self):
        command = self.command_for('website/docs/index.html.markdown')
        self.assertEqual(command, 'echo "No matching documentation files changed."')


class BatchLinkCheckE2ETest(unittest.TestCase):
    """The batch checker deduplicates URLs and retries transport noise only.

    These tests run the real markdown-link-check library against a local
    server that counts requests, so the verdicts are the library's own.
    """

    BATCH = Path(__file__).with_name('markdown-link-check-batch.js')

    @classmethod
    def setUpClass(cls):
        # The suite is part of the gate: a missing or failed npm install is a
        # real failure, never a skip, because silently skipping would leave the
        # deduplication contract unverified in CI. The rendered pipelines
        # install Node for exactly this suite (ci/provider-gates/render.py).
        cls.prefix = tempfile.mkdtemp(prefix='mlc-prefix-')
        try:
            install = subprocess.run(
                ['npm', 'install', '--silent', '--no-audit', '--no-fund',
                 '--prefix', cls.prefix, 'markdown-link-check@3.14.2'],
                capture_output=True, text=True)
        except OSError as error:
            raise AssertionError(
                'npm is not installed; the pipelines that run this suite must '
                'install Node (ci/provider-gates/render.py): %s' % error) from error
        if install.returncode != 0 or not Path(cls.prefix, 'node_modules').exists():
            raise AssertionError(
                'npm install markdown-link-check@3.14.2 failed (exit %d): %s'
                % (install.returncode, install.stderr[:200]))
        cls.server = cls.CountingServer()
        cls.server.start()

    @classmethod
    def tearDownClass(cls):
        cls.server.stop()
        subprocess.run(['rm', '-rf', cls.prefix], check=False)

    class CountingServer:
        """A local server counting requests: /ok, /status206, /missing,
        /always-flaky and /flaky/<n> hang up the first n connections."""

        def __init__(self):
            import http.server
            import threading
            self.requests = {}
            self.handler = http.server.BaseHTTPRequestHandler
            outer = self

            class Handler(self.handler):
                def log_message(self, *args):
                    pass

                def do_GET(self):
                    outer.requests[self.path] = outer.requests.get(self.path, 0) + 1
                    if self.path.startswith('/flaky') or self.path == '/always-flaky':
                        fails = 10**9
                        if self.path.startswith('/flaky/'):
                            fails = int(self.path.rsplit('/', 1)[1])
                        if outer.requests[self.path] <= fails:
                            self.connection.close()
                            return
                        self.send_response(200)
                        self.end_headers()
                        return
                    if self.path == '/missing':
                        self.send_response(404)
                        self.end_headers()
                        return
                    if self.path == '/status206':
                        self.send_response(206)
                        self.end_headers()
                        return
                    self.send_response(200)
                    self.end_headers()

            self.httpd = http.server.ThreadingHTTPServer(('127.0.0.1', 0), Handler)
            self.thread = threading.Thread(target=self.httpd.serve_forever)

        def start(self):
            self.thread.start()

        def stop(self):
            self.httpd.shutdown()
            self.httpd.server_close()
            self.thread.join()

        def count(self, path):
            return self.requests.get(path, 0)

    def run_batch(self, pages, config=None):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            for name, content in pages.items():
                page = root / name
                page.parent.mkdir(parents=True, exist_ok=True)
                page.write_text(content)
            config_path = root / 'link-config.json'
            config_path.write_text(json.dumps(config or {
                'timeout': '5s', 'retryOn429': False,
                'aliveStatusCodes': [200, 206],
            }))
            result = subprocess.run(
                ['node', str(self.BATCH), '--config', 'link-config.json', '--jobs', '4']
                + list(pages),
                cwd=directory, capture_output=True, text=True,
                env=dict(os.environ,
                         MARKDOWN_LINK_CHECK_PREFIX=self.prefix,
                         LINK_RETRY_BACKOFF='0,0'))
        return result.returncode, result.stdout + result.stderr

    def run_cli(self, pages, config=None):
        """The original per-page CLI, for differential verdict comparison."""
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            for name, content in pages.items():
                page = root / name
                page.parent.mkdir(parents=True, exist_ok=True)
                page.write_text(content)
            config_path = root / 'link-config.json'
            config_path.write_text(json.dumps(config or {
                'timeout': '5s', 'retryOn429': False,
                'aliveStatusCodes': [200, 206],
            }))
            cli = Path(self.prefix) / 'node_modules/markdown-link-check/markdown-link-check'
            result = subprocess.run(
                ['node', str(cli), '--quiet', '--verbose', '--config', 'link-config.json']
                + list(pages),
                cwd=directory, capture_output=True, text=True)
        return result.returncode, result.stdout + result.stderr

    def test_repeated_url_is_fetched_once_per_run(self):
        # The same URL on several pages shares one verdict and one request.
        url = f'http://127.0.0.1:{self.server.httpd.server_address[1]}/ok'
        code, output = self.run_batch({
            'a.md': f'# A\n[ok]({url})\n',
            'b.md': f'# B\n[same]({url})\n',
            'c.md': f'# C\n[again]({url})\n',
        })
        self.assertEqual(code, 0, output)
        self.assertEqual(self.server.count('/ok'), 1)
        self.assertIn('3 pages checked, 1 unique remote URL fetched', output)

    def test_transient_failure_recovers_through_the_url_retry(self):
        port = self.server.httpd.server_address[1]
        code, output = self.run_batch({
            'a.md': f'# A\n[flaky](http://127.0.0.1:{port}/flaky/2)\n',
        })
        self.assertEqual(code, 0, output)
        self.assertIn('Network failure, retrying (1/3)', output)
        self.assertIn('Network failure, retrying (2/3)', output)
        self.assertEqual(self.server.count('/flaky/2'), 3)

    def test_persistent_transport_failure_fails_with_capped_attempts(self):
        port = self.server.httpd.server_address[1]
        code, output = self.run_batch({
            'a.md': f'# A\n[always](http://127.0.0.1:{port}/always-flaky)\n',
        })
        self.assertEqual(code, 1, output)
        self.assertIn('Status: 0', output)
        self.assertIn('socket hang up', output)
        self.assertEqual(output.count('[✖]'), 1, output)
        self.assertEqual(output.count('Status: 0'), 1, output)
        self.assertEqual(self.server.count('/always-flaky'), 3)

    def test_real_http_failure_is_not_retried(self):
        port = self.server.httpd.server_address[1]
        code, output = self.run_batch({
            'a.md': f'# A\n[missing](http://127.0.0.1:{port}/missing)\n',
        })
        self.assertEqual(code, 1, output)
        self.assertIn('Status: 404', output)
        self.assertIn('ERROR: 1 dead link found in a.md', output)
        self.assertEqual(output.count('[✖]'), 1, output)
        self.assertEqual(output.count('Status: 404'), 1, output)
        self.assertEqual(self.server.count('/missing'), 1)

    def test_partial_content_status_is_alive(self):
        port = self.server.httpd.server_address[1]
        code, output = self.run_batch({
            'a.md': f'# A\n[partial](http://127.0.0.1:{port}/status206)\n',
        })
        self.assertEqual(code, 0, output)

    def test_missing_anchor_on_the_page_still_fails_without_network(self):
        code, output = self.run_batch({
            'a.md': '# A\n[jump](#no-such-anchor)\n',
        })
        self.assertEqual(code, 1, output)
        self.assertIn('#no-such-anchor', output)
        self.assertEqual(self.server.requests, {})

    def test_relative_link_resolves_against_the_page_directory(self):
        # The CLI passes the page's directory as baseUrl; the batch must do
        # the same or every relative link dies with an invalid URL.
        code, output = self.run_batch({
            'nested/target.md': '# Target\n',
            'nested/source.md': '# Source\n[rel](./target.md)\n',
        })
        self.assertEqual(code, 0, output)
        self.assertIn('0 unique remote URLs fetched', output)

    def test_missing_relative_target_fails_exactly_like_the_cli(self):
        pages = {'nested/source.md': '# Source\n[rel](./target.md)\n'}
        code, output = self.run_batch(pages)
        cli_code, cli_output = self.run_cli(pages)
        self.assertEqual(cli_code, 1, cli_output)
        self.assertEqual(code, cli_code)
        self.assertIn('Status: 400', output)
        self.assertIn('Status: 400', cli_output)

    def test_the_same_relative_string_is_isolated_per_page(self):
        # ./target.md means a different file in each directory, so one page
        # passes and the other fails: page-local links never share a verdict.
        code, output = self.run_batch({
            'a/target.md': '# Target\n',
            'a/page.md': '# A\n[present](./target.md)\n',
            'b/page.md': '# B\n[absent](./target.md)\n',
        })
        self.assertEqual(code, 1, output)
        self.assertIn('ERROR: 1 dead link found in b/page.md', output)
        self.assertNotIn('a/page.md !', output)

    def test_anchor_verdicts_match_the_cli(self):
        pages = {'anchors.md': '# Title\n[good](#title)\n[bad](#no-such-anchor)\n'}
        code, output = self.run_batch(pages)
        cli_code, cli_output = self.run_cli(pages)
        self.assertEqual(cli_code, 1, cli_output)
        self.assertEqual(code, cli_code)
        self.assertIn('#no-such-anchor', output)
        self.assertIn('#no-such-anchor', cli_output)
        self.assertIn('0 unique remote URLs fetched', output)

    def test_ignored_pattern_is_never_requested(self):
        code, output = self.run_batch({
            'a.md': '# A\n[ignored](https://ignore.example/anything)\n',
        }, config={
            'timeout': '5s', 'aliveStatusCodes': [200, 206],
            'ignorePatterns': [{'pattern': '^https?://ignore\\.example'}],
        })
        self.assertEqual(code, 0, output)
        self.assertIn('0 unique remote URLs fetched', output)


class DocumentFullScopeTest(unittest.TestCase):
    def setUp(self):
        self.directory = tempfile.TemporaryDirectory()
        self.addCleanup(self.directory.cleanup)
        self.original = Path.cwd()
        os.chdir(self.directory.name)
        self.addCleanup(os.chdir, self.original)
        Path('website/docs/r').mkdir(parents=True)
        Path('website/docs/r/changed.html.markdown').write_text('# Valid example\n')
        Path('website/docs/r/unchanged.html.markdown').write_text('INVALID')
        self.tools = Path(self.directory.name) / 'tools'
        self.tools.mkdir()
        # Stand in for the tools: reject a finding in any file actually selected.
        for name in ('terrafmt', 'misspell'):
            binary = self.tools / name
            binary.write_text('#!' + sys.executable + '\n'
                              'from pathlib import Path\nimport sys\n'
                              'for arg in sys.argv[1:]:\n'
                              '    path = Path(arg)\n'
                              '    files = path.rglob("*.markdown") if path.is_dir() else [path]\n'
                              '    for file in files:\n'
                              '        if file.is_file() and "INVALID" in file.read_text():\n'
                              '            print("Finding in", file)\n'
                              '            sys.exit(1)\n')
            binary.chmod(0o755)

    def run_group(self, paths, group, full=False):
        with mock.patch.object(checks, 'changed_paths', return_value=paths), \
                mock.patch.object(sys, 'argv', ['run-document-checks.py', '--group', group]), \
                mock.patch.dict(os.environ, TF_DOC_TOOLS_DIR=str(self.tools),
                                DOCUMENT_CHECK_FULL=str(full).lower()), \
                contextlib.redirect_stdout(io.StringIO()):
            return checks.main()

    def test_ordinary_pr_checks_changed_documents_only(self):
        for group in ('format', 'spelling'):
            with self.subTest(group=group):
                self.assertEqual(self.run_group(['website/docs/r/changed.html.markdown'], group), 0)
                self.assertEqual(self.run_group(['website/docs/r/unchanged.html.markdown'], group), 1)

    def test_shared_inputs_find_errors_in_unchanged_documents(self):
        for path in ('.aoneci/document-check.yml', '.go-version', '.markdown-link-check.json',
                     'scripts/document/document_check.go', 'scripts/ci/run-document-checks.py'):
            for group in ('format', 'spelling'):
                with self.subTest(path=path, group=group):
                    self.assertEqual(self.run_group([path], group), 1)

    def test_master_full_mode_finds_errors_after_unrelated_changes(self):
        for group in ('format', 'spelling'):
            with self.subTest(group=group):
                self.assertEqual(self.run_group(['README.md'], group, full=True), 1)


class AvailableSinceVersionCheckTest(unittest.TestCase):
    """Verify newly added attribute Available since versions are unreleased."""

    def test_detect_release_versions_prefers_changelog_v2_and_stable_tags(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            (root / 'CHANGELOG-v2.md').write_text(
                '## 2.5.0 (Unreleased)\n\n## 2.4.0 (November 27, 2026)\n'
            )
            (root / 'CHANGELOG.md').write_text(
                '## 1.295.0 (Unreleased)\n\n## 1.294.0 (October 8, 2026)\n'
            )
            released, next_ver = checks.detect_release_versions(root)
            self.assertEqual(released, (2, 4, 0))
            self.assertEqual(next_ver, (2, 5, 0))

    def test_detect_release_versions_uses_stable_git_tags_and_ignores_prereleases(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            subprocess.run(['git', 'init', '-q', '-b', 'master'], cwd=root, check=True)
            subprocess.run(['git', 'config', 'core.hooksPath', '/dev/null'], cwd=root, check=True)
            subprocess.run(['git', 'config', 'user.name', 'Test'], cwd=root, check=True)
            subprocess.run(['git', 'config', 'user.email', 'test@example.invalid'], cwd=root, check=True)
            (root / 'README.md').write_text('# Demo\n')
            subprocess.run(['git', 'add', 'README.md'], cwd=root, check=True)
            subprocess.run(['git', 'commit', '-q', '-m', 'init'], cwd=root, check=True)
            subprocess.run(['git', 'tag', 'v2.4.0'], cwd=root, check=True)
            subprocess.run(['git', 'tag', 'v2.6.0-beta1'], cwd=root, check=True)
            subprocess.run(['git', 'tag', 'bench-holdout-cr-999'], cwd=root, check=True)

            (root / 'CHANGELOG-v2.md').write_text('## 2.5.0 (December 4, 2026)\n')
            self.assertEqual(checks.detect_release_versions(root, base='HEAD'),
                             ((2, 4, 0), (2, 5, 0)))
            (root / 'CHANGELOG-v2.md').unlink()

            released, next_ver = checks.detect_release_versions(root)
            self.assertEqual(released, (2, 4, 0))
            self.assertEqual(next_ver, (2, 5, 0))

    def test_new_attribute_with_next_unreleased_version_passes(self):
        diff = (
            '--- a/website/docs/r/demo.html.markdown\n'
            '+++ b/website/docs/r/demo.html.markdown\n'
            '@@ -20,0 +21,2 @@\n'
            '+* `new_star` - (Optional, Available since v2.5.0) Star bullet.\n'
            '+- `new_dash` - (Computed, Available since v2.5.0) Dash bullet.\n'
        )
        findings = checks.check_available_since_diff(diff, (2, 4, 0), (2, 5, 0))
        self.assertEqual(findings, [])

    def test_new_attribute_with_already_released_or_older_version_fails(self):
        diff = (
            '--- a/website/docs/r/demo.html.markdown\n'
            '+++ b/website/docs/r/demo.html.markdown\n'
            '@@ -20,0 +21,2 @@\n'
            '+* `stale_current` - (Optional, Available since v2.4.0) Same as latest tag.\n'
            '+- `stale_older` - (Computed,Available since v2.3.0) Older than latest tag.\n'
        )
        findings = checks.check_available_since_diff(diff, (2, 4, 0), (2, 5, 0))
        self.assertEqual(len(findings), 2, findings)
        self.assertIn('website/docs/r/demo.html.markdown:21:', findings[0])
        self.assertIn('`stale_current`', findings[0])
        self.assertIn('v2.4.0', findings[0])
        self.assertIn('v2.5.0', findings[0])
        self.assertIn('website/docs/r/demo.html.markdown:22:', findings[1])
        self.assertIn('`stale_older`', findings[1])
        self.assertIn('v2.3.0', findings[1])
        self.assertIn('v2.5.0', findings[1])

    def test_modifying_or_moving_existing_old_version_attribute_passes(self):
        diff = (
            '--- a/website/docs/r/demo.html.markdown\n'
            '+++ b/website/docs/r/demo.html.markdown\n'
            '@@ -10,1 +10,1 @@\n'
            '-* `existing_attr` - (Optional, Available since v1.200.0) Old wording.\n'
            '+* `existing_attr` - (Optional, Available since v1.200.0) Better wording with `foo`.\n'
            '@@ -15,1 +15,0 @@\n'
            '-* `moved_attr` - (Optional, Available since v2.3.0) Relocated field.\n'
            '@@ -30,0 +29,2 @@\n'
            '+* `moved_attr` - (Optional, Available since v2.3.0) Relocated field.\n'
            '+-> **NOTE:** Historical note: Available since v1.120.0 in legacy mode.\n'
        )
        findings = checks.check_available_since_diff(diff, (2, 4, 0), (2, 5, 0))
        self.assertEqual(findings, [])

    def test_end_to_end_cli_check_and_node_group_wiring(self):
        self.assertIn('available-since', checks.GROUPS['node'])
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            subprocess.run(['git', 'init', '-q', '-b', 'master'], cwd=root, check=True)
            subprocess.run(['git', 'config', 'core.hooksPath', '/dev/null'], cwd=root, check=True)
            subprocess.run(['git', 'config', 'user.name', 'Test'], cwd=root, check=True)
            subprocess.run(['git', 'config', 'user.email', 'test@example.invalid'], cwd=root, check=True)
            (root / 'CHANGELOG-v2.md').write_text(
                '## 2.5.0 (Unreleased)\n\n## 2.4.0 (November 27, 2026)\n'
            )
            doc = root / 'website/docs/r/demo.html.markdown'
            doc.parent.mkdir(parents=True)
            doc.write_text(
                '# alicloud_demo\n\n'
                '* `legacy` - (Optional, Available since v1.180.0) Old description.\n'
            )
            subprocess.run(['git', 'add', '.'], cwd=root, check=True)
            subprocess.run(['git', 'commit', '-q', '-m', 'base'], cwd=root, check=True)
            subprocess.run(['git', 'tag', 'v2.4.0'], cwd=root, check=True)
            base = subprocess.check_output(['git', 'rev-parse', 'HEAD'], cwd=root, text=True).strip()

            # Commit 1: edit legacy attribute + add valid v2.5.0 attribute -> PASS.
            doc.write_text(
                '# alicloud_demo\n\n'
                '* `legacy` - (Optional, Available since v1.180.0) Clarified description.\n'
                '* `valid_new` - (Optional, Available since v2.5.0) New field.\n'
            )
            subprocess.run(['git', 'add', '.'], cwd=root, check=True)
            subprocess.run(['git', 'commit', '-q', '-m', 'good'], cwd=root, check=True)
            good_head = subprocess.check_output(['git', 'rev-parse', 'HEAD'], cwd=root, text=True).strip()

            script = str(Path(__file__).with_name('run-document-checks.py'))
            ok_proc = subprocess.run(
                [sys.executable, script, '--check-available-since', 'website/docs/r/demo.html.markdown'],
                cwd=root, capture_output=True, text=True,
                env=dict(os.environ, DIFF_BASE=base, DIFF_HEAD=good_head),
            )
            self.assertEqual(ok_proc.returncode, 0, ok_proc.stdout + ok_proc.stderr)

            # Commit 2: add attribute mistakenly tagged v2.4.0 -> FAIL.
            doc.write_text(
                '# alicloud_demo\n\n'
                '* `legacy` - (Optional, Available since v1.180.0) Clarified description.\n'
                '* `valid_new` - (Optional, Available since v2.5.0) New field.\n'
                '- `wrong_old` - (Optional, Available since v2.4.0) Wrong version.\n'
            )
            subprocess.run(['git', 'add', '.'], cwd=root, check=True)
            subprocess.run(['git', 'commit', '-q', '-m', 'bad'], cwd=root, check=True)
            bad_head = subprocess.check_output(['git', 'rev-parse', 'HEAD'], cwd=root, text=True).strip()

            bad_proc = subprocess.run(
                [sys.executable, script, '--check-available-since', 'website/docs/r/demo.html.markdown'],
                cwd=root, capture_output=True, text=True,
                env=dict(os.environ, DIFF_BASE=base, DIFF_HEAD=bad_head),
            )
            self.assertEqual(bad_proc.returncode, 1, bad_proc.stdout + bad_proc.stderr)
            self.assertIn('`wrong_old`', bad_proc.stdout)
            self.assertIn('v2.4.0', bad_proc.stdout)
            self.assertIn('v2.5.0', bad_proc.stdout)
            self.assertNotIn('`legacy`', bad_proc.stdout)


class LocalQuickFormalGateParityTest(unittest.TestCase):
    """local-ci-check.sh runs the same retry and docs gates as Code CI.

    The quick pre-PR entry previously passed while the Code MR pipeline failed
    RetryPolicyGuard and the docs inline-code step. The internal Code CI runs
    the inline-code checker directly on the change range; the local entry
    reuses it through the inline-code group, and both gates judge the full
    comparison range rather than only the latest commit.
    """

    @classmethod
    def setUpClass(cls):
        cls.repo = Path(__file__).resolve().parents[2]
        script = (cls.repo / 'scripts/local-ci-check.sh').read_text()
        # Executed lines only: comments describe the gates and must not satisfy
        # the assertions on their own.
        cls.code = '\n'.join(
            line for line in script.splitlines() if not line.lstrip().startswith('#'))

    def test_retry_policy_guard_runs_on_the_commit_range(self):
        # The quick entry delegates the worktree snapshot and guard call to one
        # gate script that fails closed when the snapshot is unavailable.
        self.assertIn('ci/retry-quick-gate.sh', self.code)
        self.assertIn('$CI_COMPARE_BASE', self.code)
        gate = (self.repo / 'scripts/ci/retry-quick-gate.sh').read_text()
        gate_code = '\n'.join(
            line for line in gate.splitlines() if not line.lstrip().startswith('#'))
        snapshot = (self.repo / 'scripts/ci/worktree-snapshot.sh').read_text()
        snapshot_code = '\n'.join(
            line for line in snapshot.splitlines() if not line.lstrip().startswith('#'))
        # The dirty worktree is captured through a temporary index commit.
        self.assertIn('worktree-snapshot.sh', gate_code)
        self.assertIn('GIT_INDEX_FILE=', snapshot_code)
        self.assertIn('git read-tree HEAD', snapshot_code)
        self.assertIn('git add -A', snapshot_code)
        self.assertIn('git write-tree', snapshot_code)
        self.assertIn('unable to snapshot the dirty worktree', gate_code)
        # Untracked worktree files are snapshotted and trigger the gate too.
        self.assertIn('git status --porcelain', gate_code)
        self.assertNotIn('--untracked-files=no', gate_code)
        # No fail-open fallback to HEAD when the snapshot cannot be created.
        self.assertNotIn('stash create', gate_code)
        self.assertNotIn('stash create', self.code)
        self.assertIn('git ls-files --others --exclude-standard', self.code)
        # The trigger predicate reads the same comparison range as the gate,
        # so a multi-commit branch is not silently skipped.
        self.assertIn('printf \'%s\\n\' "$GATE_FILES"', self.code)
        self.assertIn('is not an ancestor of HEAD', self.code)

    def test_document_checks_run_the_inline_code_group(self):
        self.assertEqual(checks.GROUPS['inline-code'], ('inline-code',))
        self.assertIn('run-document-checks.py" --group inline-code', self.code)
        # A dirty tree keeps the same rule through the checker the group runs.
        self.assertIn('document/inlinecode/inline_code_check.go', self.code)
        self.assertIn('inline_code_check.go', checks.COMMANDS['inline-code'])
        # Dirty and untracked docs are judged through a worktree snapshot too.
        self.assertIn('ci/worktree-snapshot.sh', self.code)
        self.assertNotIn('git diff "$DOC_INLINE_BASE" --', self.code)
        # Docs changes anywhere in the comparison range trigger the gate, not
        # only the latest commit or the working tree.
        self.assertIn('echo "$GATE_FILES" | grep -q "website/docs"', self.code)

    def test_document_checks_run_the_doc_value_gate(self):
        self.assertEqual(checks.GROUPS['doc-value'], ('doc-value',))
        # GitHub docs-go runs the combined go group, so the incremental gate
        # must be part of it to reach GitHub as well.
        self.assertIn('doc-value', checks.GROUPS['go'])
        self.assertIn('run-document-checks.py" --group doc-value', self.code)
        self.assertIn('doc_value_gate.py', checks.COMMANDS['doc-value'])
        self.assertIn('test_doc_value_gate.py', checks.COMMANDS['doc-value'])
        # Same trigger range as the inline-code gate: docs changes anywhere in
        # the comparison range, not only the latest commit or the working tree.
        self.assertIn('echo "$GATE_FILES" | grep -q "website/docs"', self.code)

    def test_untracked_doc_increment_is_checked_through_snapshot(self):
        if shutil.which('go') is None:
            self.skipTest('go toolchain is not available')
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            (root / 'scripts/ci').mkdir(parents=True)
            shutil.copy2(self.repo / 'scripts/ci/worktree-snapshot.sh',
                         root / 'scripts/ci/worktree-snapshot.sh')
            shutil.copytree(self.repo / 'scripts/document/inlinecode',
                            root / 'scripts/document/inlinecode')
            (root / 'go.mod').write_text('module example.com/inline\n\ngo 1.21\n')
            (root / 'tracked.txt').write_text('base\n')
            self.git(root, 'init', '-q', '-b', 'master')
            self.git(root, 'config', 'core.hooksPath', '/dev/null')
            self.git(root, 'config', 'user.name', 'Untracked Doc Test')
            self.git(root, 'config', 'user.email', 'ci@example.invalid')
            base = self.commit(root)

            doc = root / 'website/docs/r/demo.html.markdown'
            doc.parent.mkdir(parents=True)
            doc.write_text('# alicloud_demo\n\n* `x` - Valid values: HTTP.\n')
            bad = self.check_untracked_doc(root, base)
            self.assertEqual(bad.returncode, 1, bad.stdout + bad.stderr)
            self.assertIn('Valid values', bad.stdout)

            doc.write_text('# alicloud_demo\n\n* `x` - Valid values: `HTTP`.\n')
            good = self.check_untracked_doc(root, base)
            self.assertEqual(good.returncode, 0, good.stdout + good.stderr)

    def check_untracked_doc(self, root, base):
        snapshot = subprocess.check_output(
            ['bash', 'scripts/ci/worktree-snapshot.sh'], cwd=root, text=True).strip()
        self.assertTrue(snapshot)
        diff = subprocess.check_output(
            ['git', 'diff', base, snapshot, '--', 'website/docs'], cwd=root, text=True)
        diff_file = root / 'docs.diff'
        diff_file.write_text(diff)
        return subprocess.run(
            ['go', 'run', 'scripts/document/inlinecode/inline_code_check.go', '-diff', str(diff_file)],
            cwd=root, capture_output=True, text=True)

    def test_inline_code_group_rejects_bad_increment_and_accepts_fixed_one(self):
        if shutil.which('go') is None:
            self.skipTest('go toolchain is not available')
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            (root / 'scripts/ci').mkdir(parents=True)
            shutil.copy2(Path(__file__).with_name('run-document-checks.py'),
                         root / 'scripts/ci/run-document-checks.py')
            shutil.copy2(Path(__file__).with_name('check_scope.py'),
                         root / 'scripts/ci/check_scope.py')
            shutil.copytree(self.repo / 'scripts/document/inlinecode',
                            root / 'scripts/document/inlinecode')
            (root / 'go.mod').write_text('module example.com/inline\n\ngo 1.21\n')
            doc = root / 'website/docs/r/demo.html.markdown'
            doc.parent.mkdir(parents=True)
            doc.write_text('# alicloud_demo\n\n* `x` - Valid values: `HTTP`.\n')
            self.git(root, 'init', '-q', '-b', 'master')
            self.git(root, 'config', 'core.hooksPath', '/dev/null')
            self.git(root, 'config', 'user.name', 'Inline Code Test')
            self.git(root, 'config', 'user.email', 'ci@example.invalid')
            base = self.commit(root)

            doc.write_text('# alicloud_demo\n\n* `x` - Valid values: HTTP.\n')
            bad_head = self.commit(root)
            bad = self.run_group(root, base, bad_head)
            self.assertEqual(bad.returncode, 1, bad.stdout + bad.stderr)
            self.assertIn('Valid values', bad.stdout)

            doc.write_text('# alicloud_demo\n\n* `x` - Valid values: `HTTP`.\n')
            good_head = self.commit(root)
            good = self.run_group(root, bad_head, good_head)
            self.assertEqual(good.returncode, 0, good.stdout + good.stderr)

    def test_doc_value_group_rejects_bad_increment_and_accepts_fixed_one(self):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            (root / 'scripts/ci').mkdir(parents=True)
            for name in ('run-document-checks.py', 'check_scope.py',
                         'doc_value_gate.py', 'test_doc_value_gate.py'):
                shutil.copy2(Path(__file__).with_name(name), root / 'scripts/ci' / name)
            doc = root / 'website/docs/r/demo.html.markdown'
            doc.parent.mkdir(parents=True)
            doc.write_text('# alicloud_demo\n\n## Argument Reference\n')
            self.git(root, 'init', '-q', '-b', 'master')
            self.git(root, 'config', 'core.hooksPath', '/dev/null')
            self.git(root, 'config', 'user.name', 'Doc Value Test')
            self.git(root, 'config', 'user.email', 'ci@example.invalid')
            base = self.commit(root)

            doc.write_text('# alicloud_demo\n\n## Argument Reference\n\n'
                           '* `status` - (Optional, String) The status of the instance.\n')
            bad_head = self.commit(root)
            bad = self.run_named_group(root, base, bad_head, 'doc-value')
            self.assertEqual(bad.returncode, 1, bad.stdout + bad.stderr)
            self.assertIn('`status`', bad.stdout)

            doc.write_text('# alicloud_demo\n\n## Argument Reference\n\n'
                           '* `status` - (Optional, String) The status of the instance. '
                           'Valid values: `Running`, `Stopped`.\n')
            good_head = self.commit(root)
            good = self.run_named_group(root, bad_head, good_head, 'doc-value')
            self.assertEqual(good.returncode, 0, good.stdout + good.stderr)

    @staticmethod
    def git(root, *args):
        subprocess.run(['git', *args], cwd=root, check=True,
                       stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)

    def commit(self, root):
        subprocess.run(['git', 'add', '.'], cwd=root, check=True)
        subprocess.run(['git', 'commit', '-q', '-m', 'fixture'], cwd=root, check=True)
        return subprocess.check_output(['git', 'rev-parse', 'HEAD'], cwd=root, text=True).strip()

    def run_group(self, root, base, head):
        return self.run_named_group(root, base, head, 'inline-code')

    def run_named_group(self, root, base, head, group):
        return subprocess.run(
            [sys.executable, 'scripts/ci/run-document-checks.py', '--group', group],
            cwd=root, capture_output=True, text=True,
            env=dict(os.environ, DIFF_BASE=base, DIFF_HEAD=head),
        )


if __name__ == '__main__':
    unittest.main()
