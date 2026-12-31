"""Regression tests for the doc-value gate shell backed by doccheck."""

import shutil
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path


REPO = Path(__file__).resolve().parents[2]
BASE_DOC = '# alicloud_demo\n\n## Argument Reference\n'
BAD_BULLET = '* `status` - (Optional, String) The status of the instance.\n'
GOOD_BULLET = ('* `status` - (Optional, String) The status of the instance. '
               'Valid values: `Running`, `Stopped`.\n')


class DocValueGateTest(unittest.TestCase):
    def setUp(self):
        if shutil.which('go') is None:
            self.skipTest('go toolchain is not available')
        directory = tempfile.TemporaryDirectory()
        self.addCleanup(directory.cleanup)
        self.root = Path(directory.name)
        (self.root / 'scripts/ci').mkdir(parents=True)
        shutil.copy2(REPO / 'go.mod', self.root / 'go.mod')
        shutil.copy2(REPO / 'go.sum', self.root / 'go.sum')
        shutil.copytree(REPO / 'scripts/doccheck', self.root / 'scripts/doccheck')
        shutil.copy2(REPO / 'scripts/ci/doc_value_gate.py',
                     self.root / 'scripts/ci/doc_value_gate.py')
        self.doc = self.root / 'website/docs/r/page.html.markdown'
        self.doc.parent.mkdir(parents=True)
        self.doc.write_text(BASE_DOC)
        for args in (
                ['git', 'init', '-q', '-b', 'master'],
                ['git', 'config', 'core.hooksPath', '/dev/null'],
                ['git', 'config', 'user.name', 'Doc Value Test'],
                ['git', 'config', 'user.email', 'ci@example.invalid'],
                ['git', 'add', '.'],
                ['git', 'commit', '-q', '-m', 'base']):
            subprocess.run(args, cwd=self.root, check=True,
                           stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)

    def run_gate(self, doc_text, pass_diff=True):
        self.doc.write_text(doc_text)
        diff = subprocess.check_output(
            ['git', 'diff', 'HEAD', '--', 'website/docs'], cwd=self.root, text=True)
        diff_file = self.root / 'docs.diff'
        diff_file.write_text(diff)
        args = [sys.executable, 'scripts/ci/doc_value_gate.py']
        if pass_diff:
            args += ['--diff', str(diff_file)]
        return subprocess.run(args, cwd=self.root, capture_output=True, text=True)

    def test_missing_values_fails(self):
        result = self.run_gate(BASE_DOC + '\n' + BAD_BULLET)
        self.assertEqual(result.returncode, 1, result.stdout + result.stderr)
        self.assertIn('`status`', result.stdout)
        self.assertIn('adds no documented value domain', result.stdout)

    def test_documented_values_pass(self):
        result = self.run_gate(BASE_DOC + '\n' + GOOD_BULLET)
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)

    def test_pinned_wrapper_reads_candidate_pages(self):
        pinned = self.root / '.git/provider-checker/scripts/ci/doc_value_gate.py'
        pinned.parent.mkdir(parents=True)
        shutil.copy2(self.root / 'scripts/ci/doc_value_gate.py', pinned)
        page = self.doc.with_name('new.html.markdown')
        diff = self.root / 'new.diff'
        for bullet, expected in [(GOOD_BULLET, 0), (BAD_BULLET, 1)]:
            page.write_text(BASE_DOC + '\n' + bullet)
            subprocess.run(['git', 'add', str(page)], cwd=self.root, check=True)
            diff.write_bytes(subprocess.check_output(
                ['git', 'diff', '--cached', '--', 'website/docs'], cwd=self.root))
            result = subprocess.run([sys.executable, str(pinned), '--diff', str(diff)],
                                    cwd=self.root, capture_output=True, text=True)
            self.assertEqual(result.returncode, expected, result.stdout + result.stderr)
            if expected:
                self.assertIn('adds no documented value domain', result.stdout)

    def test_empty_diff_passes(self):
        result = self.run_gate(BASE_DOC)
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)

    def test_missing_diff_flag_fails(self):
        result = self.run_gate(BASE_DOC + '\n' + BAD_BULLET, pass_diff=False)
        self.assertEqual(result.returncode, 2, result.stdout + result.stderr)
        self.assertIn('--diff', result.stderr)


if __name__ == '__main__':
    unittest.main()
