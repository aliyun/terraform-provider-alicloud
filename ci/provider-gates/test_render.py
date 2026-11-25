import os
from pathlib import Path
import subprocess
import tempfile
import unittest

from render import use_checker


class CheckerRestoreTest(unittest.TestCase):
    def test_restore_removes_candidate_only_rule_and_preserves_provider_change(self):
        with tempfile.TemporaryDirectory() as temp:
            repo = Path(temp)
            rules = repo / 'scripts/document'
            rules.mkdir(parents=True)
            original = rules / 'original'
            original.write_text('target')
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
            provider.write_text('candidate')
            head = commit()
            step = use_checker('Content', {})[-1]
            subprocess.run(['bash', '-c', step['run']], cwd=repo, check=True,
                           env=dict(os.environ, CODE_HEAD=head, CHECKER_SHA=target))
            self.assertFalse(extra.exists())
            self.assertEqual(original.read_text(), 'target')
            self.assertEqual(provider.read_text(), 'candidate')
            self.assertEqual(git('rev-parse', 'HEAD'), head)
