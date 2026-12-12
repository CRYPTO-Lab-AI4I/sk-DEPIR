"""Existing resource envelope and explicit per-recipe GPU-block selection."""
from pathlib import Path
import runpy
import unittest

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
STUDY=runpy.run_path(str(HERE/'run.py'))

class ControllerTests(unittest.TestCase):
 def test_parameters_and_budget(self):
  c,cli=STUDY['CONFIG'],STUDY['CLI']
  self.assertEqual((c['s'],c['k'],c['n']),(10,146641,1048576))
  self.assertEqual([(b,label,s['gpu_blocks']) for s,b,label in cli['case_schedule']()], [('cuda','cpu-blocks-cuda',False),('cuda','gpu-blocks-cuda',True)])
  self.assertEqual(cli['workload'].__globals__['CONFIG'],c)
  b=cli['BASE']['main'].__globals__['BUDGET']
  self.assertEqual((b['GPUs'],b['cpus'],b['host_GiB'],b['rss_GiB'],b['cache_GiB'],b['scratch_GiB']),(1,4,16,12,2,4))
  self.assertEqual((b['worker_seconds'],b['controller_seconds'],b['scheduler_seconds']),(600,1200,1800))
  self.assertLess(2*16*c['n']+3*c['n']*4+(256<<20),2<<30)
  self.assertIn('PublicGPUBlocks',c['fixture_checks'])
  self.assertEqual(cli['BASE']['main'].__globals__['HERE'],HERE)

if __name__=='__main__':unittest.main()
