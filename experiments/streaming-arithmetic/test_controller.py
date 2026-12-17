"""Keep admission and test selection bounded for both compiled variants."""
from pathlib import Path
import re
import runpy
import unittest
S=runpy.run_path(str(Path(__file__).with_name('run.py')))
class ControllerTests(unittest.TestCase):
 def test_budget_and_selectors(self):
  b=S['BASE']['main'].__globals__['BUDGET']
  self.assertEqual((b['GPUs'],b['cpus'],b['host_GiB'],b['rss_GiB'],b['cache_GiB']),(1,4,16,12,2))
  S['COMMON']['CHECK'](S['OLD']['QUICK'],S['OLD']['ORDINARY'],S['NUMERICAL'])
  for selector in(S['OLD']['QUICK'],S['OLD']['ORDINARY']):
   for name in('TestStreamingCompleteForecastGrid','TestStreamingCoupledS17Profile',S['NUMERICAL']):
    self.assertFalse(re.search(selector,name),name)
if __name__=='__main__':unittest.main()
