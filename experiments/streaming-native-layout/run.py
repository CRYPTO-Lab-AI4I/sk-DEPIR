#!/usr/bin/env python3
"""Scalar versus existing native transpose inside matched full tiled transforms."""
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
PREVIOUS=runpy.run_path(str(ROOT/'experiments/streaming-taylor-sources/run.py'))
BASE,CHECK=PREVIOUS['BASE'],PREVIOUS['CHECK']
PROFILE=PREVIOUS['PROFILE']
EXPECTED=(('s16-native',16,8,0),('s18-byte',18,5,36))
QUICK='^Test(Streaming(CoalescedTaylor|CoalescedAdmission|NativeIO(Errors)?|CallbackProfile)|RankVectorLayoutCallback)$'
ORDINARY='^Test(Streaming(CoalescedTaylor|CoalescedAdmission|NativeIO(Errors)?)|RankVectorLayoutCallback)$'
NUMERICAL='TestStreamingNativeLayoutProfile'


def verify(rows, flag="native_layout"):
    assert len(rows)==4
    for native,group in [(False,rows[:2]),(True,rows[2:])]:
        PROFILE['verify'](group,expected=EXPECTED,read_mode='coalesced',gpu_blocks=True)
        assert all(r[flag]==native for r in group)
    for a,b in zip(rows[:2],rows[2:]):
        for k in ('label','s','dimension','elements','width','stored_width','field_storage_bits','tile_words','fused_levels','transpose_edge','input_sha256','forward_sha256','storage_host_payload_bytes','taylor_scratch_bytes'):
            assert a[k]==b[k],k
        for x,y in zip(a['samples'],b['samples']):
            for k in ('backend','inverse','output_sha256','owned_device_bytes','read_calls','write_calls','read_bytes','write_bytes','gpu_tile_calls','gpu_H2D_payload_bytes','gpu_D2H_payload_bytes'):
                assert x[k]==y[k],k
            for name in x['callbacks']:
                for k in ('calls','words','target_words'):assert x['callbacks'][name][k]==y['callbacks'][name][k]
    return rows


def before_numerical(run,source,cache,out,record,env,go,binary):
    run('native-layout-checks',[go,'test','-tags','liftrs_cpp','./encoding/liftrs-cpp','-run','^TestNativeTranspose$','-count=1','-timeout=30s'],source,180)


PREVIOUS['workload'].__globals__.update(verify=verify,QUICK=QUICK,ORDINARY=ORDINARY,NUMERICAL=NUMERICAL,LABEL='native-layout',BEFORE_NUMERICAL=before_numerical)
BASE['main'].__globals__['HERE']=HERE


def workload(run,source,cache,out,record,env,go):
    PREVIOUS['workload'](run,source,cache,out,record,env,go)
    record['scope']='Scalar Go versus checked existing C++ transpose for vector rearrangement in identical dimension22 CPU-only/GPU-block hybrid forward/inverse transforms,s16-native/s18-five-byte,coalesced reads. Four native workers,no extra principal arrays/file/GPU traffic. Fixed-order profiled warm HPC NFS,no full-size/statistical/consumer-hardware speedup. Production callback stays nil/scalar.'


if __name__=='__main__':
    CHECK(QUICK,ORDINARY,NUMERICAL)
    BASE['main'](workload)
