#!/usr/bin/env python3
"""Read-only full-run scheduler/source checks;never submit or poll a job."""
import argparse
import datetime
import hashlib
import json
import os
from pathlib import Path
import runpy
import shutil
import subprocess
import tempfile
HERE=Path(__file__).resolve().parent
ROOT=HERE.parents[1]


def main():
    p=argparse.ArgumentParser();p.add_argument('--revision',required=True);a=p.parse_args()
    revision=subprocess.check_output(['git','rev-parse',a.revision+'^{commit}'],cwd=ROOT,text=True).strip()
    suite=runpy.run_path(str(HERE/'run.py'))
    for role in ('prepare','cpu','cuda'):
        name=role+'-01'
        for path in (HERE/'runs'/name,ROOT/'.cache/liftrs/streaming-s18-full'/name):assert not path.exists(),str(path)
    code=suite['CODE'];assert code.stat().st_size==614956862325 and os.access(code,os.R_OK)
    publication=json.loads((ROOT/suite['PUBLICATION']).read_text())
    assert publication['identity_verified'] and publication['header']['N']==1<<36
    assert publication['files'][0]['sha256']==suite['SHA']
    tools={x:shutil.which(x) for x in ('sbatch','scontrol','gcc','g++','nvcc','python3')};assert all(tools.values())
    assert shutil.disk_usage(code.parent).free>=768<<30
    snapshot=runpy.run_path(str(ROOT/'experiments/gpu-staged-transport/run.py'))['snapshot']
    with tempfile.TemporaryDirectory(prefix='sk-depir-s18-source-') as name:
        source=Path(name)/'source';source.mkdir();seals=snapshot(revision,source)
        models=suite['COPY'](revision,source)
        for relative in (suite['PROFILE'],suite['PUBLICATION']):
            raw=subprocess.check_output(['git','show',revision+':'+relative],cwd=ROOT)
            path=source/relative;path.parent.mkdir(parents=True,exist_ok=True);path.write_bytes(raw)
            models[relative]=hashlib.sha256(raw).hexdigest()
        for role,workers in (('cpu',16),('cuda',4)):
            configdir=Path(name)/role
            command=['python3','-B','experiments/streaming-local-config/build.py','--revision',revision,
                '--s','18','--ram-gib','16','--disk-gib','384','--backend',role,
                '--cpu-workers',str(workers),'--worker-policy','fixed','--cache-policy','off',
                '--storage-state','advised-eviction','--hardware-profile',str(source/suite['PROFILE']),
                '--reference-profile',str(source/suite['PROFILE']),'--output',str(configdir)]
            if role=='cuda':command+=['--cuda-path','/trusted/plugin.so']
            subprocess.run(command,cwd=source,check=True,capture_output=True,text=True,timeout=20)
    scheduler={}
    for role in ('prepare','cpu','cuda'):
        command=['sbatch','--parsable','--output=experiments/streaming-s18-full/slurm-'+role+'-%j.log',
                 'experiments/streaming-s18-full/'+role+'.sbatch',role+'-01','--revision',revision]
        result=subprocess.run(command[:1]+['--test-only']+command[1:],cwd=ROOT,capture_output=True,text=True,timeout=20)
        assert result.returncode==0,result.stderr
        scheduler[role]=dict(command=command,stdout=result.stdout,stderr=result.stderr,budget=suite['configure'](role))
    partition=subprocess.check_output(['scontrol','show','partition','gpuq'],text=True,timeout=20)
    info=code.stat()
    result=dict(recorded_utc=datetime.datetime.now(datetime.timezone.utc).isoformat(),revision=revision,
        tools=tools,source_inputs=len(seals),model_inputs_sha256=models,source_size=info.st_size,
        source_mtime_ns=info.st_mtime_ns,free_shared_bytes=shutil.disk_usage(code.parent).free,
        partition=partition,scheduler=scheduler,admission='User explicitly authorizes streamed-input full s18 GPU and parallel CPU;shared preparation and generous reviewed resource plan.',
        dependencies='CPU/GPU afterok preparation,kill-on-invalid-dep;no CPU/GPU ordering dependency',
        numerical_validation='Local ordinary upload/full-shape previews and tiny native CPU/reference checks pass;GPU reference checks precede full work inside its admitted allocation.',
        limitations='Node-local free space/leases checked after allocation;Slurm does not reserve local SSD. NFS range source/sink,not Internet. No unfinished-transform resume.',allocation_submitted=False)
    (HERE/'preflight.json').write_text(json.dumps(result,indent=2)+'\n')
    print(json.dumps({k:v for k,v in result.items() if k not in ('model_inputs_sha256','partition')},indent=2))


if __name__=='__main__':main()
