"""Guard profile admission and self-contained test selection."""
from pathlib import Path
import re
import runpy
import unittest
HERE=Path(__file__).resolve().parent
S=runpy.run_path(str(HERE/'run.py'))
class ControllerTests(unittest.TestCase):
    def test_budget_and_selectors(self):
        b=S['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((b['GPUs'],b['cpus'],b['host_GiB'],b['rss_GiB'],b['cache_GiB']),(1,4,16,12,2))
        self.assertEqual(S['COMMON']['workload'].__globals__['NUMERICAL_SECONDS'],900)
        S['RESIDENT']['CHECK'](S['QUICK'],S['ORDINARY'],S['NUMERICAL'])
        for selector in (S['QUICK'],S['ORDINARY']):
            for name in ('TestStreamingRuntimeSavedSelection','TestStreamingRuntimeMeasuredAnchors','TestStreamingRuntimeHistoricalAnchors',S['NUMERICAL'],'TestStreamingRangeModelReplay'):
                self.assertFalse(re.search(selector,name),name)
            for name in ('TestStreamingRangeConfiguration','TestStreamingRangeTrafficLarge'):
                self.assertTrue(re.search(selector,name),name)
if __name__=='__main__':unittest.main()
