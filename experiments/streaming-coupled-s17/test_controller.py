"""Check admission and exclusion of every opt-in profile/replay."""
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
  S['COMMON']['CHECK'](S['OLD']['QUICK'],S['OLD']['ORDINARY'],S['NUMERICAL'])
  for selector in(S['OLD']['QUICK'],S['OLD']['ORDINARY']):
   for name in('TestStreamingCompleteForecastGrid','TestStreamingCoupledMemoryProfile',S['NUMERICAL'],'TestStreamingRuntimeHistoricalAnchors'):
    self.assertFalse(re.search(selector,name),name)
  self.assertEqual(len(S['CHOICES'])*2+len(S['ORDER'])*4,44)
  self.assertIn(('serialized',50),S['CHOICES'])
if __name__=='__main__':unittest.main()
