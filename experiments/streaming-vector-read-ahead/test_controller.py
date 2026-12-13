"""Check explicit extra buffers while preserving all numerical and I/O checks."""
from pathlib import Path
import runpy
import unittest

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
STUDY=runpy.run_path(str(HERE/'run.py'))
FIXTURE=runpy.run_path(str(ROOT/'experiments/streaming-native-layout/test_controller.py'))['fixture']


def fixture():
    rows=FIXTURE()
    for r in rows:
        ahead=r.pop('native_layout');r['vector_read_ahead']=ahead
        if ahead:r['storage_host_payload_bytes']+=2*r['tile_words']*r['width']
    return rows


class ControllerTests(unittest.TestCase):
    def test_extra_buffers_and_identical_work(self):
        rows=fixture();self.assertEqual(STUDY['verify'](rows),rows)
        rows[3]['storage_host_payload_bytes']-=8<<20
        with self.assertRaises(AssertionError):STUDY['verify'](rows)
        rows=fixture();rows[2]['samples'][0]['read_bytes']+=1
        with self.assertRaises(AssertionError):STUDY['verify'](rows)
        rows=fixture();rows[3]['samples'][2]['gpu_H2D_payload_bytes']+=8
        with self.assertRaises(AssertionError):STUDY['verify'](rows)

    def test_budget_and_race_hook(self):
        b=STUDY['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((b['GPUs'],b['cpus'],b['host_GiB'],b['cache_GiB'],b['worker_seconds'],b['controller_seconds'],b['scheduler_seconds']),(1,4,16,2,600,1200,1800))
        STUDY['CHECK'](STUDY['QUICK'],STUDY['ORDINARY'],STUDY['NUMERICAL'])
        self.assertEqual(STUDY['BASE']['main'].__globals__['HERE'],HERE)
        self.assertEqual(max(r['storage_host_payload_bytes'] for r in fixture()),64<<20)
        self.assertIs(STUDY['PREVIOUS']['workload'].__globals__['BEFORE_NUMERICAL'],STUDY['before_numerical'])


if __name__=='__main__':unittest.main()
