#!/usr/bin/env python3
"""Profile-guided checked native five-byte conversion,CPU and GPU complete paths."""
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
PREVIOUS=runpy.run_path(str(ROOT/'experiments/streaming-taylor-sources/run.py'))
BASE,CHECK,PROFILE=PREVIOUS['BASE'],PREVIOUS['CHECK'],PREVIOUS['PROFILE']
EXPECTED=(('s17-byte',17,5,34),('s18-byte',18,5,36))
QUICK='^TestStreaming(FieldWordsIO|FieldCodecCallbacks|NativeIO(Errors)?|CoalescedTaylor|CoalescedAdmission|CallbackProfile)$'
ORDINARY='^TestStreaming(FieldWordsIO|FieldCodecCallbacks|NativeIO(Errors)?|CoalescedTaylor|CoalescedAdmission)$'
NUMERICAL='TestStreamingNativeFieldCodecProfile'


def verify(rows):
    assert len(rows)==4
    for native,group in [(False,rows[:2]),(True,rows[2:])]:
        PROFILE['verify'](group,expected=EXPECTED,read_mode='coalesced',gpu_blocks=True)
        assert all(r['native_field_codec']==native for r in group)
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
    run('native-codec-checks',[go,'test','-tags','liftrs_cpp','./encoding/liftrs-cpp','-run','^TestField40Codec$','-count=1','-timeout=30s'],source,180)


PREVIOUS['workload'].__globals__.update(verify=verify,QUICK=QUICK,ORDINARY=ORDINARY,NUMERICAL=NUMERICAL,LABEL='native-field-codec',BEFORE_NUMERICAL=before_numerical)
BASE['main'].__globals__['HERE']=HERE


def workload(run,source,cache,out,record,env,go):
    PREVIOUS['workload'](run,source,cache,out,record,env,go)
    import json
    samples=json.loads((out/'codec-tiles.json').read_text())
    assert len(samples)==24 and all(s['verified'] and s['words']==1<<23 and s['raw_bytes']==5*(1<<23) and s['seconds']>=0 for s in samples)
    assert {(s['bits'],s['backend'],s['kind'],s['trial'])for s in samples}=={(bits,b,k,t)for bits in (34,36)for b in ('go','cpp')for k in ('decode','encode')for t in range(3)}
    record['codec_tiles']=samples
    record['scope']='Checked Go/C++ five-byte codec using identical raw/word buffers inside16 complete dimension22 s17/s18 compact/coalesced CPU-only/GPU-block hybrid forward/inverse transforms,plus24 separately timed64MiB word-tile encode/decode samples. Single-thread portable C++17,no extra principal arrays/threads/file/GPU traffic. Padding/range validation before destination/backing-file mutation. Warm HPC NFS,profiled;no full-size/consumer-hardware/default promotion.'


if __name__=='__main__':
    CHECK(QUICK,ORDINARY,NUMERICAL)
    BASE['main'](workload)
