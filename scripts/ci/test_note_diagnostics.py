"""Renderer tests for markdown-lint's finding output."""

import contextlib
import importlib.util
import io
import json
from pathlib import Path
import subprocess
import unittest
from unittest import mock


def load_renderer():
    spec = importlib.util.spec_from_file_location('markdown_lint', Path(__file__).with_name('markdown-lint.py'))
    renderer = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(renderer)
    return renderer


class NoteDiagnosticsTest(unittest.TestCase):
    def test_renderer_preserves_lines_warnings_and_failure_status(self):
        renderer = load_renderer()
        report = json.dumps([dict(fileName='example.md', lineNumber=4,
                                  ruleNames=['MD007'], ruleDescription='NOTE',
                                  errorDetail='before\n|\n|  after')], indent=2)
        output, warnings = io.StringIO(), io.StringIO()
        with mock.patch.object(renderer.subprocess, 'run', return_value=subprocess.CompletedProcess(
                [], 1, '', 'npm warn EBADENGINE\n' + report)), \
                contextlib.redirect_stdout(output), contextlib.redirect_stderr(warnings):
            self.assertEqual(renderer.main(), 1)
        self.assertIn('example.md:4 [MD007] NOTE', output.getvalue())
        self.assertIn('before\n|\n|  after', output.getvalue())
        self.assertIn('Documentation Markdown check failed: 1 finding(s).', output.getvalue())
        self.assertIn('npm warn EBADENGINE', warnings.getvalue())

    def test_note_attachment_is_no_longer_a_markdownlint_rule(self):
        renderer = load_renderer()
        report = json.dumps([], indent=2)
        with mock.patch.object(renderer.subprocess, 'run', return_value=subprocess.CompletedProcess(
                [], 0, '', report)) as run, \
                contextlib.redirect_stdout(io.StringIO()):
            self.assertEqual(renderer.main(), 0)
        command = run.call_args.args[0]
        self.assertNotIn('--rules', command)
        self.assertNotIn('note-attachment.js', ' '.join(command))

    def test_tool_error_without_json_is_preserved(self):
        renderer = load_renderer()
        output, warnings = io.StringIO(), io.StringIO()
        with mock.patch.object(renderer.subprocess, 'run', return_value=subprocess.CompletedProcess(
                [], 2, '', 'npm ERR! missing package')), \
                contextlib.redirect_stdout(output), contextlib.redirect_stderr(warnings):
            self.assertEqual(renderer.main(), 2)
        self.assertIn('npm ERR! missing package', warnings.getvalue())


if __name__ == '__main__':
    unittest.main()
