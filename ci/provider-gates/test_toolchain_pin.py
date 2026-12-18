"""Keep every gate on the provider's own Go toolchain.

`.go-version` is the single source of truth. `go.mod` repeats it, and every
`setup-env` step that installs Go repeats it until setup-env grows a
`go-version-file` input.

A drift here is silent. `GOTOOLCHAIN=auto` downloads whatever version `go.mod`
demands, so the gate still passes while the declared toolchain stays behind and
every job pays for one extra toolchain fetch before it can compile anything.
"""
from pathlib import Path
import re
import unittest

import yaml

ROOT = Path(__file__).resolve().parents[2]
SOURCES = sorted((ROOT / '.aoneci').glob('*.yml'))
# Five templates are rendered from the sources above; provider-integration.yaml
# is maintained by hand, so both need the check.
TEMPLATES = sorted((ROOT / 'ci/templates').glob('provider-*.yaml'))
# A floor rather than an exact count: it fails when the scan stops seeing gates
# at all, without turning every new Go gate into an edit here.
MIN_DECLARATIONS = 10


def expected_version():
    return (ROOT / '.go-version').read_text().strip()


def go_declarations(path):
    """Yield (job, value) for each setup-env step that installs Go."""
    pipeline = yaml.safe_load(path.read_text())
    for job, definition in (pipeline.get('jobs') or {}).items():
        for step in (definition or {}).get('steps') or ():
            if step.get('uses') != 'setup-env':
                continue
            value = (step.get('inputs') or {}).get('go-version')
            if value is not None:
                yield job, str(value)


def go_mod_directive():
    match = re.search(r'^go\s+(\S+)$', (ROOT / 'go.mod').read_text(), re.MULTILINE)
    return match.group(1) if match else None


class ToolchainPinTest(unittest.TestCase):
    def assert_pinned(self, paths):
        version = expected_version()
        counted = 0
        for path in paths:
            for job, value in go_declarations(path):
                counted += 1
                self.assertEqual(value, version, '%s: job %s installs Go %s'
                                 % (path.relative_to(ROOT), job, value))
        self.assertGreaterEqual(counted, MIN_DECLARATIONS)

    def test_aoneci_gates_install_the_provider_toolchain(self):
        self.assert_pinned(SOURCES)

    def test_rendered_and_hand_maintained_templates_agree(self):
        self.assert_pinned(TEMPLATES)

    def test_go_mod_repeats_the_pinned_toolchain(self):
        self.assertEqual(go_mod_directive(), expected_version())


if __name__ == '__main__':
    unittest.main()
