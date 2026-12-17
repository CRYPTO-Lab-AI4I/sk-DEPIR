"""Prevent accidental saved-data replay or oversized benchmark selection."""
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
        S['COMMON']['CHECK'](S['QUICK'],S['ORDINARY'],S['NUMERICAL'])
        for selector in(S['QUICK'],S['ORDINARY']):
            for name in('TestStreamingCompleteForecastGrid','TestStreamingRuntimeSavedSelection','TestStreamingRuntimeHistoricalAnchors',S['NUMERICAL']):self.assertFalse(re.search(selector,name),name)
        self.assertTrue(re.search(S['QUICK'],'TestStreamingCoupledFixtureReference'))
        self.assertTrue(re.search(S['QUICK'],'TestStreamingCoupledGPUReference'))
        self.assertFalse(re.search(S['ORDINARY'],'TestStreamingCoupledFixtureReference'))
        self.assertEqual(len(S['CHOICES'])*2*2,32)
if __name__=='__main__':unittest.main()
