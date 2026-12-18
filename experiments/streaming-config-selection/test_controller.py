"""Selection-gate schema and short-check boundaries, without running a job."""
from pathlib import Path
import re
import runpy
import unittest

HERE = Path(__file__).resolve().parent


class ControllerTests(unittest.TestCase):
    def test_selectors_keep_explicit_work_out_of_quick_checks(self):
        suite = runpy.run_path(str(HERE / 'run.py'))
        for name in ('TestStreamingRangeConfigSelectionGate', 'TestStreamingRangeConfigSelectionForecast',
                     'TestStreamingRangeConfigSelectionCPU'):
            self.assertIsNone(re.match(suite['QUICK'], name))
        self.assertIsNotNone(re.match(suite['QUICK'], 'TestStreamingRangeConfigSelectionErrors'))
        self.assertEqual(suite['COMMON']['workload'].__globals__['NUMERICAL_SECONDS'], 45)

    def test_output_proof_and_device_cap_required(self):
        verify = runpy.run_path(str(HERE / 'run.py'))['verify']
        rows = [dict(backend=b, sha256='same', selected_configuration=1, selected_pool_bytes=384,
                     committed=True, canonical_matches=True, selection_seconds=.001,
                     api_seconds=.02, encoding_seconds=.01, owned_device_bytes=d)
                for b, d in (('cpu', 0), ('cuda', 1024))]
        verify(rows)
        rows[1]['committed'] = False
        with self.assertRaises(AssertionError):
            verify(rows)
        rows[1]['committed'] = True
        rows[1]['owned_device_bytes'] = 1 << 30
        with self.assertRaises(AssertionError):
            verify(rows)


if __name__ == '__main__':
    unittest.main()
