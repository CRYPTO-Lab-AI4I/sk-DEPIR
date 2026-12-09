from pathlib import Path
import runpy
import unittest

HERE=Path(__file__).resolve().parent

class RunnerTests(unittest.TestCase):
    def test_existing_budget_and_borrowed_sources(self):
        study=runpy.run_path(str(HERE/'run.py'));cli=study['CLI'];c=study['CONFIG'];b=cli['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((b['GPUs'],b['cpus'],b['host_GiB'],b['cache_GiB'],b['scratch_GiB']),(1,4,16,2,4))
        self.assertEqual((c['cli_seconds'],b['worker_seconds'],b['controller_seconds'],b['scheduler_seconds']),(600,600,1200,1800))
        cases=cli['case_schedule']();self.assertEqual(len(cases),1);s,backend,_=cases[0]
        self.assertEqual(backend,'cuda');self.assertTrue(c['borrow_code'])
        self.assertEqual((s['bucket_bits'],s['bucket_bytes'],s['tag_bytes']),(12,65536,4<<20))
        self.assertEqual((c['s'],c['k'],c['n']),(14,50976325,268435456))

if __name__=='__main__':unittest.main()
