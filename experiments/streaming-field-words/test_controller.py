from pathlib import Path
import runpy
import unittest

HERE = Path(__file__).resolve().parent

class ControllerTests(unittest.TestCase):
    def test_paired_source_and_checks(self):
        study = runpy.run_path(str(HERE / 'run.py'))
        b = study['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((b['GPUs'], b['cpus'], b['cache_GiB'], b['host_GiB']), (1,4,2,16))
        self.assertEqual(study['workload'].__globals__['BASELINE'], study['BASELINE'])
        self.assertEqual(study['BASELINE'], '549e57272cee2025af5a199a89e90df0e867208e')
        self.assertIn('FieldWordsIO', study['workload'].__globals__['CHECKS'])
        self.assertIn('FieldWordsIO', study['workload'].__globals__['ORDINARY_CHECKS'])
        self.assertEqual(study['BASE']['main'].__globals__['HERE'], HERE)
        self.assertLess(2*8*(1<<22)*(4+8+8)+(256<<20), 2<<30)

if __name__ == '__main__':
    unittest.main()
