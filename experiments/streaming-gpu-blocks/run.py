#!/usr/bin/env python3
"""CPU versus GPU fused Taylor blocks, retaining CPU control and full transfers."""
from pathlib import Path
import runpy
import shutil

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
PREVIOUS=runpy.run_path(str(ROOT/'experiments/streaming-taylor-sources/run.py'))
BASE,CHECK=PREVIOUS['BASE'],PREVIOUS['CHECK']
PROFILE=runpy.run_path(str(ROOT/'experiments/streaming-coefficient-profile/run.py'))
EXPECTED=(('s16-native',16,8,0),('s18-native',18,5,0),('s18-byte',18,5,36))
QUICK='^TestStreaming(CallbackProfile|NativeIO(Errors)?|SpectrumRowsPlan)$'
ORDINARY='^TestStreaming(NativeIO(Errors)?|SpectrumRowsPlan)$'
NUMERICAL='TestStreamingGPUBlocksProfile'


def verify(rows):
    assert len(rows)==6
    old=PROFILE['verify'](rows[:3],expected=EXPECTED)
    new=PROFILE['verify'](rows[3:],expected=EXPECTED,gpu_blocks=True)
    for a,b in zip(old,new):
        for k in ('label','s','dimension','elements','width','stored_width','field_storage_bits','tile_words','fused_levels','transpose_edge','input_sha256','forward_sha256','storage_host_payload_bytes'):
            assert a[k]==b[k],k
        for x,y in zip(a['samples'],b['samples']):
            for k in ('backend','inverse','output_sha256','owned_device_bytes','read_calls','write_calls','read_bytes','write_bytes','gpu_taylor_source_return_bytes_saved'):
                assert x[k]==y[k],k
            before=x['callbacks']['CPU_fused_blocks']
            after=y['callbacks']['GPU_fused_blocks' if y['backend']=='cuda-hybrid' else 'CPU_fused_blocks']
            for k in ('calls','words','target_words'):assert before[k]==after[k]
            for name in ('vectors','windows'):
                for k in ('calls','words','target_words'):assert x['callbacks'][name][k]==y['callbacks'][name][k]
            extra=after['words']*a['width'] if y['backend']=='cuda-hybrid' else 0
            assert y['gpu_H2D_payload_bytes']-x['gpu_H2D_payload_bytes']==extra
            assert y['gpu_D2H_payload_bytes']-x['gpu_D2H_payload_bytes']==extra
            assert y['gpu_tile_calls']-x['gpu_tile_calls']==(after['calls'] if extra else 0)
    return rows


def before_numerical(run,source,cache,out,record,env,go,binary):
    assert shutil.which('compute-sanitizer'),'CUDA memcheck unavailable'
    env.pop('PIR_GPU_BLOCKS_SMALL',None)
    run('gpu-block-checks',[binary,'-test.run=^TestStreamingGPUBlocks$','-test.v','-test.timeout=120s'],source,135)
    assert 'PASS: TestStreamingGPUBlocks/s18-dim36' in (out/'gpu-block-checks.log').read_text()
    env['PIR_GPU_BLOCKS_SMALL']='1'
    try:
        run('gpu-block-memcheck',['compute-sanitizer','--tool','memcheck','--error-exitcode=99',binary,'-test.run=^TestStreamingGPUBlocks$','-test.v','-test.timeout=120s'],source,180)
    finally:env.pop('PIR_GPU_BLOCKS_SMALL',None)
    assert 'ERROR SUMMARY: 0 errors' in (out/'gpu-block-memcheck.log').read_text()
    run('gpu-api-checks',[go,'test','-tags','liftrs_cuda','./encoding/liftrs-cuda','-run','^TestTaylorBlocksNilOwner$','-count=1','-timeout=15s'],source,120)

PREVIOUS['workload'].__globals__.update(verify=verify,QUICK=QUICK,ORDINARY=ORDINARY,NUMERICAL=NUMERICAL,LABEL='gpu-blocks',BEFORE_NUMERICAL=before_numerical)


def workload(run,source,cache,out,record,env,go):
    assert shutil.which('compute-sanitizer')
    PREVIOUS['workload'](run,source,cache,out,record,env,go)
    record['scope']='One-source fixed-order CPU/GPU fused Taylor callbacks inside identical complete dimension22 CPU/hybrid forward/inverse transforms, s16/native and s18/native-or-five-byte. GPU uses existing resident Taylor kernel on a checked bounded single-shard view, no new arithmetic/extra device tile. Adds exactly one buffer upload/download per fused-block call. Independent native blocks and small memcheck plus global36 metadata; CPU default retained. No full-size/statistical/SSD/consumer-GPU ETA claim.'

BASE['main'].__globals__['HERE']=HERE
if __name__=='__main__':
    CHECK(QUICK,ORDINARY,NUMERICAL)
    BASE['main'](workload)
