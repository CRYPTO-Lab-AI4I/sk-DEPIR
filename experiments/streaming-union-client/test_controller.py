"""Preserve budget and exact option separation in the paired file-backed suite."""
import copy
import json
from pathlib import Path
import re
import runpy
import unittest

HERE = Path(__file__).resolve().parent
S = runpy.run_path(str(HERE / 'run.py'))

class ControllerTests(unittest.TestCase):
    def test_selectors_modes_and_budget(self):
        S['COMMON']['CHECK'](S['quick'], S['ordinary'], S['NUMERICAL'])
        self.assertTrue(re.search(S['quick'], 'TestStreamingTaylorSnapshotCPU'))
        self.assertTrue(re.search(S['quick'], 'TestStreamingTaylorSnapshotGPU'))
        for selector in (S['quick'], S['ordinary']):
            for name in ('TestStreamingCompleteForecastGrid', 'TestStreamingTaylorUnionProfile',
                         'TestStreamingTaylorTransferAudit', S['NUMERICAL']):
                self.assertFalse(re.search(selector, name), name)
        for mode, snapshot in (('baseline', 'packed'), ('candidate', 'union')):
            env = S['mode_environment'](mode)
            self.assertEqual(env['PIR_COUPLED_CPU_ARITHMETIC'], 'clmul')
            self.assertEqual(env['PIR_COUPLED_TAYLOR_SNAPSHOT'], snapshot)
        modes = S['PAIRED'].__globals__['VARIANTS']
        self.assertEqual(modes[0][1], modes[1][1])
        budget = S['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((budget['GPUs'], budget['cpus'], budget['host_GiB'], budget['rss_GiB']), (1, 4, 16, 12))

    def test_verifier_rejects_mixed_policies(self):
        path = HERE.parents[1] / 'experiments/streaming-coupled-arithmetic/runs/coupled-01/cases.json'
        rows = json.loads(path.read_text())
        for i, row in enumerate(rows):
            row['cpu_arithmetic'] = 'clmul'
            row['taylor_snapshot'] = 'packed' if i < 8 else 'union'
        self.assertEqual(len(S['summarize'](rows)), 8)
        bad = copy.deepcopy(rows)
        bad[8]['taylor_snapshot'] = 'packed'
        with self.assertRaises(AssertionError):
            S['verify'](bad)

if __name__ == '__main__':
    unittest.main()
