"""Check worker proof controls against retained real numerical records."""
import copy
import json
from pathlib import Path
import runpy
import unittest

HERE = Path(__file__).resolve().parent
SUITE = runpy.run_path(str(HERE / 'run.py'))


class WorkerControls(unittest.TestCase):
    def test_worker_and_hash_binding(self):
        root = HERE.parents[1]
        old = json.loads((root / 'experiments/streaming-union-codec/runs/codec-01/cases.json').read_text())[8:16]
        rows = []
        for _, workers in SUITE['MODES']:
            part = copy.deepcopy(old)
            for row in part:
                row['workers'] = workers
            rows.extend(part)
        SUITE['verify'](rows)
        self.assertEqual(len(SUITE['summarize'](rows)), 24)
        rows[-1]['workers'] = 1
        with self.assertRaises(AssertionError):
            SUITE['verify'](rows)
        rows[-1]['workers'] = 2
        rows[-1]['coefficient_sha256'] = 'wrong'
        with self.assertRaises(AssertionError):
            SUITE['verify'](rows)

    def test_admission_and_modes(self):
        self.assertEqual(SUITE['MODES'], (('serial', 1), ('candidate', 4), ('dual', 2)))
        self.assertEqual(SUITE['BASE']['main'].__globals__['BUDGET']['cpus'], 4)
        self.assertEqual(SUITE['BASE']['main'].__globals__['BUDGET']['GPUs'], 1)
        self.assertEqual(SUITE['mode_environment']('candidate')['PIR_COUPLED_WORKERS'], '4')


if __name__ == '__main__':
    unittest.main()
