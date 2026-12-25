"""Exercise the scope step and its job conditions against real Git diffs."""
import os
from pathlib import Path
import subprocess
import tempfile
import unittest

import yaml


ROOT = Path(__file__).resolve().parents[2]
JOBS = yaml.safe_load((ROOT / 'ci/templates/provider-integration.yaml').read_text())['jobs']
STEP = next(step['run'] for step in JOBS['CheckScope']['steps'] if step.get('id') == 'scope')


class IntegrationScopeTest(unittest.TestCase):
    def test_job_conditions(self):
        for job, output in [('CandidateCheckerRegression', 'checker_changed'),
                            ('IntegrationTest', 'acctest'), ('DocsExampleTest', 'examples')]:
            self.assertEqual(JOBS['CheckScope']['outputs'][output], '${{ steps.scope.outputs.' + output + ' }}')
            self.assertIn("jobs.CheckScope.outputs." + output + " == 'yes'", JOBS[job]['when'])

    def test_scope(self):
        checker = 'scripts/ci/acctest_verdict.py'
        regression = 'scripts/ci/test_acube_integration.py'
        resource = 'alicloud/service/mongodb/resource_instance.go'
        doc = 'website/docs/r/demo.html.markdown'
        data = 'website/docs/d/demos.html.markdown'
        guide = 'website/docs/guides/demo.html.md'
        page = 'Available since v2.8.0.\n\n```hcl\nresource "alicloud_demo" "one" {}\n```\n'
        prose = page.replace('2.8.0', '2.9.0')
        hcl = page.replace('"one"', '"two"')
        before = {doc: page, data: page, guide: 'Introduction\n'}
        for script in ('scripts/ci/aone-range.py', 'scripts/ci/doc_examples.py'):
            before[script] = (ROOT / script).read_text()
        for name, files, expected in [
            ('verdict-only MR', {checker: 'x', regression: 'x'}, ('yes', 'no', 'no')),
            ('verdict-only push', {checker: 'x'}, ('yes', 'no', 'no')),
            ('mixed provider and checker', {resource: 'x', checker: 'x'}, ('yes', 'yes', 'yes')),
            ('provider', {resource: 'x'}, ('no', 'yes', 'yes')),
            ('example fixture', {'nested/input.tf': 'x'}, ('no', 'no', 'yes')),
            ('new document', {'website/docs/r/new.html.markdown': 'x'}, ('no', 'no', 'yes')),
            ('deleted document', {doc: None}, ('no', 'no', 'yes')),
            ('prose MR', {doc: prose, data: prose}, ('no', 'no', 'no')),
            ('prose push', {doc: prose}, ('no', 'no', 'no')),
            ('plain guide', {guide: 'Updated introduction\n'}, ('no', 'no', 'no')),
            ('added HCL', {guide: page}, ('no', 'no', 'yes')),
            ('prose and HCL', {data: prose, doc: hcl}, ('no', 'no', 'yes')),
            ('removed HCL', {doc: 'No examples\n'}, ('no', 'no', 'yes')),
            ('malformed fence', {doc: page + '```tf\n'}, ('no', 'no', 'yes')),
            ('linked input', {doc: page + '[example](demo.tf)\n'}, ('no', 'no', 'yes')),
            ('manifest', {doc: prose, 'ci/assets/document-examples/r/demo.json': '{}'}, ('no', 'no', 'yes')),
            ('service input', {doc: prose, 'ci/assets/open-service/demo.json': '{}'}, ('no', 'no', 'yes')),
            ('fixture', {doc: prose, 'nested/input.hcl': 'x'}, ('no', 'no', 'yes')),
            ('implementation', {doc: prose, resource: 'x'}, ('no', 'yes', 'yes')),
            ('pinned checker', {doc: hcl, 'scripts/ci/doc_examples.py': 'print("prose-only")'}, ('yes', 'no', 'yes')),
            ('release return', {resource: 'x', checker: 'x'}, ('no', 'no', 'no')),
        ]:
            with self.subTest(name=name), tempfile.TemporaryDirectory() as tmp:
                repo = Path(tmp)

                def git(*args):
                    return subprocess.check_output(['git', '-c', 'user.name=CI', '-c',
                        'user.email=ci@example.org', '-c', 'commit.gpgsign=false', *args],
                        cwd=repo, text=True).strip()

                git('init', '-q')
                for path, content in before.items():
                    target = repo / path
                    target.parent.mkdir(parents=True, exist_ok=True)
                    target.write_text(content)
                git('add', '.')
                git('commit', '-qm', 'base')
                base = git('rev-parse', 'HEAD')
                for path, content in files.items():
                    target = repo / path
                    target.parent.mkdir(parents=True, exist_ok=True)
                    if content is None:
                        target.unlink()
                    else:
                        target.write_text(content)
                git('add', '.')
                git('commit', '-qm', 'head')
                outputs = repo / '.git/outputs'
                outputs.mkdir()
                env = dict(os.environ, VERIFIED_RELEASE_RETURN='yes' if name == 'release return' else 'no',
                           CODE_MR_ID='' if name.endswith('push') else '1', CODE_MR_BASE=base,
                           CODE_PUSH_BEFORE=base, CODE_HEAD=git('rev-parse', 'HEAD'),
                           CHECKER_SHA=base, AONE_CI_OUTPUTS=str(outputs))
                subprocess.run(['bash', '-c', STEP], cwd=repo, env=env, check=True)
                self.assertEqual(tuple((outputs / key).read_text()
                                       for key in ('checker_changed', 'acctest', 'examples')), expected)
