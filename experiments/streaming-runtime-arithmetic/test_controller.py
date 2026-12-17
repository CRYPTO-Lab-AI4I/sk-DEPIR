"""Keep admission and test selection bounded for both compiled variants."""
from pathlib import Path
import re
import runpy
import unittest
S=runpy.run_path(str(Path(__file__).with_name('run.py')))
class ControllerTests(unittest.TestCase):
 def test_budget_and_selectors(self):
  b=S['BASE']['main'].__globals__['BUDGET']
  self.assertEqual(S['paired'].__globals__['COMMON']['workload'].__globals__['LABEL'],'vector-geometry')
  modes=S['paired'].__globals__['VARIANTS']
  self.assertIn('-DLIFTRS_FIELD_SHORTCUTS=0',modes[0][1])
  self.assertIn('-DLIFTRS_FIELD_SHORTCUTS=0',modes[1][1])
  self.assertIn('-DLIFTRS_PRODUCT_BITS=4',modes[0][1])
  self.assertIn('-DLIFTRS_PRODUCT_BITS=4',modes[1][1])
  self.assertIn('-DLIFTRS_FIELD_CLMUL=0',modes[0][1])
  self.assertIn('-DLIFTRS_FIELD_CLMUL=0',modes[1][1])
  self.assertEqual(S['paired'].__globals__['MODE_ENV']('baseline')['PIR_VECTOR_CPU_ARITHMETIC'],'portable')
  self.assertEqual(S['paired'].__globals__['MODE_ENV']('candidate')['PIR_VECTOR_CPU_ARITHMETIC'],'clmul')
  actual=S['paired'].__globals__['COMMON']['workload'].__globals__
  S['OLD']['COMMON']['CHECK'](actual['QUICK'],actual['ORDINARY'],actual['NUMERICAL'])
  self.assertIn('ArithmeticBackends',S['paired'].__globals__['COMMON']['workload'].__globals__['QUICK'])
  self.assertEqual((b['GPUs'],b['cpus'],b['host_GiB'],b['rss_GiB'],b['cache_GiB']),(1,4,16,12,2))
  S['OLD']['COMMON']['CHECK'](S['OLD']['OLD']['QUICK'],S['OLD']['OLD']['ORDINARY'],'TestStreamingVectorGeometryProfile')
  for selector in(S['OLD']['OLD']['QUICK'],S['OLD']['OLD']['ORDINARY']):
   for name in('TestStreamingCompleteForecastGrid','TestStreamingCoupledS17Profile','TestStreamingArithmeticProfile','TestStreamingVectorGeometryProfile'):
    self.assertFalse(re.search(selector,name),name)
if __name__=='__main__':unittest.main()
