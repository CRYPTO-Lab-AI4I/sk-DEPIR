"""Width grouping, historical curve compatibility and bounded storage controls."""
import json
from pathlib import Path
import runpy
import unittest
from unittest.mock import patch

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
STUDY = runpy.run_path(str(HERE / 'run.py'))


class ControllerTests(unittest.TestCase):
    def test_grouping(self):
        rows = [dict(point=p, s=s) for s in (16, 18) for p in range(4)]
        calls = []
        def check(group, *, s, dimension):
            self.assertEqual((dimension, len(group)), (24, 4))
            self.assertTrue(all(row['s'] == s for row in group))
            calls.append(s)
        with patch.dict(STUDY['RESIDENT'], verify_curve=check):
            self.assertIs(STUDY['verify'](rows), rows)
            self.assertEqual(calls, [16, 18])
            rows[4]['s'] = 16
            with self.assertRaises(AssertionError):
                STUDY['verify'](rows)

    def test_prior_curve_and_budget(self):
        old = json.loads((ROOT / 'experiments/streaming-resident-memory/runs/resident-01/cases.json').read_text())
        STUDY['RESIDENT']['verify'](old)
        budget = STUDY['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((budget['GPUs'], budget['cpus'], budget['host_GiB'], budget['rss_GiB'], budget['cache_GiB']), (1, 4, 16, 12, 2))
        self.assertLess((1056+256) << 20, budget['cache_GiB'] << 30)
        STUDY['RESIDENT']['CHECK'](STUDY['QUICK'], STUDY['ORDINARY'], STUDY['NUMERICAL'])


if __name__ == '__main__':
    unittest.main()
