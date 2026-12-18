"""Actual layout-call and unchanged-work schema controls, no hardware needed."""
import copy
import json
from pathlib import Path
import re
import runpy
import unittest

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]


class ControllerTests(unittest.TestCase):
    def test_existing_phase_references_and_actual_layout_calls(self):
        suite = runpy.run_path(str(HERE / 'run.py'))
        rows = copy.deepcopy(json.loads((ROOT / 'experiments/streaming-vector-phase/runs/phases-01/cases.json').read_text()))
        for r in rows:
            layout = 'scalar' if r['cpu_arithmetic'] == 'portable' else 'native'
            r.update(cpu_arithmetic='clmul', field_codec='native', vector_layout=layout)
            for sample in r['samples']:
                phase = sample['file_phase']
                phase.update(native_decode_calls=1, native_encode_calls=1,
                             native_layout_calls=2 if layout == 'native' else 0)
        suite['verify'](rows)
        self.assertEqual(len(suite['summarize'](rows)), 8)
        rows[-1]['samples'][-1]['file_phase']['native_layout_calls'] = 0
        with self.assertRaises(AssertionError):
            suite['verify'](rows)

    def test_single_build_and_admission_unchanged(self):
        suite = runpy.run_path(str(HERE / 'run.py'))
        self.assertIsNone(re.match(suite['PHASE']['QUICK'], suite['NUMERICAL']))
        budget = suite['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((budget['cpus'], budget['GPUs'], budget['host_GiB'], budget['cache_GiB']), (4, 1, 16, 2))
        self.assertEqual(suite['COMMON']['workload'].__globals__['NUMERICAL_SECONDS'], 600)


if __name__ == '__main__':
    unittest.main()
