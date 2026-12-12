#!/usr/bin/env python3
"""Read retained source manifests/headers and plan both presets; no payload scan."""
import copy
import hashlib
import json
from pathlib import Path
import runpy
import subprocess
import tempfile

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]

def check():
    study=runpy.run_path(str(HERE/'run.py'))
    old=json.loads((ROOT/'experiments/streaming-s16-blocks/submission.json').read_text())
    binary=ROOT/old['cache']/'pir-encode-ordinary'
    with binary.open('rb') as stream: binary_sha=hashlib.file_digest(stream,'sha256').hexdigest()
    template=json.loads((ROOT/old['results']/'gpu-blocks-cuda-recipe.json').read_text())
    plans=[]
    for packed,gpu_blocks in ((False,False),(True,False),(False,True),(True,True)):
        study['configure'](packed,gpu_blocks=gpu_blocks)
        c=study['CONFIG'];cli=study['CLI'];mode=('byte' if packed else 'native')+('-gpu-blocks' if gpu_blocks else '')
        manifest=ROOT/'experiments'/c['provenance'];raw=manifest.read_bytes()
        assert hashlib.sha256(raw).hexdigest()==c['provenance_sha256']
        producer=json.loads(raw);assert producer['status']=='passed'
        assert cli['recorded_sha256'](producer,sha_path=c['code_sha_path'])==c['code_sha256']
        code=ROOT/'.cache/liftrs'/c['origin']/'online.bin'
        assert code.stat().st_size==152945218341
        source=c['oracle_source'];manifest=ROOT/'experiments'/source['results'];raw=manifest.read_bytes()
        assert hashlib.sha256(raw).hexdigest()==source['results_sha256']
        oracle=json.loads(raw);assert oracle['status']=='passed'
        assert cli['recorded_sha256'](oracle,sha_path=source['sha_path'])==c['oracle_sha256']
        assert oracle['phases']['phases']['readback-packed']['full_digest']==c['oracle_sha256']
        assert oracle['phases']['phases']['database']['seed']==c['message_seed']==71
        assert oracle['code_manifest']['files']['online.bin']['sha256']==c['code_sha256']
        assert (oracle['code_manifest']['header']['K'],oracle['code_manifest']['header']['N'])==(c['k'],c['n'])
        assert (ROOT/'.cache/liftrs'/source['path']).stat().st_size==34<<30
        recipe=copy.deepcopy(template);schedule=c['schedules'][0]
        recipe['files'].update(CodePath=str(code),CodeSHA256=c['code_sha256'],CodeLimits=cli['code_limits']())
        future=ROOT/'.cache/liftrs/streaming-s17-gpu'/(mode+'-01')
        recipe['files']['MessagePath']=str(future/'data/message-packed.bin')
        options=recipe['options'];options.update(GPUBlocks=gpu_blocks,BackendHostReserve=c['backend_host_reserve'],FieldPacking=schedule['field_packing'],CUDAPath=str(future/'libliftrs-cuda.so'))
        for phase,fused in [('Prefix',7),('Full',6)]:
            options[phase].update(FuseLevels=fused,TransposeEdge=c['transpose_edge']);options[phase].pop('TaylorWords',None)
        with tempfile.TemporaryDirectory() as temporary:
            recipe['files']['Directory']=str(Path(temporary)/'unused-session')
            path=Path(temporary)/'recipe.json';path.write_text(json.dumps(recipe))
            report=json.loads(subprocess.check_output([binary,'-config',path,'-dry-run'],cwd=ROOT,text=True,timeout=10))
            p=report['plan']
            assert report['header_only_unverified'] and 'result' not in report
            assert report['implementation_revision']==old['revision']
            assert (p['Header']['K'],p['Header']['N'])==(c['k'],c['n'])
            assert p['Options'].get('GPUBlocks',False)==gpu_blocks
            assert p['WorkspaceBytes']==(80 if packed else 128)<<30
            assert p['EncodingHostBytes']+p['ManagedHostReserveBytes']<=2<<30 and p['DeviceBytes']<=512<<20
            assert not Path(recipe['files']['Directory']).exists()
            legacy=copy.deepcopy(recipe);legacy['files']['CodeLimits']['MaxPayloadBytes']=8*c['n']
            path.write_text(json.dumps(legacy))
            result=subprocess.run([binary,'-config',path,'-dry-run'],cwd=ROOT,capture_output=True,text=True,timeout=10)
            assert result.returncode!=0 and 'code extent/limits differ from header' in result.stderr,(result.returncode,result.stderr)
            legacy_rejection=result.stderr.strip()
            legacy=copy.deepcopy(recipe)
            for phase in ('Prefix','Full'):legacy['options'][phase]['TransposeEdge']=4096
            path.write_text(json.dumps(legacy))
            result=subprocess.run([binary,'-config',path,'-dry-run'],cwd=ROOT,capture_output=True,text=True,timeout=10)
            assert result.returncode!=0 and 'file transpose buffer cap' in result.stderr,(result.returncode,result.stderr)
            transpose_rejection=result.stderr.strip()
        peak=p['WorkspaceBytes']+(c['k']*17+7)//8+34*(1<<30)
        cap=study['CLI']['BASE']['main'].__globals__['BUDGET']['cache_GiB']<<30
        assert peak+(1<<30)<cap
        plans.append(dict(mode=mode,plan=p,code_limits=cli['code_limits'](),projected_peak_new_payload_bytes=peak,retained_cap_bytes=cap,legacy_payload_rejection=legacy_rejection,legacy_transpose_rejection=transpose_rejection))
    return dict(status='passed_capacity_only',binary_source_revision=old['revision'],binary_sha256=binary_sha,plans=plans,
        limitations='Retained independently audited94839 ordinary planner, exact source manifests/header/file sizes; no large payload SHA reread, GPU context, numerical allocation or current-source build. Worker repeats full source/oracle checks and current planning. Planning is not full-size runtime/memory support or resource admission.')

if __name__=='__main__':
    result=check();(HERE/'preflight.json').write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps(dict(status=result['status'],plans=[dict(mode=x['mode'],host_plan_MiB=(x['plan']['EncodingHostBytes']+x['plan']['ManagedHostReserveBytes'])/2**20,device_plan_MiB=x['plan']['DeviceBytes']/2**20,work_GiB=x['plan']['WorkspaceBytes']/2**30,peak_new_payload_GiB=x['projected_peak_new_payload_bytes']/2**30) for x in result['plans']]),indent=2))
