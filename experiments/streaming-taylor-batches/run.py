#!/usr/bin/env python3
"""Paired larger single-client Taylor batches using existing admitted tiles."""
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
PREVIOUS=runpy.run_path(str(ROOT/'experiments/streaming-field-codec/run.py'))
BASE,workload=PREVIOUS['BASE'],PREVIOUS['workload']
BASELINE='b6472ab3ca18f3aa99f0727b45d63c26ecf95cab'
EXPECTED=(('s16-native',16,8,0),('s17-native',17,8,0),('s17-byte',17,8,34))
VERIFY=runpy.run_path(str(ROOT/'experiments/streaming-coefficient-profile/run.py'))['verify']

def verify(rows):
    checked=VERIFY(rows,expected=EXPECTED,tile_words=1<<22)
    for key in ('input_sha256','forward_sha256'):
        assert checked[1][key]==checked[2][key], 'native/packed workload differs'
    return checked

def compare(versions):
    assert set(versions)=={'baseline','candidate'}
    old,new=(verify(versions[k]) for k in ('baseline','candidate'))
    improved=False
    for a,b in zip(old,new):
        for k in ('label','s','dimension','elements','width','stored_width','field_storage_bits','storage_host_payload_bytes','input_sha256','forward_sha256'):
            assert a[k]==b[k]
        for x,y in zip(a['samples'],b['samples']):
            for k in ('backend','inverse','output_sha256','owned_device_bytes','read_bytes','write_bytes','gpu_H2D_payload_bytes','gpu_D2H_payload_bytes'):
                assert x[k]==y[k]
            for k in ('read_calls','write_calls','gpu_tile_calls'):
                assert y[k]<=x[k]
            for name in x['callbacks']:
                for k in ('words','target_words'):
                    assert x['callbacks'][name][k]==y['callbacks'][name][k]
                if name=='windows':
                    assert y['callbacks'][name]['calls']<=x['callbacks'][name]['calls']
                    improved |= y['callbacks'][name]['calls']<x['callbacks'][name]['calls']
                else:
                    assert x['callbacks'][name]['calls']==y['callbacks'][name]['calls']
    assert improved,'fixture did not exercise the old Taylor cap'
    return versions

workload.__globals__.update(BASELINE=BASELINE,VERIFY=verify,compare=compare,
    PROFILE_TEST='TestStreamingTaylorBatchProfile',
    SHARED_FIXTURE='encoding/liftrs-shared/streaming_taylor_batch_profile_test.go',
    CHECKS='^TestStreaming(TaylorBatchAdmission|TaylorLargeBatch|CallbackProfile)$',
    ORDINARY_CHECKS='^(TestStreamingTaylor(BatchAdmission|LargeBatch)|TestRankTaylor.*)$',
    SCOPE='Paired fixed-order profiled warm HPC NFS s16/s17 2^22-point native/packed-field CPU/hybrid transforms. Identical committed fixture injected into baseline, one shared target-return CUDA library, same allocated tiles and arithmetic. Candidate uses larger single-client packed snapshots; distributed/staging bounds and output format preserved. No full s17-18 encoding, physical peak or laptop/SSD/statistical speedup.')
BASE['main'].__globals__['HERE']=HERE

if __name__=='__main__':BASE['main'](workload)
