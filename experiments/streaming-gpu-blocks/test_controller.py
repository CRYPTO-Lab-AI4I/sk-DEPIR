"""Check exact added GPU transfers and unchanged arithmetic/file/buffer work."""
import copy
from pathlib import Path
import runpy
import unittest

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
STUDY=runpy.run_path(str(HERE/'run.py'))
FIXTURE=runpy.run_path(str(ROOT/'experiments/streaming-coefficient-profile/test_controller.py'))['fixture']


def fixture():
    old=FIXTURE()
    old[0].update(label='s16-native',s=16,fused_levels=8)
    for r in old:
        r.update(gpu_blocks=False,transpose_edge=512)
        for x in r['samples']:
            x['gpu_taylor_source_return_bytes_saved']=0
            for name,v in x['callbacks'].items():v['target_words']=0 if name=='CPU_fused_blocks' else v['words']
    new=copy.deepcopy(old)
    for r in new:
        r['gpu_blocks']=True
        for x in r['samples']:
            if x['backend']=='cuda-hybrid':
                b=x['callbacks'].pop('CPU_fused_blocks');x['callbacks']['GPU_fused_blocks']=b
                x['gpu_H2D_payload_bytes']+=b['words']*r['width']
                x['gpu_D2H_payload_bytes']+=b['words']*r['width']
                x['gpu_tile_calls']+=b['calls']
    return old+new


class ControllerTests(unittest.TestCase):
    def test_budget_selection_and_hooks(self):
        b=STUDY['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((b['GPUs'],b['cpus'],b['host_GiB'],b['rss_GiB'],b['cache_GiB'],b['scratch_GiB']),(1,4,16,12,2,4))
        self.assertEqual((b['worker_seconds'],b['controller_seconds'],b['scheduler_seconds']),(600,1200,1800))
        STUDY['CHECK'](STUDY['QUICK'],STUDY['ORDINARY'],STUDY['NUMERICAL'])
        self.assertLessEqual(2*8*(1<<22)*(4+8+8)+(256<<20),2<<30)
        g=STUDY['PREVIOUS']['workload'].__globals__
        self.assertEqual(g['LABEL'],'gpu-blocks');self.assertIs(g['BEFORE_NUMERICAL'],STUDY['before_numerical'])
        self.assertEqual(STUDY['BASE']['main'].__globals__['HERE'],HERE)

    def test_added_transfers_and_unchanged_work(self):
        self.assertEqual(STUDY['verify'](fixture()),fixture())
        for mutate in [lambda r:r.pop(),lambda r:r[4]['samples'][2].update(gpu_H2D_payload_bytes=0),
                       lambda r:r[4]['samples'][2].update(gpu_D2H_payload_bytes=0),
                       lambda r:r[3]['samples'][0].update(write_bytes=1),
                       lambda r:r[3].update(storage_host_payload_bytes=1),
                       lambda r:r[5]['samples'][2]['callbacks']['GPU_fused_blocks'].update(words=1),
                       lambda r:r[3]['samples'][2].update(output_sha256='wrong')]:
            bad=fixture();mutate(bad)
            with self.assertRaises(AssertionError):STUDY['verify'](bad)


if __name__=='__main__':unittest.main()
