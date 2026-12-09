#!/usr/bin/env python3
"""Isolate byte field views, retaining native/byte record control and arithmetic."""
import hashlib
import json
from pathlib import Path
import runpy

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
PREVIOUS=runpy.run_path(str(ROOT/'experiments/streaming-byte-records/run.py'))
CLI=PREVIOUS['CLI']
CONFIG=dict(PREVIOUS['CONFIG'],schedules=[dict(prefix=label+'-',disk_mode='reuse',record_packing='byte',field_packing=packing,fuse_levels=10)for label,packing in [('native-a','native'),('byte-a','byte'),('byte-b','byte'),('native-b','native')]])
CLI['workload'].__globals__['CONFIG']=CONFIG
CLI['BASE']['main'].__globals__['HERE']=HERE


def verify_fields(data):
    enc=data['encodings'];fft=data['transforms']
    assert len(enc)==4 and {(r['field_byte'],r['s'])for r in enc}=={(p,s)for p in (False,True)for s in (4,6)}
    for s in (4,6):
        hashes=set()
        for r in enc:
            if r['s']!=s:continue
            assert len(r['samples'])==2
            for a in r['samples']:
                plan=a['plan'];stats=a['stats'];output=stats['Output']
                assert a['oracle_matches'] and output['SHA256']==stats['SHA256']==a['output_sha256']
                assert output['PeakWorkAndOutputBytes']<=plan['WorkspaceBytes']
                assert 0<=a['owned_device_bytes']<=512<<20
                hashes.add(a['output_sha256'])
        assert len(hashes)==1
    assert len(fft)==4 and {(r['field_byte'],r['dimension'])for r in fft}=={(p,d)for p in (False,True)for d in (14,15)}
    for r in fft:
        assert r['s']==18 and r['stored_width']==(5 if r['field_byte']else 8)
        assert len(r['samples'])==4
        for a in r['samples']:
            assert a['oracle_matches'] and a['output_sha256']==(r['input_sha256']if a['inverse']else r['forward_sha256'])
            assert 0<=a['owned_device_bytes']<=512<<20
    return data


def workload(run,source,cache,out,record,env,go):
    CLI['workload'](run,source,cache,out,record,env,go)
    env['CGO_ENABLED']='1';binary=cache/'byte-fields.test'
    run('validation-build',[go,'test','-tags','liftrs_cpp,liftrs_cuda','-c','-o',binary,'./encoding/liftrs-shared'],source,420)
    data=cache/'field-validation';data.mkdir()
    env.update(PIR_FIELDS_OUT=str(out),PIR_FIELDS_CACHE=str(data),PIR_GPU_PREPARATION_LIBRARY=str(cache/'libliftrs-cuda.so'))
    run('validation',[binary,'-test.run=^TestStreaming(ByteFields.*|ByteRecordsOutput|DiskReuseLegacyJSON|FilePointwise.*|FileProductCPU|ClientCPU|PublicCPU)$','-test.v','-test.timeout=600s','-test.cpuprofile='+str(out/'fields.pprof')],source,615)
    record['field_cases']=verify_fields(json.loads((out/'field-cases.json').read_text()))
    record['field_payloads']={}
    for p in data.rglob('*'):
        if p.is_file():
            with p.open('rb')as f:digest=hashlib.file_digest(f,'sha256').hexdigest()
            record['field_payloads'][str(p)]=dict(bytes=p.stat().st_size,sha256=digest)
    env['CGO_ENABLED']='0'
    run('ordinary',[go,'test','./encoding/liftrs-shared','./cmd/pir-encode','-run','^Test(Streaming(ByteFields.*|DiskReuseLegacyJSON)|ByteFieldsDryRun)$','-count=1','-timeout=90s'],source,180)
    run('fields-profile',[go,'tool','pprof','-top','-nodecount=25',binary,out/'fields.pprof'],source,60)
    record['scope']='Byte temporary fields through native-byte private views; native arithmetic and source artifacts unchanged. Paired s10 CLI CPU/CUDA with byte records, small complete oracles, wide 36-bit square/rectangle transforms, scalar products, malformed/ordinary/CLI/recovery checks. Profiled warm HPC NFS; no full-size encoding, physical peak or dense packing.'


if __name__=='__main__':CLI['BASE']['main'](workload)
