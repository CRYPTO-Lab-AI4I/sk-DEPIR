import copy
from pathlib import Path
import runpy
import unittest

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
STUDY = runpy.run_path(str(HERE / 'run.py'))
FIXTURE = runpy.run_path(str(ROOT / 'experiments/streaming-coefficient-profile/test_controller.py'))['fixture']


def paired():
    r = dict(baseline=FIXTURE(), candidate=FIXTURE())
    for row in r['candidate']:
        width = row['width']
        for sample in row['samples']:
            sample['callbacks']['windows']['target_words'] = 20
            if sample['backend'] != 'cpu':
                sample['gpu_D2H_payload_bytes'] = 120*width
                sample['gpu_taylor_source_return_bytes_saved'] = 80*width
    return r


class ControllerTests(unittest.TestCase):
    def test_transfer_policy_and_budget(self):
        g = STUDY['workload'].__globals__
        self.assertTrue(g['PER_VERSION_LIBRARY'])
        self.assertEqual(g['BASELINE'], STUDY['BASELINE'])
        self.assertIn('TaylorTargetReturn', g['CHECKS'])
        b = STUDY['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((b['GPUs'],b['cpus'],b['cache_GiB'],b['host_GiB']), (1,4,2,16))
        rows = paired();self.assertEqual(STUDY['compare'](rows), rows)
        for mutate in [lambda r:r['candidate'][1]['samples'][2].update(gpu_D2H_payload_bytes=160*8), lambda r:r['candidate'][1]['samples'][2].update(gpu_H2D_payload_bytes=100), lambda r:r['candidate'][0]['samples'][0].update(output_sha256='wrong'), lambda r:r['candidate'][2]['samples'][2]['callbacks']['windows'].update(words=99)]:
            bad=copy.deepcopy(rows);mutate(bad)
            with self.assertRaises(AssertionError): STUDY['compare'](bad)


if __name__=='__main__':unittest.main()
