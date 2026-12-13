"""Same exact data/buffer/traffic with independent s17 and s18-width codecs."""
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
        native=r.pop('native_layout');r['native_field_codec']=native
        if r['s']==16:
            r.update(label='s17-byte',s=17,width=8,stored_width=5,field_storage_bits=34,fused_levels=5,taylor_scratch_bytes=8<<20,storage_host_payload_bytes=48<<20)
            for x in r['samples']:
                x['gpu_H2D_payload_bytes']*=2;x['gpu_D2H_payload_bytes']*=2
    return rows


class ControllerTests(unittest.TestCase):
    def test_exact_width_and_work(self):
        rows=fixture();self.assertEqual(STUDY['verify'](rows),rows)
        rows[3]['native_field_codec']=False
        with self.assertRaises(AssertionError):STUDY['verify'](rows)
        rows=fixture();rows[2]['samples'][2]['gpu_H2D_payload_bytes']+=8
        with self.assertRaises(AssertionError):STUDY['verify'](rows)
        rows=fixture();rows[2]['storage_host_payload_bytes']+=8<<20
        with self.assertRaises(AssertionError):STUDY['verify'](rows)

    def test_budget_selection_and_hook(self):
        b=STUDY['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((b['GPUs'],b['cpus'],b['host_GiB'],b['cache_GiB'],b['worker_seconds'],b['controller_seconds'],b['scheduler_seconds']),(1,4,16,2,600,1200,1800))
        STUDY['CHECK'](STUDY['QUICK'],STUDY['ORDINARY'],STUDY['NUMERICAL'])
        self.assertIs(STUDY['PREVIOUS']['workload'].__globals__['BEFORE_NUMERICAL'],STUDY['before_numerical'])
        self.assertEqual(STUDY['BASE']['main'].__globals__['HERE'],HERE)


if __name__=='__main__':unittest.main()
