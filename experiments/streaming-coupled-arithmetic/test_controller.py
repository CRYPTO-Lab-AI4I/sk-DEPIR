"""Keep the shared paired runner, explicit policies and existing budget intact."""
from pathlib import Path
import re
import copy
import json
import runpy
import unittest

S = runpy.run_path(str(Path(__file__).with_name('run.py')))

class ControllerTests(unittest.TestCase):
    def test_selectors_and_budget(self):
        actual = S['COMMON']['workload'].__globals__
        S['COMMON']['CHECK'](actual['QUICK'], actual['ORDINARY'], S['NUMERICAL'])
        self.assertIn('ArithmeticBackends', actual['QUICK'])
        for selector in (actual['QUICK'], actual['ORDINARY']):
            for name in ('TestStreamingCompleteForecastGrid', 'TestStreamingCoupledS17Profile',
                         'TestStreamingVectorGeometryProfile', S['NUMERICAL']):
                self.assertFalse(re.search(selector, name), name)
        budget = S['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((budget['GPUs'], budget['cpus'], budget['host_GiB'],
                          budget['rss_GiB'], budget['cache_GiB']), (1, 4, 16, 12, 2))
        self.assertEqual(actual['NUMERICAL_SECONDS'], 450)
        modes = S['PAIRED'].__globals__['VARIANTS']
        self.assertEqual(modes[0][1], modes[1][1])
        for mode, expected in (('baseline', 'portable'), ('candidate', 'clmul')):
            env = S['mode_environment'](mode)
            self.assertEqual(env['PIR_COUPLED_CPU_ARITHMETIC'], expected)
            self.assertEqual(env['PIR_VECTOR_CPU_ARITHMETIC'], expected)

    def test_existing_shape_and_policy_mismatches(self):
        # Reuse saved predecessor shapes to test the verifier without numerical work.
        path = Path(__file__).resolve().parents[1] / 'streaming-field-clmul/runs/clmul-01/cases.json'
        rows = json.loads(path.read_text())
        for i, row in enumerate(rows):
            row['cpu_arithmetic'] = 'portable' if i < 8 else 'clmul'
        self.assertEqual(len(S['summarize'](rows)), 8)
        changed = copy.deepcopy(rows)
        changed[8]['cpu_arithmetic'] = 'portable'
        with self.assertRaises(AssertionError):
            S['verify'](changed)
        changed = copy.deepcopy(rows)
        changed[8]['coefficient_sha256'] = '0' * 64
        with self.assertRaises(AssertionError):
            S['verify'](changed)

if __name__ == '__main__':
    unittest.main()
