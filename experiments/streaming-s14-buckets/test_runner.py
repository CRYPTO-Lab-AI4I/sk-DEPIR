from pathlib import Path
import runpy
import unittest

HERE=Path(__file__).resolve().parent

class RunnerTests(unittest.TestCase):
    def test_fixed_memory_and_slots(self):
        study=runpy.run_path(str(HERE/'run.py'));cli=study['CLI'];c=study['CONFIG'];b=cli['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((b['GPUs'],b['cache_GiB'],b['controller_seconds'],b['scheduler_seconds']),(1,2,1200,1800))
        self.assertEqual(c['cli_seconds'],600);self.assertIsNone(c['fixture_checks']);self.assertIsNone(c['oracle_name']);self.assertEqual(c['reference_job_id'],'94483')
        cases=cli['case_schedule']();self.assertEqual(len(cases),1);s,backend,_=cases[0];self.assertEqual(backend,'cuda')
        self.assertEqual((1<<s['bucket_bits'])*s['bucket_bytes'],256<<20)
        self.assertEqual((3*c['s']-s['bucket_bits']+7)//8,4)
        self.assertEqual(c['n']//(s['bucket_bytes']//8),8192)

if __name__=='__main__':unittest.main()
