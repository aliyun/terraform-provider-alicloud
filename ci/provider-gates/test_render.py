import os
from pathlib import Path
import subprocess
import tempfile
import unittest

import yaml

from render import (PIN_DIR, PIN_FILE, NODE_VERSION, ROOT, adapt_command,
                    ensure_node, pin_job, use_checker)


class CheckerRestoreTest(unittest.TestCase):
    def test_restore_removes_candidate_only_rule_and_preserves_provider_change(self):
        self.check_restore('Content', 'scripts/document', ('scripts/doccheck',))

    def test_schema_checkers_restore_dependencies_missing_from_candidate(self):
        for job, rules in [('BreakingChange', 'scripts/compatibility'),
                           ('Consistency', 'scripts/consistency')]:
            with self.subTest(job=job):
                dependencies = ['scripts/internal/splitlayout',
                                'scripts/internal/frameworkschema']
                if job == 'Consistency':
                    dependencies.append('scripts/doccheck')
                self.check_restore(job, rules, tuple(dependencies))

    def check_restore(self, job, rules_dir, dependencies):
        with tempfile.TemporaryDirectory() as temp:
            repo = Path(temp)
            rules = repo / rules_dir
            rules.mkdir(parents=True)
            original = rules / 'original'
            original.write_text('target')
            helpers = [repo / directory / 'helper.go' for directory in dependencies]
            for helper in helpers:
                helper.parent.mkdir(parents=True)
                helper.write_text('target')
            provider = repo / 'provider'
            provider.write_text('target')

            def git(*args):
                return subprocess.check_output(['git', *args], cwd=repo, text=True).strip()

            def commit():
                git('add', '.')
                git('-c', 'user.name=CI', '-c', 'user.email=ci@example.org',
                    '-c', 'commit.gpgsign=false', 'commit', '-qm', 'fixture')
                return git('rev-parse', 'HEAD')

            git('init', '-q')
            target = commit()
            git('clone', '-q', '.', '.git/provider-checker')
            extra = rules / 'candidate-only'
            extra.write_text('candidate')
            original.unlink()
            for helper in helpers:
                helper.unlink()
            provider.write_text('candidate')
            head = commit()
            pin_dir = repo / PIN_DIR
            pin_dir.mkdir()
            (pin_dir / PIN_FILE).write_text(target + '\n')
            step = use_checker(job, {})[-1]
            subprocess.run(['bash', '-c', step['run']], cwd=repo, check=True,
                           env=dict(os.environ, CODE_HEAD=head))
            for helper in helpers:
                self.assertEqual(helper.read_text(), 'target')
            self.assertFalse(extra.exists())
            self.assertEqual(original.read_text(), 'target')
            self.assertEqual(provider.read_text(), 'candidate')
            self.assertEqual(git('rev-parse', 'HEAD'), head)


class CheckerPinTest(unittest.TestCase):
    def test_artifact_handoff_and_validation(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            subprocess.run(['git', 'init', '-q'], cwd=root, check=True)
            subprocess.run(['git', '-c', 'user.name=CI', '-c', 'user.email=ci@example.org',
                            '-c', 'core.hooksPath=/dev/null', '-c', 'commit.gpgsign=false',
                            'commit', '--allow-empty', '-qm', 'target'], cwd=root, check=True)
            sha = subprocess.check_output(['git', 'rev-parse', 'HEAD'], cwd=root, text=True).strip()
            producer = pin_job()['steps']
            condition = 'condition'
            download, load, checkout, verify = use_checker('CheckScope', {'when': condition})
            self.assertTrue(all(s['when'] == condition for s in (download, load, checkout, verify)))
            self.assertEqual(producer[-1]['inputs']['name'], download['inputs']['name'])
            self.assertEqual(checkout['inputs']['commit'], '${{ steps.checker_pin.outputs.sha }}')
            outputs = root / 'outputs'
            outputs.mkdir()
            env = dict(os.environ, CODE_HEAD=sha, AONE_CI_OUTPUTS=str(outputs))
            env.pop('CHECKER_SHA', None)

            def run(step):
                return subprocess.run(['bash', '-c', step['run']], cwd=root, env=env,
                                      text=True, capture_output=True)

            self.assertEqual(run(producer[1]).returncode, 0)
            dest = root / download['inputs']['path']
            dest.mkdir()
            self.assertNotEqual(run(load).returncode, 0)
            manifest = dest / PIN_FILE
            (root / producer[-1]['inputs']['path']).rename(manifest)
            self.assertEqual(run(load).returncode, 0)
            self.assertEqual((outputs / 'sha').read_text(), sha)
            subprocess.run(['git', 'clone', '-q', '.', '.git/provider-checker'], cwd=root, check=True)
            self.assertEqual(run(verify).returncode, 0)
            manifest.write_text('a' * 40 + '\n')
            mismatch = run(verify)
            self.assertNotEqual(mismatch.returncode, 0)
            self.assertIn('expected', mismatch.stderr)
            manifest.write_text('master\n')
            self.assertNotEqual(run(load).returncode, 0)


class PipelineSafetyDiscoveryTest(unittest.TestCase):
    def test_example_suite_uses_candidate_or_pinned_checker_according_to_base(self):
        command = adapt_command('PipelineSafety',
                                "python3 -m unittest discover -s scripts/example-check -p 'test_*.py'")
        with tempfile.TemporaryDirectory() as temp:
            repo = Path(temp)
            def git(*args):
                return subprocess.check_output(['git', '-c', 'core.hooksPath=/dev/null',
                                                '-c', 'user.name=CI', '-c', 'user.email=ci@example.org',
                                                '-c', 'commit.gpgsign=false', *args], cwd=repo, text=True).strip()

            git('init', '-q')
            git('commit', '--allow-empty', '-qm', 'base before suite')
            old_base = git('rev-parse', 'HEAD')
            suite = Path('scripts/example-check')
            test_file = suite / 'test_origin.py'
            (repo / suite).mkdir(parents=True)
            test_module = "import unittest\nclass Origin(unittest.TestCase):\n    def test_origin(self):\n        print(%r)\n"
            (repo / test_file).write_text(test_module % "candidate suite")
            git('add', str(suite))
            git('commit', '-qm', 'add suite')
            new_base = git('rev-parse', 'HEAD')
            checker = repo / '.git/provider-checker'
            (checker / suite).mkdir(parents=True)
            (checker / test_file).write_text(test_module % "target suite")

            def run(base):
                return subprocess.run(['bash', '-eu', '-c', command], cwd=repo, text=True,
                                      capture_output=True, env=dict(os.environ, DIFF_BASE=base,
                                                                   PYTHONDONTWRITEBYTECODE='1'))

            present = run(new_base)
            self.assertEqual(present.returncode, 0, present.stderr)
            self.assertIn('candidate suite', present.stdout)
            git('rm', '-qr', str(suite))
            historical = run(old_base)
            self.assertEqual(historical.returncode, 0, historical.stderr)
            self.assertIn('target suite', historical.stdout)
            removed = run(new_base)
            self.assertNotEqual(removed.returncode, 0)
            self.assertIn('Required candidate fixture removed: scripts/example-check', removed.stderr)


class NodeToolchainTest(unittest.TestCase):
    """Jobs running the npm-resolved link-check E2E suite need Node."""

    def test_the_suite_job_installs_node_next_to_its_toolchain(self):
        job = {'steps': [
            {'uses': 'checkout'},
            {'uses': 'setup-env', 'inputs': {'go-version': '1.26.10'}},
            {'run': 'python3 -m unittest discover -s scripts/ci -p test_document_checks.py'},
        ]}
        ensure_node('PipelineSafety', job)
        self.assertEqual(job['steps'][1]['inputs'],
                         {'go-version': '1.26.10', 'node-version': NODE_VERSION})

    def test_an_explicit_node_pin_is_preserved(self):
        job = {'steps': [
            {'uses': 'setup-env', 'inputs': {'node-version': '22'}},
            {'run': 'python3 -m unittest discover -s scripts/ci -p test_document_checks.py'},
        ]}
        ensure_node('MarkdownQuality', job)
        self.assertEqual(job['steps'][0]['inputs']['node-version'], '22')

    def test_jobs_without_the_suite_are_untouched(self):
        job = {'steps': [
            {'uses': 'setup-env', 'inputs': {'go-version': '1.26.10'}},
            {'run': 'python3 -m unittest discover -s scripts/ci -p test_check_scope.py'},
        ]}
        ensure_node('CheckScope', job)
        self.assertEqual(job['steps'][0]['inputs'], {'go-version': '1.26.10'})

    def test_a_job_running_the_suite_without_setup_env_fails_the_render(self):
        job = {'steps': [
            {'run': 'python3 -m unittest discover -s scripts/ci -p test_document_checks.py'},
        ]}
        with self.assertRaises(SystemExit):
            ensure_node('PipelineSafety', job)


class PipelineSafetyNodeDeclarationTest(unittest.TestCase):
    """The basic pipeline installs Node for the document-checks E2E suite.

    test_document_checks.py resolves its link-check toolchain through npm, so
    the PipelineSafety job that runs it must declare Node next to its Go
    toolchain. The declaration lives in the .aoneci source and must reach the
    rendered template that real pipeline runs consume.
    """

    SOURCE = ROOT / '.aoneci/acctest-terraform-basic.yml'
    TEMPLATE = ROOT / 'ci/templates/provider-basic.yaml'

    def setUp(self):
        self.source_job = yaml.safe_load(self.SOURCE.read_text())['jobs']['PipelineSafety']
        self.template_job = yaml.safe_load(self.TEMPLATE.read_text())['jobs']['PipelineSafety']

    def setup_env_inputs(self, job):
        for step in job['steps']:
            if step.get('uses') == 'setup-env':
                return step['inputs']
        self.fail('PipelineSafety has no setup-env step')

    def test_the_source_declares_node_for_the_document_checks_suite(self):
        self.assertEqual(self.setup_env_inputs(self.source_job),
                         {'go-version': '1.26.10', 'node-version': '20'})

    def test_the_rendered_template_keeps_the_declared_node_toolchain(self):
        self.assertEqual(self.setup_env_inputs(self.template_job).get('node-version'), '20')


class StaticDefectGuardRenderTest(unittest.TestCase):
    def test_static_defect_guard_uses_pinned_checker_and_safety_fixture(self):
        cmd = adapt_command('StaticDefectGuard',
                            'GO111MODULE=off GOWORK=off go run scripts/ci/staticdefect/main.go -base "$DIFF_BASE" -head "$DIFF_HEAD"')
        self.assertIn('.git/provider-checker/scripts/ci/staticdefect/main.go', cmd)
        safety = adapt_command('PipelineSafety',
                               'python3 -m unittest discover -s scripts/ci -p test_aone_range.py\n'
                               'go test ./scripts/compatibility ./scripts/title ./scripts/ci/staticdefect')
        self.assertIn('run_fixture ./scripts/ci/staticdefect go test ./scripts/ci/staticdefect', safety)
