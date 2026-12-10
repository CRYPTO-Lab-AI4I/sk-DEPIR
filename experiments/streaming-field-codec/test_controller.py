"""Reject unmatched paired work and resource increases without a GPU allocation."""
import copy
from pathlib import Path
import runpy
import unittest

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
STUDY = runpy.run_path(str(HERE / 'run.py'))
FIXTURE = runpy.run_path(str(ROOT / 'experiments/streaming-coefficient-profile/test_controller.py'))['fixture']


class ControllerTests(unittest.TestCase):
    def test_comparison_and_budget(self):
        budget = STUDY['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((budget['GPUs'], budget['cpus'], budget['cache_GiB'], budget['host_GiB']), (1, 4, 2, 16))
        self.assertLess(2*8*(1<<22)*(4+8+8)+(256<<20), 2<<30)
        rows = dict(baseline=FIXTURE(), candidate=FIXTURE())
        self.assertEqual(STUDY['compare'](rows), rows)
        for mutate in [lambda r:r.pop('baseline'), lambda r:r['candidate'][2]['samples'][2].update(write_bytes=999), lambda r:r['candidate'][2]['samples'][0]['callbacks']['windows'].update(words=999), lambda r:r['candidate'][0].update(input_sha256='wrong')]:
            bad = copy.deepcopy(rows); mutate(bad)
            with self.assertRaises(AssertionError): STUDY['compare'](bad)


if __name__ == '__main__':
    unittest.main()
