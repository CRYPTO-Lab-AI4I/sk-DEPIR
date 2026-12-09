#!/usr/bin/env python3
"""Header-only native-field/reuse GPU capacity check; no work or GPU context."""
import hashlib
import json
from pathlib import Path
import runpy
import subprocess
import tempfile

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]

def check(study_path=None):
    study=runpy.run_path(str(study_path or HERE/'run.py'));config=study['CONFIG']
    budget=study['CLI']['BASE']['main'].__globals__['BUDGET']
    assert budget['GPUs']==1 and config['borrow_code']
    assert config['cli_seconds']<=budget['worker_seconds']<budget['controller_seconds']<budget['scheduler_seconds']
    old=json.loads((ROOT/'experiments/streaming-disk-s13/submission.json').read_text());revision=old['revision']
    changed=subprocess.check_output(['git','diff','--name-only',revision,'HEAD','--','encoding/liftrs-shared','cmd/pir-encode'],cwd=ROOT,text=True).splitlines()
    assert all(p.endswith('_test.go')for p in changed),'production CLI/library must match retained planner binary'
    binary=ROOT/old['cache']/'pir-encode-ordinary'
    with binary.open('rb')as f:digest=hashlib.file_digest(f,'sha256').hexdigest()
    schedule,backend,label=study['CLI']['case_schedule']()[0];assert backend=='cuda'
    with tempfile.TemporaryDirectory()as temporary:
        options=dict(Backend='cuda',Workers=4,DiskMode='reuse',FieldPacking='native',Prefix=dict(TileBytes=64<<20,TransposeEdge=4096,FuseLevels=schedule.get('prefix_fuse_levels',schedule['fuse_levels']),TaylorReads='packed'),Full=dict(TileBytes=64<<20,TransposeEdge=4096,FuseLevels=schedule['fuse_levels'],TaylorReads='packed'),Output=dict(Mode='bucket',BucketBits=schedule['bucket_bits'],TagBytes=schedule['tag_bytes'],BucketBytes=schedule['bucket_bytes'],ChunkBytes=65536,RecordPacking='byte'),HostBufferLimit=config['host_limit'],BackendHostReserve=8<<20,DeviceMemoryLimit=512<<20,DeviceReserve=64<<20,CUDADevice=0,CUDAPath=str(ROOT/old['cache']/'libliftrs-cuda.so'))
        code=ROOT/'.cache/liftrs'/config['origin']/config['code_name']
        recipe=dict(version=1,memory_mode='disk-stream',files=dict(CodePath=str(code),CodeSHA256=config['code_sha256'],MessagePath=str(Path(temporary)/'future-message.bin'),Directory=str(Path(temporary)/'unused'),Revision=revision,CodeLimits=dict(MaxElements=config['n'],MaxPayloadBytes=8*config['n'])),options=options)
        path=Path(temporary)/'recipe.json';path.write_text(json.dumps(recipe))
        result=subprocess.run([binary,'-config',path,'-dry-run'],cwd=ROOT,capture_output=True,text=True,check=True,timeout=10)
        report=json.loads(result.stdout);p=report['plan']
        field_bytes=4 if config['s']<=16 else 8
        record_bytes=(3*config['s']-schedule['bucket_bits']+7)//8
        assert report['header_only_unverified'] and p['WorkspaceBytes']==max(field_bytes,record_bytes)*config['n']
        assert p['DeviceBytes']==320<<20
        assert p['EncodingHostBytes']+p['ManagedHostReserveBytes']<=config['host_limit']
        assert not Path(recipe['files']['Directory']).exists()
    return dict(status='passed_header_only_unverified',binary_source_revision=revision,binary_sha256=digest,production_source_diff_empty=True,backend_initializations=0,borrowed_code=dict(path=str(code),bytes=code.stat().st_size,counted_new_bytes=0),recipe=recipe,plan=p,limitations='Capacity/header-only check, no code identity/backend/context/physical resource validation. Newly allocated private files remain fully counted by existing guards; pre-existing code remains owned at original path and reverified in worker.')

if __name__=='__main__':
    result=check();(HERE/'preflight.json').write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps(dict(host_MiB=result['plan']['EncodingHostBytes']/2**20,work_GiB=result['plan']['WorkspaceBytes']/2**30,device_plan_MiB=result['plan']['DeviceBytes']/2**20)))
