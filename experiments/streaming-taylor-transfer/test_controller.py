"""Check explicit metadata selection and exclusion of full numerical profiles."""
import json
from pathlib import Path
import re
import runpy
import unittest

HERE = Path(__file__).resolve().parent
S = runpy.run_path(str(HERE / 'run.py'))

class ControllerTests(unittest.TestCase):
    def test_plans_and_selectors(self):
        S['COMMON']['CHECK'](S['QUICK'], S['ORDINARY'], S['NUMERICAL'])
        for selector in (S['QUICK'], S['ORDINARY']):
            for name in ('TestStreamingCompleteForecastGrid', 'TestStreamingCoupledS17Profile',
                         'TestStreamingArithmeticProfile', 'TestStreamingVectorGeometryProfile', S['NUMERICAL']):
                self.assertFalse(re.search(selector, name), name)
        raw = json.loads((HERE.parents[1] / S['SOURCE_PLANS']).read_text())
        plans = S['select_plans'](raw)
        self.assertEqual(len(plans), 4)
        with self.assertRaises(AssertionError):
            S['select_plans']([])
        budget = S['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((budget['GPUs'], budget['cpus'], budget['host_GiB'], budget['rss_GiB']), (1, 4, 16, 12))
        self.assertEqual(S['COMMON']['workload'].__globals__['NUMERICAL_SECONDS'], 120)

if __name__ == '__main__':
    unittest.main()
