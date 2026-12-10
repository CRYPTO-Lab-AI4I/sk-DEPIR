"""Offline resource and backend-routing regression; allocates no work/GPU."""
from pathlib import Path
import runpy
import unittest

HERE = Path(__file__).resolve().parent

class ControllerTests(unittest.TestCase):
    def test_cpu_only_budget_and_reference(self):
        study = runpy.run_path(str(HERE / 'run.py'))
        cli, config = study['CLI'], study['CONFIG']
        budget = cli['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((budget['GPUs'], budget['cpus'], budget['host_GiB'], budget['rss_GiB'], budget['cache_GiB']), (0, 4, 16, 12, 12))
        self.assertEqual((config['cli_seconds'], budget['worker_seconds'], budget['controller_seconds'], budget['scheduler_seconds']), (10800, 10800, 14400, 18000))
        cases = cli['case_schedule']()
        self.assertEqual([(backend, label) for _, backend, label in cases], [('cpu', 'disk-cpu')])
        self.assertNotIn('cuda_library', cases[0][0])
        self.assertEqual(config['reference_job_id'], '94536')
        self.assertIsNone(config['fixture_checks']); self.assertIsNone(config['oracle_name'])
        self.assertTrue(config['borrow_code']); self.assertEqual(config['host_limit'], 2<<30)
        peak = 5*(1<<30) + config['n']*15//8 + (config['k']*15+7)//8
        self.assertLess(peak + (512<<20), budget['cache_GiB']<<30)
        wrapper = (HERE / 'run.sbatch').read_text()
        self.assertNotIn('--gres', wrapper); self.assertNotIn('toolkit', wrapper)
        self.assertIn('--time=05:00:00', wrapper)

if __name__ == '__main__':
    unittest.main()
