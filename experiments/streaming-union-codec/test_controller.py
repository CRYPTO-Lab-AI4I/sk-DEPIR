"""Bound the combined codec study and reject policy/call-proof mismatches."""
import copy
import json
from pathlib import Path
import re
import runpy
import unittest

HERE = Path(__file__).resolve().parent
S = runpy.run_path(str(HERE / 'run.py'))

class ControllerTests(unittest.TestCase):
    def test_selectors_and_budget(self):
        S['COMMON']['CHECK'](S['quick'], S['ordinary'], S['NUMERICAL'])
        for selector in (S['quick'], S['ordinary']):
            for name in ('TestStreamingCompleteForecastGrid', 'TestStreamingFieldCodecChoiceProfile',
                         'TestStreamingNativeFieldCodecProfile', 'TestStreamingTaylorUnionProfile', S['NUMERICAL']):
                self.assertFalse(re.search(selector, name), name)
        self.assertTrue(re.search(S['quick'], 'TestStreamingFieldCodecFiveBytes'))
        for mode, codec in (('baseline', 'go'), ('candidate', 'native'), ('decode', 'native-decode')):
            env = S['mode_environment'](mode)
            self.assertEqual(env['PIR_COUPLED_FIELD_CODEC'], codec)
            self.assertEqual(env['PIR_COUPLED_TAYLOR_SNAPSHOT'], 'union')
        budget = S['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((budget['GPUs'], budget['cpus'], budget['host_GiB'], budget['rss_GiB']), (1, 4, 16, 12))

    def test_saved_shape_and_native_execution_proof(self):
        path = HERE.parents[1] / 'experiments/streaming-union-client/runs/client-01/cases.json'
        rows = json.loads(path.read_text())
        baseline = copy.deepcopy(rows[:8])
        rows = []
        for codec in ('go', 'native', 'native-decode'):
            group = copy.deepcopy(baseline)
            for row in group:
                row.update(cpu_arithmetic='clmul', taylor_snapshot='union', field_codec=codec,
                           codec_decode_calls=0 if codec == 'go' else 1,
                           codec_encode_calls=1 if codec == 'native' else 0)
            rows.extend(group)
        self.assertEqual(len(S['summarize'](rows)), 16)
        bad = copy.deepcopy(rows)
        bad[8]['codec_decode_calls'] = 0
        with self.assertRaises(AssertionError):
            S['verify'](bad)

if __name__ == '__main__':
    unittest.main()
