"""Offline paired-counter invariants and the unchanged validation budget."""
import copy
from pathlib import Path
import runpy
import unittest

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
STUDY=runpy.run_path(str(HERE/'run.py'))
FIXTURE=runpy.run_path(str(ROOT/'experiments/streaming-coefficient-profile/test_controller.py'))['fixture']

def paired():
    old=FIXTURE()
    for row,(label,s,fused,bits) in zip(old,STUDY['EXPECTED']):
        width=4 if s<=16 else 8
        row.update(label=label,s=s,fused_levels=fused,field_storage_bits=bits,width=width,
            stored_width=5 if bits else width,tile_words=1<<22,
            storage_host_payload_bytes=(4+bool(bits))*(1<<22)*width)
        for sample in row['samples']:
            for name in sample['callbacks']:
                sample['callbacks'][name]['target_words']=20 if name=='windows' else 100
            sample.update(gpu_H2D_payload_bytes=0 if sample['backend']=='cpu' else 200*width,
                gpu_D2H_payload_bytes=0 if sample['backend']=='cpu' else 120*width,
                gpu_taylor_source_return_bytes_saved=0 if sample['backend']=='cpu' else 80*width)
    versions=dict(baseline=old,candidate=copy.deepcopy(old))
    for row in versions['candidate']:
        for sample in row['samples']:
            sample['callbacks']['windows']['calls']=1
            sample['gpu_tile_calls']=0 if sample['backend']=='cpu' else 3
            sample['read_calls']=3;sample['write_calls']=3
    return versions

class ControllerTests(unittest.TestCase):
    def test_budget_fixture_and_exact_work(self):
        budget=STUDY['BASE']['main'].__globals__['BUDGET']
        self.assertEqual((budget['GPUs'],budget['cpus'],budget['host_GiB'],budget['rss_GiB'],budget['cache_GiB']),(1,4,16,12,2))
        self.assertEqual((budget['worker_seconds'],budget['controller_seconds'],budget['scheduler_seconds']),(600,1200,1800))
        g=STUDY['workload'].__globals__
        self.assertEqual(g['SHARED_FIXTURE'],'encoding/liftrs-shared/streaming_taylor_batch_profile_test.go')
        self.assertEqual(g['PROFILE_TEST'],'TestStreamingTaylorBatchProfile')
        peak=2*(6*4+6*8+4*8+2*5)*(1<<22)
        self.assertEqual(peak,912<<20);self.assertLess(peak+(512<<20),2<<30)
        self.assertEqual(STUDY['compare'](paired()),paired())
        for mutate in [lambda r:r['candidate'][0]['samples'][0].update(output_sha256='wrong'),
                       lambda r:r['candidate'][1]['samples'][2].update(gpu_H2D_payload_bytes=0),
                       lambda r:r['candidate'][2]['samples'][0].update(read_bytes=1),
                       lambda r:r['candidate'][0]['samples'][0]['callbacks']['windows'].update(words=1),
                       lambda r:r['candidate'][0]['samples'][0].update(read_calls=100)]:
            bad=paired();mutate(bad)
            with self.assertRaises(AssertionError):STUDY['compare'](bad)
        bad=paired()
        for rows in bad.values():rows[1]['input_sha256']='different-native-input'
        with self.assertRaises(AssertionError):STUDY['compare'](bad)

if __name__=='__main__':unittest.main()
