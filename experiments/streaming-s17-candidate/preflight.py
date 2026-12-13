#!/usr/bin/env python3
"""Header-only candidate admission using the independently audited s17 CLI."""
import copy
import hashlib
import json
from pathlib import Path
import runpy
import subprocess
import tempfile

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]


def main():
    previous=ROOT/'experiments/streaming-s17-gpu'
    receipt=json.loads((previous/'submission.json').read_text())
    analysis=json.loads((previous/'runs'/receipt['name']/'analysis.json').read_text())
    audit=json.loads((previous/'verification/results.json').read_text())
    assert audit['status']=='passed' and analysis['status']=='passed'
    assert hashlib.sha256((previous/'runs'/receipt['name']/'analysis.json').read_bytes()).hexdigest()==audit['analysis_sha256']
    recipe_path=previous/'runs'/receipt['name']/'native-gpu-blocks-cuda-recipe.json'
    assert hashlib.sha256(recipe_path.read_bytes()).hexdigest()==analysis['evidence_sha256'][recipe_path.name]
    template=json.loads(recipe_path.read_text())
    binary=ROOT/receipt['cache']/'pir-encode-ordinary'
    worker=json.loads((previous/'runs'/receipt['name']/'results.json').read_text())
    binary_sha=hashlib.sha256(binary.read_bytes()).hexdigest()
    study=runpy.run_path(str(HERE/'run.py'));plans=[]
    for backend in ('cpu','cuda'):
        study['configure'](backend);c=study['CONFIG'];recipe=copy.deepcopy(template)
        recipe['options'].update(Backend=backend,GPUBlocks=backend=='cuda',FieldPacking='byte',
            DeviceMemoryLimit=512<<20 if backend=='cuda' else 0,DeviceReserve=64<<20 if backend=='cuda' else 0,
            CUDAPath=str(HERE/'future.so') if backend=='cuda' else '')
        for phase in ('Prefix','Full'):recipe['options'][phase]['TaylorReads']='coalesced'
        for path,entry in worker['preprocessing_source']['files'].items():assert Path(path).stat().st_size==entry['bytes']
        with tempfile.TemporaryDirectory() as d:
            recipe['files']['Directory']=str(Path(d)/'unused')
            path=Path(d)/'recipe.json';path.write_text(json.dumps(recipe))
            report=json.loads(subprocess.check_output([binary,'-config',path,'-dry-run'],cwd=ROOT,text=True,timeout=10))
            p=report['plan'];assert report['header_only_unverified'] and 'result'not in report
            assert report['implementation_revision']==receipt['revision']
            assert p['WorkspaceBytes']==80<<30
            assert p['EncodingHostBytes']+p['ManagedHostReserveBytes']<=2<<30
            assert p['DeviceBytes']<=512<<20 and (p['DeviceBytes']==0)==(backend=='cpu')
            assert p['Options']['Prefix']['TaylorReads']==p['Options']['Full']['TaylorReads']=='coalesced'
            assert not Path(recipe['files']['Directory']).exists()
            plans.append(dict(backend=backend,plan=p))
    result=dict(scope='Header-only plan,no payload/GPU/full numerical validation',retained_binary_sha256=binary_sha,plans=plans)
    (HERE/'preflight.json').write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps([dict(backend=x['backend'],host_MiB=(x['plan']['EncodingHostBytes']+x['plan']['ManagedHostReserveBytes'])/2**20,device_MiB=x['plan']['DeviceBytes']/2**20,work_GiB=x['plan']['WorkspaceBytes']/2**30)for x in plans]))


if __name__=='__main__':main()
