"""Reject changed buffers, hashes, callbacks and traffic in the layout screen."""
import copy
from pathlib import Path
import runpy
import unittest

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
STUDY=runpy.run_path(str(HERE/'run.py'))
FIXTURE=runpy.run_path(str(ROOT/'experiments/streaming-gpu-blocks/test_controller.py'))['fixture']


def fixture():
    source=FIXTURE()
    rows=[source[3],source[5]]
    for r in rows:
        scratch=r['width']<<20
        r.update(native_layout=False,taylor_read_mode='coalesced',taylor_scratch_bytes=scratch,storage_host_payload_bytes=r['storage_host_payload_bytes']+scratch)
    candidate=copy.deepcopy(rows)
    for r in candidate:r['native_layout']=True
    return rows+candidate


class ControllerTests(unittest.TestCase):
    def test_exact_equivalence(self):
        self.assertEqual(STUDY['verify'](fixture()),fixture())
        for mutate in [lambda r:r.pop(),lambda r:r[2].update(native_layout=False),
                       lambda r:r[3].update(storage_host_payload_bytes=1),
                       lambda r:r[3]['samples'][2].update(gpu_H2D_payload_bytes=1),
                       lambda r:r[2]['samples'][0].update(output_sha256='wrong'),
                       lambda r:r[3]['samples'][0].update(write_bytes=1)]:
            bad=fixture();mutate(bad)
            with self.assertRaises(AssertionError):STUDY['verify'](bad)

    def test_budget_and_selector(self):
        b=STUDY['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((b['GPUs'],b['cpus'],b['host_GiB'],b['cache_GiB']),(1,4,16,2))
        self.assertEqual((b['worker_seconds'],b['controller_seconds'],b['scheduler_seconds']),(600,1200,1800))
        STUDY['CHECK'](STUDY['QUICK'],STUDY['ORDINARY'],STUDY['NUMERICAL'])
        self.assertLessEqual(48<<20,64<<20)
        self.assertEqual(STUDY['BASE']['main'].__globals__['HERE'],HERE)


if __name__=='__main__':unittest.main()
