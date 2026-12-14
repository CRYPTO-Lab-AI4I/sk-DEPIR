#!/usr/bin/env python3
"""Build ordinary CLI and read retained s16 header; no large payload reads/GPU."""
import hashlib
import json
import os
from pathlib import Path
import runpy
import subprocess
import tempfile

HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]
GO=ROOT/'.cache/liftrs/toolchains/go1.27.3-linux-amd64/go/bin/go'


def main():
    revision=subprocess.check_output(['git','rev-parse','HEAD'],cwd=ROOT,text=True).strip()
    subprocess.check_call(['git','diff','--quiet','HEAD','--','go.mod','go.sum','cmd/pir-encode','encoding','pirconfig','utils'],cwd=ROOT)
    env=dict(os.environ,GOTOOLCHAIN='local',CGO_ENABLED='0',GOMAXPROCS='2',GOCACHE='/tmp/sk-depir-go-cache',GOPROXY='off',GOSUMDB='off')
    study=runpy.run_path(str(HERE/'run.py'));plans=[]
    with tempfile.TemporaryDirectory() as d:
        temporary=Path(d);binary=temporary/'pir-encode'
        subprocess.check_call([GO,'build','-ldflags','-X main.sourceRevision='+revision,'-o',binary,'./cmd/pir-encode'],cwd=ROOT,env=env,timeout=25)
        for backend in ('cpu','cuda'):
            study['configure'](backend);c=study['CONFIG'];cli=study['CLI']
            previous=ROOT/'experiments'/c['reference_results']
            assert hashlib.sha256(previous.read_bytes()).hexdigest()==c['reference_results_sha256']
            retained=json.loads(previous.read_text())
            assert retained['status']=='passed' and retained['job_id']==c['reference_job_id']
            code=ROOT/'.cache/liftrs'/c['origin']/'online.bin'
            assert code.is_file()
            for path,item in retained['payloads'].items():assert Path(path).stat().st_size==item['bytes']
            base=None
            for schedule,selected,label in cli['case_schedule']():
                options=cli['client_options'](schedule,selected,temporary/'libliftrs-cuda.so')
                namespace=temporary/(label+'-unused')
                recipe=dict(version=1,memory_mode='disk-stream',files=dict(CodePath=str(code),CodeSHA256=c['code_sha256'],MessagePath=str(temporary/'unopened-input'),Directory=str(namespace),Revision=revision,CodeLimits=cli['code_limits']()),options=options)
                path=temporary/'recipe.json';path.write_text(json.dumps(recipe))
                result=json.loads(subprocess.check_output([binary,'-config',path,'-dry-run'],cwd=ROOT,text=True,timeout=10))
                p=result['plan'];assert result['header_only_unverified'] and result['mode']=='dry-run'
                assert not namespace.exists() and p['WorkspaceBytes']==20<<30
                assert p['EncodingHostBytes']+p['ManagedHostReserveBytes']<=2<<30 and p['DeviceBytes']<=512<<20
                if base is None:base=p
                else:
                    assert p['Options']['Prefix']==base['Options']['Prefix']
                    assert p['Options']['Full']['VectorWords']==base['Options']['Full']['VectorWords']==16<<20
                plans.append(dict(backend=backend,label=label,plan=p))
    result=dict(scope='Header-only resource/preflight;no code/input/output checksum readback,numerical encoding,GPU load or larger job admission.',planning_binary_revision=revision,plans=plans)
    (HERE/'preflight.json').write_text(json.dumps(result,indent=2)+'\n')
    for row in plans:
        p=row['plan'];print(row['backend'],row['label'],'planned host MiB',(p['EncodingHostBytes']+p['ManagedHostReserveBytes'])/2**20,'device MiB',p['DeviceBytes']/2**20,'work GiB',p['WorkspaceBytes']/2**30)


if __name__=='__main__':main()
