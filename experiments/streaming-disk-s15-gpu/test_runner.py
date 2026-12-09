from pathlib import Path
import runpy
import unittest

HERE = Path(__file__).resolve().parent

class RunnerTests(unittest.TestCase):
    def test_complete_run_budget_and_layout(self):
        study = runpy.run_path(str(HERE / 'run.py'))
        c = study['CONFIG']; cli = study['CLI']
        b = cli['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((b['GPUs'], b['cache_GiB'], b['rss_GiB']), (1, 12, 12))
        self.assertEqual((c['cli_seconds'], b['worker_seconds'], b['controller_seconds'], b['scheduler_seconds']), (3600, 3600, 4500, 5400))
        self.assertTrue(c['borrow_code']); self.assertEqual(c['fixture_checks'], '^TestStreamingSeededPacking$')
        self.assertNotIn('reference_results', c)
        self.assertEqual(c['oracle_name'], 'word-packed.bin')
        cases = cli['case_schedule'](); self.assertEqual(len(cases), 1)
        s, backend, _ = cases[0]; self.assertEqual(backend, 'cuda')
        self.assertEqual((1 << s['bucket_bits']) * s['bucket_bytes'], 1 << 30)
        self.assertEqual((3*c['s']-s['bucket_bits']+7)//8, 5)
        self.assertEqual(c['n']//(s['bucket_bytes']//8), 32768)
        self.assertEqual(c['host_limit'], 2 << 30)
        # All new payloads, including benchmark oracle, fit without deleting caches.
        owned_peak = 5*c['n'] + c['n']*c['s']//8 + (c['k']*c['s']+7)//8
        self.assertLess(owned_peak + (512 << 20), b['cache_GiB'] << 30)

if __name__ == '__main__':
    unittest.main()
