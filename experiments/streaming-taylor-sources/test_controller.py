"""Exact read savings and explicit staging; reject stateful quick selection."""
import copy
from pathlib import Path
import runpy
import unittest

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
STUDY = runpy.run_path(str(HERE/'run.py'))
FIXTURE = runpy.run_path(str(ROOT/'experiments/streaming-coefficient-profile/test_controller.py'))['fixture']


def fixture():
    packed = FIXTURE()
    packed[0].update(label='s16-native',s=16,fused_levels=8)
    for row in packed:
        row.update(transpose_edge=512,taylor_read_mode='packed',taylor_scratch_bytes=0)
        for sample in row['samples']:
            for name,value in sample['callbacks'].items():
                value['target_words'] = 0 if name=='CPU_fused_blocks' else value['words']
    merged = copy.deepcopy(packed)
    for row in merged:
        extra = (1<<20)*row['width']
        row.update(taylor_read_mode='coalesced',taylor_scratch_bytes=extra,
            storage_host_payload_bytes=row['storage_host_payload_bytes']+extra)
        for sample in row['samples']:
            sample.update(read_calls=3,read_bytes=800)
    return packed+merged


class ControllerTests(unittest.TestCase):
    def test_budget_and_selection(self):
        b = STUDY['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((b['GPUs'],b['cpus'],b['host_GiB'],b['rss_GiB'],b['cache_GiB'],b['scratch_GiB']),(1,4,16,12,2,4))
        self.assertEqual((b['worker_seconds'],b['controller_seconds'],b['scheduler_seconds']),(600,1200,1800))
        STUDY['CHECK'](STUDY['QUICK'],STUDY['ORDINARY'],STUDY['NUMERICAL'])
        self.assertLessEqual(2*8*(1<<22)*(4+8+8)+(256<<20),2<<30)
        self.assertLessEqual(6*(1<<20)*8,64<<20)
        self.assertEqual(STUDY['BASE']['main'].__globals__['HERE'],HERE)

    def test_read_only_savings_and_staging(self):
        self.assertEqual(STUDY['verify'](fixture()),fixture())
        # No benefit is a valid experiment outcome, not a harness failure.
        neutral=fixture()
        for a,b in zip(neutral[:3],neutral[3:]):
            for x,y in zip(a['samples'],b['samples']):
                y.update(read_calls=x['read_calls'],read_bytes=x['read_bytes'])
        self.assertEqual(STUDY['verify'](neutral),neutral)
        for mutate in [lambda r:r.pop(),lambda r:r[4].update(taylor_scratch_bytes=0),
                       lambda r:r[4].update(storage_host_payload_bytes=1),
                       lambda r:r[3]['samples'][0].update(write_bytes=1),
                       lambda r:r[3]['samples'][0].update(read_bytes=1001),
                       lambda r:r[4]['samples'][2].update(gpu_D2H_payload_bytes=1),
                       lambda r:r[5]['samples'][0].update(output_sha256='wrong'),
                       lambda r:r[3]['samples'][0]['callbacks']['windows'].update(calls=1)]:
            bad=fixture();mutate(bad)
            with self.assertRaises(AssertionError):STUDY['verify'](bad)


if __name__=='__main__':unittest.main()
