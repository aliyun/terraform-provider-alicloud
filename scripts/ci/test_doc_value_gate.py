import unittest

from doc_value_gate import violations

DOC = '''## Argument Reference

The following arguments are supported:

* `status` - (Optional, String) The status of the instance.

* `instance_name` - (Optional, String) The name of the instance.

## Attributes Reference
'''

DIFF_HEAD = '+++ b/website/docs/r/page.html.markdown\n'


class DocValueGateTest(unittest.TestCase):
    def problems(self, added, doc=DOC):
        return violations(DIFF_HEAD + added, read=lambda path: doc)

    def test_missing_values_fails(self):
        got = self.problems('+* `status` - (Optional, String) The status of the instance.\n')
        self.assertEqual(1, len(got))
        self.assertEqual('status', got[0][1])

    def test_values_pass(self):
        doc = DOC.replace('The status of the instance.',
                          'The status of the instance. Valid values: `Running`, `Stopped`.')
        self.assertEqual([], self.problems(
            '+* `status` - (Optional, String) The status of the instance.\n', doc))

    def test_bullet_values_pass(self):
        doc = DOC.replace('The status of the instance.',
                          'The status of the instance. Valid values:\n  - `Running`: running.\n')
        self.assertEqual([], self.problems(
            '+* `status` - (Optional, String) The status of the instance.\n', doc))

    def test_default_pass(self):
        doc = DOC.replace('The status of the instance.',
                          'The status of the instance. Default to `Stopped`.')
        self.assertEqual([], self.problems(
            '+* `status` - (Optional, String) The status of the instance.\n', doc))

    def test_reference_pass(self):
        doc = DOC.replace('The status of the instance.',
                          'The status of the instance. For details, see '
                          '[Instance specifications](https://example.com).')
        self.assertEqual([], self.problems(
            '+* `status` - (Optional, String) The status of the instance.\n', doc))

    def test_self_evident_ignored(self):
        self.assertEqual([], self.problems(
            '+* `instance_name` - (Optional, String) The name of the instance.\n'))

    def test_structured_requires_detail(self):
        doc = DOC.replace('* `status` - (Optional, String) The status of the instance.',
                          '* `user_data` - (Optional, String) User data.')
        self.assertEqual(1, len(self.problems(
            '+* `user_data` - (Optional, String) User data.\n', doc)))

    def test_nested_block_ignored(self):
        doc = DOC.replace('* `status` - (Optional, String) The status of the instance.',
                          '### `nested`\n\n* `status` - (Optional, String) Nested status.')
        self.assertEqual([], self.problems(
            '+* `status` - (Optional, String) Nested status.\n', doc))

    def test_removed_or_context_lines_ignored(self):
        self.assertEqual([], self.problems(
            ' * `status` - (Optional, String) The status of the instance.\n'))

    def test_anchor_block_pointer_pass(self):
        doc = DOC.replace(
            '* `status` - (Optional, String) The status of the instance.',
            '* `content` - (Optional, Computed) Configuration Content '
            'See [`content`](#content) below.')
        self.assertEqual([], self.problems(
            '+* `content` - (Optional, Computed) Configuration Content '
            'See [`content`](#content) below.\n', doc))

    def test_empty_description_does_not_crash(self):
        doc = DOC.replace('* `status` - (Optional, String) The status of the instance.',
                          '* `config` - ')
        got = self.problems('+* `config` - \n', doc)
        self.assertEqual(1, len(got))
        self.assertEqual('config', got[0][1])
        self.assertEqual('', got[0][2])


if __name__ == '__main__':
    unittest.main()
