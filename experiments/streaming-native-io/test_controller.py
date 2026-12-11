"""Check matched-work invariants and unchanged small-experiment resources."""
import copy
from pathlib import Path
import re
import runpy
import unittest

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
STUDY = runpy.run_path(str(HERE / 'run.py'))
FIXTURE = runpy.run_path(str(ROOT / 'experiments/streaming-coefficient-profile/test_controller.py'))['fixture']


def paired():
    rows = FIXTURE()
    rows[0].update(label='s16-native', s=16, fused_levels=8)
    rows[2]['input_sha256'] = rows[1]['input_sha256']
    rows[2]['forward_sha256'] = rows[1]['forward_sha256']
    return dict(baseline=rows, candidate=copy.deepcopy(rows))


class ControllerTests(unittest.TestCase):
    def test_quick_checks_cannot_run_benchmark(self):
        g = STUDY['workload'].__globals__
        check = g['check_test_selection']
        check(g['CHECKS'], g['ORDINARY_CHECKS'], g['PROFILE_TEST'])
        for key in ('CHECKS', 'ORDINARY_CHECKS'):
            pattern = g[key]
            self.assertIsNone(re.search(pattern, 'TestStreamingNativeIOProfile'))
            for name in ('TestStreamingNativeIO', 'TestStreamingNativeIOErrors', 'TestStreamingFieldWordsIO'):
                self.assertIsNotNone(re.search(pattern, name))
        # Reproduce94774's overly broad regex before allocating/building anything.
        with self.assertRaisesRegex(ValueError, 'quick checks select benchmark'):
            check('^TestStreaming(NativeIO.*|FieldWordsIO)$', g['ORDINARY_CHECKS'], g['PROFILE_TEST'])
        with self.assertRaises(ValueError):
            check(g['CHECKS'], '.*', g['PROFILE_TEST'])

    def test_budget_and_shared_fixture(self):
        budget = STUDY['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((budget['GPUs'],budget['cpus'],budget['host_GiB'],budget['rss_GiB'],budget['cache_GiB'],budget['scratch_GiB']), (1,4,16,12,2,4))
        self.assertEqual((budget['worker_seconds'],budget['controller_seconds'],budget['scheduler_seconds']), (600,1200,1800))
        g = STUDY['workload'].__globals__
        self.assertEqual(g['BASELINE'], STUDY['BASELINE'])
        self.assertEqual(g['PROFILE_TEST'], 'TestStreamingNativeIOProfile')
        self.assertEqual(g['SHARED_FIXTURE'], 'encoding/liftrs-shared/streaming_native_io_profile_test.go')
        self.assertIn('NativeIO', g['CHECKS'])
        self.assertIn('NativeIO', g['ORDINARY_CHECKS'])
        # Conservative eight native-width files/case/version plus build allowance.
        self.assertLessEqual(2*8*(1<<22)*(4+8+8)+(256<<20), 2<<30)
        self.assertEqual(STUDY['BASE']['main'].__globals__['HERE'], HERE)

    def test_exact_work_and_controls(self):
        self.assertEqual(STUDY['compare'](paired()), paired())
        for mutate in [lambda r:r['candidate'][1]['samples'][0].update(read_bytes=1),
                       lambda r:r['candidate'][0]['samples'][0].update(write_calls=1),
                       lambda r:r['candidate'][2]['samples'][2].update(gpu_D2H_payload_bytes=1),
                       lambda r:r['candidate'][0]['samples'][0].update(output_sha256='wrong'),
                       lambda r:r['candidate'][1].update(input_sha256='different'),
                       lambda r:r['candidate'][0]['samples'][0]['callbacks']['windows'].update(words=1)]:
            bad = paired(); mutate(bad)
            with self.assertRaises(AssertionError): STUDY['compare'](bad)


if __name__ == '__main__':
    unittest.main()
