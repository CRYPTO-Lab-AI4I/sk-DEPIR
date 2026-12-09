#!/usr/bin/env python3
"""Read-only header plans using the retained ordinary binary, no backend/work."""
import hashlib
import json
from pathlib import Path
import runpy
import subprocess
import tempfile

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]

def check():
    study=runpy.run_path(str(HERE/'run.py'));config=study['CONFIG']
    assert study['CLI']['BASE']['main'].__globals__['BUDGET']['GPUs']==1
    old=json.loads((ROOT/'experiments/streaming-output-chunks/submission.json').read_text())
    revision=old['revision']
    assert not subprocess.check_output(['git','diff','--name-only',revision,'HEAD','--','encoding/liftrs-shared','cmd/pir-encode'],cwd=ROOT,text=True).strip()
    binary=ROOT/old['cache']/'pir-encode-ordinary'
    with binary.open('rb')as f:digest=hashlib.file_digest(f,'sha256').hexdigest()
    rows=[]
    with tempfile.TemporaryDirectory()as temporary:
        for schedule,backend,label in study['CLI']['case_schedule']():
            options=dict(Backend=backend,Workers=4,DiskMode='reuse',FieldPacking='native',Prefix=dict(TileBytes=4<<20,TransposeEdge=1024,FuseLevels=8,TaylorReads='packed'),Full=dict(TileBytes=4<<20,TransposeEdge=1024,FuseLevels=7,TaylorReads='packed'),Output=dict(Mode='bucket',BucketBits=8,TagBytes=schedule['tag_bytes'],BucketBytes=schedule['bucket_bytes'],ChunkBytes=65536,RecordPacking='byte'),HostBufferLimit=64<<20,BackendHostReserve=8<<20,DeviceMemoryLimit=512<<20 if backend=='cuda'else 0,DeviceReserve=64<<20 if backend=='cuda'else 0,CUDADevice=0,CUDAPath=str(ROOT/old['cache']/'libliftrs-cuda.so')if backend=='cuda'else '')
            recipe=dict(version=1,memory_mode='disk-stream',files=dict(CodePath=str(ROOT/'.cache/liftrs'/config['origin']/config['code_name']),CodeSHA256=config['code_sha256'],MessagePath=str(ROOT/'.cache/liftrs/streaming-client-s13/cpu-01/data/message-packed.bin'),Directory=str(Path(temporary)/(label+'-unused')),Revision=revision,CodeLimits=dict(MaxElements=config['n'],MaxPayloadBytes=8*config['n'])),options=options)
            path=Path(temporary)/(label+'.json');path.write_text(json.dumps(recipe))
            result=subprocess.run([binary,'-config',path,'-dry-run'],cwd=ROOT,capture_output=True,text=True,check=True,timeout=10)
            report=json.loads(result.stdout);p=report['plan']
            assert report['header_only_unverified'] and p['WorkspaceBytes']==256<<20
            assert not Path(recipe['files']['Directory']).exists()
            rows.append(dict(label=label,backend=backend,recipe=recipe,plan=p))
    return dict(status='passed_header_only_unverified',binary_source_revision=revision,binary_sha256=digest,production_source_diff_empty=True,backend_initializations=0,rows=rows,limitations='Capacity/header-only check, not code checksum/polynomial/backend/physical resource validation. No output/profile/work files or GPU context created.')

if __name__=='__main__':
    result=check();(HERE/'preflight.json').write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps({r['label']:r['plan']['EncodingHostBytes']/2**20 for r in result['rows']}))
