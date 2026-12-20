"""Regression families for script_catalog: script kind, dotted attribute paths and local ordering do not bleed between TOML tables."""
import unittest
from script_catalog import resolve


def reference_cases():
    for name in ('run','build','preview'):
        for owner in ('Cli','Main'):
            lines = ['[project.scripts]','zz = "std:run"', f'{name} = "paper.api:{owner}.start"',
                     '[project.gui-scripts]',f'{name} = "visual:Window.show"']
            want = [['console',name,'paper.api',owner+'.start'],['console','zz','std','run'],['gui',name,'visual','Window.show']]
            yield name+'/'+owner,{'text':chr(10).join(lines)},want


class ConstructedInputs(unittest.TestCase):
    def test_domain_law(self):
        for label, request, expected in reference_cases():
            with self.subTest(case=label):
                self.assertEqual(resolve(request), expected)


if __name__ == '__main__':
    unittest.main()
