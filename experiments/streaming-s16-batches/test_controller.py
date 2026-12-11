"""Offline reuse, explicit batch selection and unchanged full-run resources."""
from pathlib import Path
import runpy
import unittest

HERE=Path(__file__).resolve().parent

class ControllerTests(unittest.TestCase):
    def test_exact_reviewed_limits_and_reuse(self):
        study=runpy.run_path(str(HERE/'run.py'))
        c,cli=study['CONFIG'],study['CLI']
        b=cli['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((b['GPUs'],b['cpus'],b['host_GiB'],b['rss_GiB'],b['cache_GiB']),(1,4,16,12,48))
        self.assertEqual((c['cli_seconds'],b['worker_seconds'],b['controller_seconds'],b['scheduler_seconds']),(14400,14400,18000,21600))
        self.assertIsNone(c['oracle_source']);self.assertIsNone(c['oracle_name']);self.assertIsNone(c['fixture_checks'])
        self.assertTrue(c['borrow_code']);self.assertEqual(c['reference_job_id'],'94747')
        cases=cli['case_schedule']()
        self.assertEqual([(backend,label) for _,backend,label in cases],[('cuda','small-cuda'),('cuda','large-cuda')])
        self.assertEqual([s['taylor_words'] for s,_,_ in cases],[1<<20,1<<24])
        for schedule,_,_ in cases:
            self.assertEqual((schedule['prefix_fuse_levels'],schedule['fuse_levels'],schedule['tile_bytes']),(9,8,64<<20))
        peak=20*(1<<30)+(c['k']*16+7)//8+2*c['n']*16//8
        self.assertLess(peak+(1<<30),b['cache_GiB']<<30)

if __name__=='__main__':unittest.main()
