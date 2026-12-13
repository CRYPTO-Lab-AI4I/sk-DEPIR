"""Same exact buffer, work and traffic guarantees as the layout comparison."""
from pathlib import Path
import runpy
import unittest

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
STUDY=runpy.run_path(str(HERE/'run.py'))
FIXTURE=runpy.run_path(str(ROOT/'experiments/streaming-native-layout/test_controller.py'))['fixture']


def fixture():
    rows=FIXTURE()
    for r in rows:r['selective_clear']=r.pop('native_layout')
    return rows


class ControllerTests(unittest.TestCase):
    def test_selective_clear_is_only_work_change(self):
        rows=fixture();self.assertEqual(STUDY['verify'](rows),rows)
        rows[2]['samples'][0]['read_bytes']+=1
        with self.assertRaises(AssertionError):STUDY['verify'](rows)
        rows=fixture();rows[3]['selective_clear']=False
        with self.assertRaises(AssertionError):STUDY['verify'](rows)

    def test_resources_and_selection(self):
        b=STUDY['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((b['GPUs'],b['cpus'],b['host_GiB'],b['cache_GiB'],b['worker_seconds'],b['controller_seconds'],b['scheduler_seconds']),(1,4,16,2,600,1200,1800))
        STUDY['CHECK'](STUDY['QUICK'],STUDY['ORDINARY'],STUDY['NUMERICAL'])
        self.assertIsNone(STUDY['PREVIOUS']['workload'].__globals__['BEFORE_NUMERICAL'])
        self.assertEqual(STUDY['BASE']['main'].__globals__['HERE'],HERE)


if __name__=='__main__':unittest.main()
