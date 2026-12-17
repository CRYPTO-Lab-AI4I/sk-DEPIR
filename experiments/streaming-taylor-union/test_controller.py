"""Keep the explicit new fixture bounded and exclude historical full profiles."""
from pathlib import Path
import re
import runpy
import unittest

S = runpy.run_path(str(Path(__file__).with_name('run.py')))

class ControllerTests(unittest.TestCase):
    def test_selectors_and_budget(self):
        S['COMMON']['CHECK'](S['QUICK'], S['ORDINARY'], S['NUMERICAL'])
        for selector in (S['QUICK'], S['ORDINARY']):
            for name in ('TestStreamingCompleteForecastGrid', 'TestStreamingArithmeticProfile',
                         'TestStreamingTaylorTransferAudit', S['NUMERICAL']):
                self.assertFalse(re.search(selector, name), name)
        self.assertTrue(re.search(S['QUICK'], 'TestStreamingTaylorUnionGPU'))
        budget = S['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((budget['GPUs'], budget['cpus'], budget['host_GiB'], budget['rss_GiB']), (1, 4, 16, 12))
        self.assertEqual(S['COMMON']['workload'].__globals__['NUMERICAL_SECONDS'], 450)
        with self.assertRaises(AssertionError):
            S['verify']([])

if __name__ == '__main__':
    unittest.main()
