from pathlib import Path
import runpy
import unittest

HERE = Path(__file__).resolve().parent

class ControllerTests(unittest.TestCase):
    def test_admission_source_and_library_routes(self):
        study=runpy.run_path(str(HERE / 'run.py'))
        c=study['CONFIG'];cli=study['CLI'];b=cli['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((b['GPUs'],b['cpus'],b['host_GiB'],b['rss_GiB'],b['cache_GiB']),(1,4,16,12,12))
        self.assertEqual((c['cli_seconds'],b['worker_seconds'],b['controller_seconds'],b['scheduler_seconds']),(3600,3600,4500,5400))
        self.assertEqual(c['host_limit'],2<<30);self.assertTrue(c['borrow_code'])
        self.assertIsNone(c['fixture_checks']);self.assertIsNone(c['oracle_name'])
        self.assertEqual(c['reference_job_id'],'94536')
        self.assertEqual(study['BASELINE'],'5f9edf46040885915c51eaace53d6f314084e2c0')
        cases=cli['case_schedule']()
        self.assertEqual([(b,label,s['cuda_library'])for s,b,label in cases],[('cuda','old-cuda','baseline-cuda.so'),('cuda','target-cuda','libliftrs-cuda.so')])
        self.assertEqual(cli['case_cuda_library'](Path('/tmp/owned'),cases[0][0]),Path('/tmp/owned/baseline-cuda.so'))
        with self.assertRaises(AssertionError):cli['case_cuda_library'](Path('/tmp/owned'),dict(cuda_library='../escape.so'))
        a,d=cases[0][0],cases[1][0]
        for key in ('disk_mode','record_packing','field_packing','bucket_bits','bucket_bytes','tag_bytes','fuse_levels','prefix_fuse_levels','tile_bytes','transpose_edge'):
            self.assertEqual(a[key],d[key])
        peak=5*(1<<30)+2*c['n']*15//8+(c['k']*15+7)//8
        self.assertLess(peak+(512<<20),b['cache_GiB']<<30)

if __name__=='__main__':unittest.main()
