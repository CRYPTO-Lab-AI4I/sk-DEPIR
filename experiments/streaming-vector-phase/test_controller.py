"""Phase boundaries and admission regressions using retained geometry metadata."""
import copy
import json
from pathlib import Path
import re
import runpy
import unittest

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]


class ControllerTests(unittest.TestCase):
    def test_phase_clocks_and_physical_payload_proofs(self):
        suite = runpy.run_path(str(HERE / 'run.py'))
        rows = copy.deepcopy(json.loads((ROOT / 'experiments/streaming-runtime-arithmetic/runs/runtime-01/cases.json').read_text()))
        for r in rows:
            r.update(file_phase=True, field_codec='go' if r['cpu_arithmetic'] == 'portable' else 'native',
                     phase_staging_bytes=r['words']*21)
            for sample in r['samples']:
                sample['seconds'] = 1.0
                sample['file_phase'] = dict(read_decode_seconds=.1, layout_kernel_seconds=.7,
                    callback_seconds=.6, layout_seconds=.1, encode_write_seconds=.2,
                    flush_seconds=.1, phase_seconds=1.0, phase_with_flush_seconds=1.1,
                    read_calls=1, write_calls=1, callback_calls=1,
                    native_decode_calls=int(r['field_codec']=='native'),native_encode_calls=int(r['field_codec']=='native'),
                    read_bytes=r['words']*5, write_bytes=r['words']*5, go_readback_matches=True)
        suite['verify'](rows)
        self.assertEqual(len(suite['summarize'](rows)), 8)
        rows[0]['samples'][0]['file_phase']['read_bytes'] -= 1
        with self.assertRaises(AssertionError):
            suite['verify'](rows)

    def test_single_build_gate_and_storage_headroom(self):
        suite = runpy.run_path(str(HERE / 'run.py'))
        self.assertIsNone(re.match(suite['QUICK'], suite['NUMERICAL']))
        self.assertIsNotNone(re.match(suite['QUICK'], 'TestStreamingVectorPhaseCPU'))
        self.assertEqual(suite['COMMON']['workload'].__globals__['NUMERICAL_SECONDS'], 600)
        payload = 2 * (16 * 5 * ((1 << 20) + (1 << 23)) + 4 * 8 * (1 << 20))
        self.assertEqual(payload, 1504 << 20)
        self.assertLess(payload + (64 << 20), 2 << 30)


if __name__ == '__main__':
    unittest.main()
