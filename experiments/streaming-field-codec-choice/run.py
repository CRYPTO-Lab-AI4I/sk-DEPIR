#!/usr/bin/env python3
"""Choose Go,both-native,or native-decode/Go-encode using complete CPU/GPU paths."""
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
PREVIOUS=runpy.run_path(str(ROOT/'experiments/streaming-native-field-codec/run.py'))
COMMON=PREVIOUS['PREVIOUS']
BASE,CHECK,PROFILE=PREVIOUS['BASE'],PREVIOUS['CHECK'],PREVIOUS['PROFILE']
EXPECTED=PREVIOUS['EXPECTED']
QUICK,ORDINARY=PREVIOUS['QUICK'],PREVIOUS['ORDINARY']
NUMERICAL='TestStreamingFieldCodecChoiceProfile'
MODES=('go','native','native-decode')


def verify(rows):
    assert len(rows)==6
    for index,mode in enumerate(MODES):
        group=rows[index*2:index*2+2]
        PROFILE['verify'](group,expected=EXPECTED,read_mode='coalesced',gpu_blocks=True)
        assert all(r['codec_mode']==mode and r['native_field_codec']==(mode!='go') for r in group)
        if index==0:continue
        for a,b in zip(rows[:2],group):
            for k in ('label','s','dimension','elements','width','stored_width','field_storage_bits','tile_words','fused_levels','transpose_edge','input_sha256','forward_sha256','storage_host_payload_bytes','taylor_scratch_bytes'):
                assert a[k]==b[k],k
            for x,y in zip(a['samples'],b['samples']):
                for k in ('backend','inverse','output_sha256','owned_device_bytes','read_calls','write_calls','read_bytes','write_bytes','gpu_tile_calls','gpu_H2D_payload_bytes','gpu_D2H_payload_bytes'):
                    assert x[k]==y[k],k
                for name in x['callbacks']:
                    for k in ('calls','words','target_words'):assert x['callbacks'][name][k]==y['callbacks'][name][k]
    return rows


COMMON['workload'].__globals__.update(verify=verify,QUICK=QUICK,ORDINARY=ORDINARY,NUMERICAL=NUMERICAL,LABEL='field-codec-choice',BEFORE_NUMERICAL=None)
BASE['main'].__globals__['HERE']=HERE


def workload(run,source,cache,out,record,env,go):
    COMMON['workload'](run,source,cache,out,record,env,go)
    record['scope']='Three matched five-byte codecs:Go/native-both/native-decode+Go-encode in24 complete dimension22 s17/s18 compact/coalesced CPU-only/GPU-block hybrid forward/inverse transforms. Identical buffers/file/GPU/callback work,scalar layout/full clearing/synchronous I/O. Existing separately measured kernels not repeated;no new C++ math/format/thread/array or full-size/default promotion.'


if __name__=='__main__':
    CHECK(QUICK,ORDINARY,NUMERICAL)
    BASE['main'](workload)
